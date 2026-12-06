package tbankcsv

import (
	"bufio"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	domain "smart_budget/internal/domain/finance"
	"smart_budget/internal/domain/mcc"
	"smart_budget/internal/domain/statement"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	columnAccount    = "Имя счёта"
	columnCard       = "Номер карты"
	columnDate       = "Дата операции"
	columnAmount     = "Сумма в валюте счёта"
	columnCurrency   = "Валюта счёта"
	columnStatus     = "Статус"
	columnCategory   = "Категория по-умолчанию"
	columnMCC        = "MCC"
	columnMerchant   = "Описание"
	columnAnalytics  = "Учёт в аналитике"
	dateLayout       = "02.01.2006 15:04:05"
	kopeckDigits     = 2
	moscowOffset     = 3 * time.Hour
	utf8BOM          = "\xef\xbb\xbf"
	keySeparator     = "\x1f"
	sourceKeyPrefix  = "tbank_csv:"
	sourceKeyName    = "tbank_csv"
	statusOK         = "Ок"
	analyticsYes     = "Да"
	analyticsNo      = "Нет"
	categoryTransfer = "переводы"
	categoryDeposit  = "пополнения"
	categoryBonus    = "бонусы"
	categoryInterest = "проценты"
)

var (
	ErrEmptyFile     = statement.ErrEmptyFile
	ErrInvalidHeader = statement.ErrInvalidHeader
	ErrInvalidCSV    = statement.ErrInvalidCSV
)

var moscowTimeZone = time.FixedZone("MSK", int(moscowOffset/time.Second))

// Parse читает CSV-выписку T-Bank. В Rows попадают только расходы, которые
// должны уменьшать бюджет. Доходы, переводы и служебные операции считаются
// пропущенными, а некорректные строки — ошибками, не прерывающими импорт.
func Parse(input io.Reader) (statement.Result, error) {
	reader := csv.NewReader(stripBOM(input))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return statement.Result{}, ErrEmptyFile
	}

	if err != nil {
		return statement.Result{}, fmt.Errorf("%w: %w", ErrInvalidCSV, err)
	}

	columns, err := mapHeader(header)
	if err != nil {
		return statement.Result{}, err
	}

	reader.FieldsPerRecord = len(header)
	result := statement.Result{}

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if errors.Is(err, csv.ErrFieldCount) {
			result.TotalRows++
			result.FailedRows++
			addRowError(&result, recordLine(reader, record), "неверное число колонок")

			continue
		}

		if err != nil {
			return statement.Result{}, fmt.Errorf("%w: %w", ErrInvalidCSV, err)
		}

		result.TotalRows++

		line := recordLine(reader, record)
		row, skipped, err := parseRecord(record, columns)
		if err != nil {
			result.FailedRows++
			addRowError(&result, line, err.Error())

			continue
		}

		if skipped {
			result.SkippedRows++

			continue
		}

		row.Line = line
		result.Rows = append(result.Rows, row)
	}

	return result, nil
}

type columns struct {
	account   int
	card      int
	date      int
	amount    int
	currency  int
	status    int
	category  int
	mcc       int
	merchant  int
	analytics int
}

func mapHeader(record []string) (columns, error) {
	index := make(map[string]int, len(record))

	for position, value := range record {
		name := normalizeSpace(value)
		if name == "" {
			continue
		}

		if _, exists := index[name]; exists {
			return columns{}, fmt.Errorf("%w: duplicate column %q", ErrInvalidHeader, name)
		}

		index[name] = position
	}

	result := columns{}

	for _, item := range []struct {
		name   string
		target *int
	}{
		{columnAccount, &result.account},
		{columnCard, &result.card},
		{columnDate, &result.date},
		{columnAmount, &result.amount},
		{columnCurrency, &result.currency},
		{columnStatus, &result.status},
		{columnCategory, &result.category},
		{columnMCC, &result.mcc},
		{columnMerchant, &result.merchant},
		{columnAnalytics, &result.analytics},
	} {
		position, exists := index[item.name]
		if !exists {
			return columns{}, fmt.Errorf("%w: missing column %q", ErrInvalidHeader, item.name)
		}

		*item.target = position
	}

	return result, nil
}

func parseRecord(record []string, columns columns) (statement.Row, bool, error) {
	for _, value := range record {
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			return statement.Row{}, false, errors.New("некорректный текст в строке")
		}
	}

	status := normalizeSpace(field(record, columns.status))

	switch {
	case status == "":
		return statement.Row{}, false, errors.New("пустой статус операции")

	case !strings.EqualFold(status, statusOK):
		return statement.Row{}, true, nil
	}

	analytics := normalizeSpace(field(record, columns.analytics))

	switch {
	case analytics == "":
		return statement.Row{}, false, errors.New("пустой признак «Учёт в аналитике»")

	case strings.EqualFold(analytics, analyticsNo):
		return statement.Row{}, true, nil

	case !strings.EqualFold(analytics, analyticsYes):
		return statement.Row{}, false, errors.New("неверный признак «Учёт в аналитике»")
	}

	category := normalizeSpace(field(record, columns.category))
	if skipCategory(category) {
		return statement.Row{}, true, nil
	}

	amount, err := parseAmount(field(record, columns.amount))
	if err != nil {
		return statement.Row{}, false, errors.New("неверная сумма в валюте счёта")
	}

	if amount >= 0 {
		return statement.Row{}, true, nil
	}

	account := strings.TrimSpace(field(record, columns.account))
	if account == "" {
		return statement.Row{}, false, errors.New("пустое имя счёта")
	}

	occurredAt, err := time.ParseInLocation(dateLayout, strings.TrimSpace(field(record, columns.date)), moscowTimeZone)
	if err != nil {
		return statement.Row{}, false, errors.New("неверная дата операции")
	}

	currency := strings.ToUpper(strings.TrimSpace(field(record, columns.currency)))
	if currency != domain.CurrencyRUB {
		return statement.Row{}, false, errors.New("неподдерживаемая валюта счёта")
	}

	mccCode := strings.TrimSpace(field(record, columns.mcc))
	if mccCode != "" && !mcc.IsCode(mccCode) {
		return statement.Row{}, false, errors.New("неверный MCC")
	}

	row := statement.Row{
		AccountName:    account,
		CardMask:       strings.TrimSpace(field(record, columns.card)),
		OccurredAt:     occurredAt.UTC(),
		AmountKopecks:  amount,
		Currency:       currency,
		Merchant:       strings.TrimSpace(field(record, columns.merchant)),
		MCC:            mccCode,
		SourceCategory: category,
	}
	row.LegacyExternalID, row.ExternalID, row.RowHash = deriveKeys(row)

	return row, false, nil
}

func skipCategory(category string) bool {
	switch strings.ToLower(category) {
	case categoryTransfer, categoryDeposit, categoryBonus, categoryInterest:
		return true

	default:
		return false
	}
}

func deriveKeys(row statement.Row) (string, string, string) {
	identity := strings.Join([]string{
		sourceKeyName,
		row.AccountName,
		row.CardMask,
		row.OccurredAt.UTC().Format(time.RFC3339Nano),
		strconv.FormatInt(row.AmountKopecks, 10),
		row.Currency,
	}, keySeparator)

	content := strings.Join([]string{
		identity,
		row.Merchant,
		row.MCC,
	}, keySeparator)

	legacyID := sourceKeyPrefix + hashString(identity)

	return legacyID, "tbank_csv_v2:" + hashString(legacyID+keySeparator+row.Merchant), hashString(content)
}

func hashString(value string) string {
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}

func parseAmount(value string) (int64, error) {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\u2212", "-")
	value = strings.Map(func(char rune) rune {
		if unicode.IsSpace(char) {
			return -1
		}

		return char
	}, value)

	if value == "" {
		return 0, errors.New("empty amount")
	}

	negative := false

	switch value[0] {
	case '-':
		negative = true
		value = value[1:]

	case '+':
		value = value[1:]
	}

	if value == "" {
		return 0, errors.New("invalid amount")
	}

	integerPart := value
	fractionPart := ""

	if separator := strings.IndexAny(value, ",."); separator >= 0 {
		if strings.ContainsAny(value[:separator], ",.") || strings.ContainsAny(value[separator+1:], ",.") {
			return 0, errors.New("invalid amount")
		}

		integerPart = value[:separator]
		fractionPart = value[separator+1:]

		if fractionPart == "" {
			return 0, errors.New("invalid amount")
		}
	}

	if integerPart == "" {
		integerPart = "0"
	}

	if !allDigits(integerPart) || (fractionPart != "" && !allDigits(fractionPart)) || len(fractionPart) > kopeckDigits {
		return 0, errors.New("invalid amount")
	}

	fractionPart += strings.Repeat("0", kopeckDigits-len(fractionPart))

	integer, err := strconv.ParseUint(integerPart, 10, 64)
	if err != nil {
		return 0, err
	}

	fraction, err := strconv.ParseUint(fractionPart, 10, 64)
	if err != nil {
		return 0, err
	}

	if integer > (math.MaxUint64-fraction)/domain.KopecksPerRuble {
		return 0, errors.New("amount overflow")
	}

	total := integer*domain.KopecksPerRuble + fraction

	if negative {
		if total > uint64(math.MaxInt64)+1 {
			return 0, errors.New("amount overflow")
		}

		if total == uint64(math.MaxInt64)+1 {
			return math.MinInt64, nil
		}

		return -int64(total), nil
	}

	if total > math.MaxInt64 {
		return 0, errors.New("amount overflow")
	}

	return int64(total), nil
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	return true
}

func field(record []string, position int) string {
	if position < 0 || position >= len(record) {
		return ""
	}

	return record[position]
}

func recordLine(reader *csv.Reader, record []string) int {
	if len(record) == 0 {
		return 0
	}

	line, _ := reader.FieldPos(0)

	return line
}

func addRowError(result *statement.Result, line int, message string) {
	if len(result.Errors) >= statement.MaxRowErrors {
		result.ErrorsTruncated = true

		return
	}

	result.Errors = append(result.Errors, statement.RowError{Line: line, Message: message})
}

func stripBOM(input io.Reader) io.Reader {
	reader := bufio.NewReader(input)
	prefix, err := reader.Peek(len(utf8BOM))
	if err == nil && string(prefix) == utf8BOM {
		_, _ = reader.Discard(len(utf8BOM))
	}

	return reader
}

func normalizeSpace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
