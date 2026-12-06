package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"smart_budget/internal/app/importer"
	"strconv"
	"time"
)

// @Summary Операции
// @Description Возвращает страницу операций. Сумма передаётся в копейках строкой. По умолчанию первыми идут новые операции. Для следующей страницы передайте nextCursor с теми же фильтрами и порядком. После изменения или удаления операции начните выборку с первой страницы.
// @Tags Операции
// @Produce json
// @Security accessCookie
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Param month query string false "Месяц операции в часовом поясе пользователя" example(2026-11)
// @Param categoryId query string false "ID категории или uncategorized для операций без категории" example(groceries)
// @Param sort query string false "Поле сортировки. Суммы сравниваются численно с учётом знака. При сортировке по категории операции без категории всегда идут в конце." Enums(occurredAt,amount,category) default(occurredAt)
// @Param order query string false "Направление сортировки. При равенстве порядок ID совпадает с выбранным направлением." Enums(asc,desc) default(desc)
// @Param limit query int false "Размер страницы" minimum(1) maximum(100) default(100)
// @Param ignored query boolean false "Фильтр по исключению из расчётов. По умолчанию видны все активные операции."
// @Param cursor query string false "Курсор nextCursor из предыдущего ответа"
// @Success 200 {object} OperationsResponse "Страница операций. nextCursor равен null на последней странице."
// @Failure 400 {object} ErrorResponse "Некорректный параметр или курсор"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/operations [get]
const maxCursorBytes = 2 << 10

func (s *Server) listOperations(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	query, err := parseOperationQuery(r.URL.RawQuery)
	if err != nil {
		respondError(w, err)

		return
	}

	operations, next, err := s.Imports.OperationsPage(r.Context(), user, query)
	if err != nil {
		respondError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, OperationsResponse{Success: true, Data: operations, NextCursor: next})
}

func parseOperationQuery(raw string) (importer.OperationQuery, error) {
	params, err := url.ParseQuery(raw)
	if err != nil {
		return importer.OperationQuery{}, errInvalidRequest
	}

	for _, key := range []string{"month", "categoryId", "sort", "order", "limit", "cursor", "ignored"} {
		if values, ok := params[key]; ok && (len(values) != 1 || values[0] == "") {
			return importer.OperationQuery{}, errInvalidRequest
		}
	}

	query := importer.OperationQuery{
		Month: params.Get("month"), CategoryID: params.Get("categoryId"), Cursor: params.Get("cursor"),
		Sort: params.Get("sort"), Order: params.Get("order"), Limit: importer.OperationsPageLimit,
	}
	if query.Month != "" {
		if _, err := parseMonth(query.Month); err != nil {
			return importer.OperationQuery{}, err
		}
	}

	switch params.Get("ignored") {
	case "true":
		query.Ignored = new(true)

	case "false":
		query.Ignored = new(false)

	case "":
	default:
		return importer.OperationQuery{}, errInvalidRequest
	}

	switch query.Sort {
	case "":
		query.Sort = "occurredAt"

	case "occurredAt", "amount", "category":
	default:
		return importer.OperationQuery{}, errInvalidRequest
	}

	switch query.Order {
	case "":
		query.Order = "desc"

	case "asc", "desc":
	default:
		return importer.OperationQuery{}, errInvalidRequest
	}

	if value := params.Get("limit"); value != "" {
		limit, err := strconv.ParseUint(value, 10, 8)
		if err != nil || limit < 1 || limit > importer.OperationsPageLimit {
			return importer.OperationQuery{}, errInvalidRequest
		}

		query.Limit = int32(limit)
	}

	if len(query.Cursor) > maxCursorBytes {
		return importer.OperationQuery{}, importer.ErrInvalidCursor
	}

	return query, nil
}

func parseMonth(value string) (time.Time, error) {
	month, err := time.Parse("2006-01", value)
	if err != nil || month.Year() < 1 || month.Format("2006-01") != value {
		return time.Time{}, errInvalidRequest
	}

	return month, nil
}

// @Summary Стартовый справочник категорий
// @Description Возвращает ID, название и цвет каждой категории, включая категории без операций.
// @Tags Операции
// @Produce json
// @Security accessCookie
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Success 200 {object} CategoriesResponse "Справочник категорий"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/categories [get]
func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	if _, err := s.user(r); err != nil {
		respondError(w, err)

		return
	}

	categories, err := s.Imports.ListCategories(r.Context())
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, categories)
}

// @Summary Изменить категорию операции
// @Description Передайте ID из справочника для назначения категории или null для снятия. Поле categoryId обязательно. Примеры тела запроса: {"categoryId":"groceries"} и {"categoryId":null}. Месячная сводка отражает изменение сразу после сохранения.
// @Tags Операции
// @Accept json
// @Produce json
// @Security accessCookie
// @Param X-CSRF-Protection header string true "Защита от CSRF" Enums(1)
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Param id path string true "ID операции"
// @Param body body OperationCategoryInput true "Назначение категории"
// @Success 200 {object} OperationResponse "Изменённая операция"
// @Failure 400 {object} ErrorResponse "Некорректный запрос или неизвестная категория"
// @Failure 404 {object} ErrorResponse "Операция не найдена"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/operations/{id}/category [patch]
func (s *Server) changeOperationCategory(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	var input OperationCategoryInput

	var categoryID *string

	if err := decodeJSON(w, r, &input); err != nil || len(input.CategoryID) == 0 ||
		json.Unmarshal(input.CategoryID, &categoryID) != nil {
		respondError(w, errInvalidRequest)

		return
	}

	operation, err := s.Imports.ChangeOperationCategory(r.Context(), user, r.PathValue("id"), categoryID)
	if err != nil {
		respondError(w, err)

		return
	}

	s.Metrics.categoryChanged()
	writeSuccess(w, http.StatusOK, operation)
}

// @Summary Расходы по категориям за месяц
// @Description Суммы активных отрицательных RUB-операций, включённых в расчёт, возвращаются положительными строками в копейках. Группы идут по убыванию суммы, при равенстве — по ID категории, группа без категории идёт последней среди равных. В пустом месяце ответ имеет вид {"success":true,"data":{"month":"2026-11","currency":"RUB","total":"0","items":[]}}.
// @Tags Операции
// @Produce json
// @Security accessCookie
// @Param X-Account-ID header string false "ID пользователя. Если не совпадает с сессией — ошибка 409"
// @Param month query string true "Месяц в часовом поясе пользователя, YYYY-MM" example(2026-11)
// @Success 200 {object} MonthlyExpensesResponse "Месячная сводка"
// @Failure 400 {object} ErrorResponse "Некорректный месяц"
// @Failure 422 {object} ErrorResponse "Сумма расходов превышает диапазон int64"
// @Failure default {object} ErrorResponse "Ошибка запроса"
// @Router /api/v1/expenses/by-category [get]
func (s *Server) expensesByCategory(w http.ResponseWriter, r *http.Request) {
	user, err := s.user(r)
	if err != nil {
		respondError(w, err)

		return
	}

	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(params["month"]) != 1 {
		respondError(w, errInvalidRequest)

		return
	}

	month, err := parseMonth(params.Get("month"))
	if err != nil {
		respondError(w, err)

		return
	}

	expenses, err := s.Imports.ExpensesByCategory(r.Context(), user, month)
	if err != nil {
		respondError(w, err)

		return
	}

	writeSuccess(w, http.StatusOK, expenses)
}
