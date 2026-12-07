package mcc

import "strings"

type CategoryGroup string

const (
	GroupGroceries     CategoryGroup = "Продукты"
	GroupRestaurants   CategoryGroup = "Кафе и рестораны"
	GroupTaxi          CategoryGroup = "Такси"
	GroupTransport     CategoryGroup = "Транспорт"
	GroupAuto          CategoryGroup = "Автомобиль"
	GroupClothes       CategoryGroup = "Одежда и обувь"
	GroupHealth        CategoryGroup = "Здоровье и аптеки"
	GroupHome          CategoryGroup = "Дом и ремонт"
	GroupUtilities     CategoryGroup = "Коммунальные платежи"
	GroupElectronics   CategoryGroup = "Техника и гаджеты"
	GroupEntertainment CategoryGroup = "Развлечения и досуг"
	GroupServices      CategoryGroup = "Услуги и связь"
	GroupTransfers     CategoryGroup = "Переводы и наличные"
	GroupUnknown       CategoryGroup = "Разное"
)

type Category struct {
	Name  string
	Group CategoryGroup
}

const (
	mccLength         = 4
	supermarkets      = "Супермаркеты и бакалея"
	groceryStores     = "Продовольственные магазины"
	restaurants       = "Рестораны и кафе"
	fastFood          = "Фастфуд"
	bars              = "Бары и клубы"
	taxiAndCarSharing = "Такси и каршеринг"
	publicTransport   = "Общественный транспорт и метро"
	fuelStations      = "Заправочные станции (АЗС)"
	clothingStores    = "Магазины одежды"
	shoeStores        = "Магазины обуви"
	electronicsStores = "Электроника и бытовая техника"
	marketplaces      = "Маркетплейсы (Ozon, WB, Яндекс.Маркет)"
	utilities         = "Коммунальные услуги и ЖКХ"
	homeImprovement   = "Строительные материалы и ремонт"
	mobileAndInternet = "Мобильная связь и интернет"
	pharmacies        = "Аптеки"
	medicalServices   = "Медицинские услуги и клиники"
	cinemas           = "Кинотеатры и билеты"
	gyms              = "Спортзалы и фитнес"
	moneyTransfers    = "Денежные переводы"
	cashWithdrawals   = "Снятие наличных"
)

var mccRegistry = map[string]Category{
	"5411": {Name: supermarkets, Group: GroupGroceries},
	"5499": {Name: groceryStores, Group: GroupGroceries},
	"5812": {Name: restaurants, Group: GroupRestaurants},
	"5814": {Name: fastFood, Group: GroupRestaurants},
	"5813": {Name: bars, Group: GroupRestaurants},
	"4121": {Name: taxiAndCarSharing, Group: GroupTaxi},
	"4111": {Name: publicTransport, Group: GroupTransport},
	"5541": {Name: fuelStations, Group: GroupAuto},
	"5651": {Name: clothingStores, Group: GroupClothes},
	"5661": {Name: shoeStores, Group: GroupClothes},
	"5732": {Name: electronicsStores, Group: GroupElectronics},
	"5300": {Name: marketplaces, Group: GroupGroceries},
	"4900": {Name: utilities, Group: GroupUtilities},
	"5211": {Name: homeImprovement, Group: GroupHome},
	"4814": {Name: mobileAndInternet, Group: GroupServices},
	"5912": {Name: pharmacies, Group: GroupHealth},
	"8011": {Name: medicalServices, Group: GroupHealth},
	"7832": {Name: cinemas, Group: GroupEntertainment},
	"7997": {Name: gyms, Group: GroupEntertainment},
	"4829": {Name: moneyTransfers, Group: GroupTransfers},
	"6011": {Name: cashWithdrawals, Group: GroupTransfers},
}

func DetectCategory(code string) Category {
	cleanCode := strings.TrimSpace(code)

	if category, exists := mccRegistry[cleanCode]; exists {
		return category
	}

	return Category{
		Name:  "Неизвестный MCC-код",
		Group: GroupUnknown,
	}
}

// IsCode reports whether value is a four-digit merchant category code.
func IsCode(value string) bool {
	return len(value) == mccLength && strings.Trim(value, "0123456789") == ""
}
