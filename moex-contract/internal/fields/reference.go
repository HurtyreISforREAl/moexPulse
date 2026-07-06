package fields

import "strings"

var referenceData = map[string]map[string]struct{}{
	"CURRENCY_CODE": toSet(
		"rub", "usd", "eur", "cny", "643", "840", "978", "156",
	),
	"CURRENCY_NAME": toSet(
		"рубль", "российский рубль", "доллар", "доллар сша",
		"евро", "юань", "китайский юань",
		"тенге", "казахстанский тенге", "дирхам", "дирхам оаэ",
		"лира", "турецкая лира",
	),
	"DELIVERY_METHOD_NAME": toSet(
		"железнодорожный транспорт", "автомобильный транспорт",
		"водный", "воздушный", "иное",
	),
	"DELIVERY_TYPE_NAME": toSet(
		"fob", "cif", "cfr", "exw", "fca", "cpt", "cip",
		"dap", "dpu", "ddp", "fas",
	),
	"BASIS_TYPE_NAME": toSet(
		"склад продавца", "элеватор продавца", "у ворот покупателя",
		"франко-склад", "франко-склад поставщика", "франко-склад покупателя",
		"франко-вагон станция отправления", "франко-вагон станция назначения",
		"франко-вагон промежуточная станция", "франко-станция назначения",
		"самовывоз железнодорожным транспортом", "франко-борт",
		"франко-борт в порту отправления", "франко-борт в порту назначения",
		"порт", "элеватор", "экспортная железнодорожная станция",
		"передача товара без перемещения",
	),
	"DELIVERY_COUNTRY_NAME": toSet(
		"россия", "российская федерация", "китай", "турция",
		"египет", "казахстан", "беларусь", "индия", "иран",
	),
	"PRODUCT_TYPE_NAME": toSet(
		"пшеница", "ячмень", "кукуруза", "рожь", "овёс", "овес",
		"подсолнечник", "соя", "рапс", "горох",
	),
}

func toSet(values ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}
	return set
}

func matchReference(fieldName, value string) bool {
	dict, ok := referenceData[fieldName]
	if !ok {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(value))
	if key == "" {
		return false
	}
	_, matched := dict[key]
	return matched
}
