package validator

import (
	"log/slog"
	"strconv"
	"strings"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)

func fieldVal(fields map[string]*contractv1.FieldValue, name string) string {
	fv, ok := fields[name]
	if !ok || fv == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(fv.Value))
}

func Validate(fields map[string]*contractv1.FieldValue) []*contractv1.ValidationError {
	var errs []*contractv1.ValidationError

	{
		typeName := fieldVal(fields, "DELIVERY_TYPE_NAME")
		methodName := fieldVal(fields, "DELIVERY_METHOD_NAME")
		if (strings.Contains(typeName, "fob") ||
			strings.Contains(typeName, "cif") ||
			strings.Contains(typeName, "cfr")) &&
			!strings.Contains(methodName, "водн") {
			errs = append(errs, &contractv1.ValidationError{
				Field:         "DELIVERY_TYPE_NAME",
				Message:       "Базис поставки FOB/CIF/CFR допускает только водный способ доставки",
				Severity:      contractv1.Severity_SEVERITY_ERROR,
				RuleCode:      "RULE_FOB_WATER_ONLY",
				RelatedFields: []string{"DELIVERY_TYPE_NAME", "DELIVERY_METHOD_NAME"},
			})
		}
	}

	{
		exportFlag := fieldVal(fields, "IS_EXPORT_DELIVERY_FLAG")
		countryName := fieldVal(fields, "DELIVERY_COUNTRY_NAME")
		if exportFlag == "true" && countryName == "" {
			errs = append(errs, &contractv1.ValidationError{
				Field:         "IS_EXPORT_DELIVERY_FLAG",
				Message:       "При экспортной поставке необходимо указать страну доставки",
				Severity:      contractv1.Severity_SEVERITY_ERROR,
				RuleCode:      "RULE_EXPORT_COUNTRY_REQUIRED",
				RelatedFields: []string{"IS_EXPORT_DELIVERY_FLAG", "DELIVERY_COUNTRY_NAME"},
			})
		}
	}

	{
		exportFlag := fieldVal(fields, "IS_EXPORT_DELIVERY_FLAG")
		priceNds := fieldVal(fields, "IS_PRICE_NDS")
		if exportFlag == "true" && priceNds == "true" {
			errs = append(errs, &contractv1.ValidationError{
				Field:         "IS_EXPORT_DELIVERY_FLAG",
				Message:       "Экспортная поставка с НДС в цене — нетипичная ситуация, требует проверки",
				Severity:      contractv1.Severity_SEVERITY_WARNING,
				RuleCode:      "RULE_EXPORT_NO_NDS",
				RelatedFields: []string{"IS_EXPORT_DELIVERY_FLAG", "IS_PRICE_NDS"},
			})
		}
	}

	{
		basisStr := fieldVal(fields, "PRODUCT_BASIS_PRICE")
		priceStr := fieldVal(fields, "PRICE")
		if basisStr != "" && priceStr != "" {
			basisVal, errBasis := strconv.ParseFloat(basisStr, 64)
			priceVal, errPrice := strconv.ParseFloat(priceStr, 64)
			if errBasis == nil && errPrice == nil && basisVal > priceVal {
				errs = append(errs, &contractv1.ValidationError{
					Field:         "PRODUCT_BASIS_PRICE",
					Message:       "Базисная цена не может превышать цену контракта",
					Severity:      contractv1.Severity_SEVERITY_ERROR,
					RuleCode:      "RULE_BASIS_PRICE_LE_PRICE",
					RelatedFields: []string{"PRODUCT_BASIS_PRICE", "PRICE"},
				})
			}
		}
	}

	{
		amountStr := fieldVal(fields, "AMOUNT")
		if amountStr != "" {
			amountVal, err := strconv.ParseFloat(amountStr, 64)
			if err == nil && (amountVal < 1.0 || amountVal > 100000.0) {
				errs = append(errs, &contractv1.ValidationError{
					Field:         "AMOUNT",
					Message:       "Объём поставки выходит за допустимые пределы (менее 1 или более 100 000)",
					Severity:      contractv1.Severity_SEVERITY_WARNING,
					RuleCode:      "RULE_AMOUNT_ANOMALY",
					RelatedFields: []string{"AMOUNT"},
				})
			}
		}
	}

	{
		typeName := fieldVal(fields, "DELIVERY_TYPE_NAME")
		transportCosts := fieldVal(fields, "IS_PRICE_TRANSPORTATION_COSTS")
		if (strings.Contains(typeName, "cif") || strings.Contains(typeName, "cfr")) &&
			transportCosts != "true" {
			errs = append(errs, &contractv1.ValidationError{
				Field:         "DELIVERY_TYPE_NAME",
				Message:       "При базисе CIF/CFR транспортные расходы должны быть включены в цену",
				Severity:      contractv1.Severity_SEVERITY_ERROR,
				RuleCode:      "RULE_CIF_INCLUDES_TRANSPORT",
				RelatedFields: []string{"DELIVERY_TYPE_NAME", "IS_PRICE_TRANSPORTATION_COSTS"},
			})
		}
	}

	{
		basisTypeName := fieldVal(fields, "BASIS_TYPE_NAME")
		methodName := fieldVal(fields, "DELIVERY_METHOD_NAME")
		if strings.Contains(basisTypeName, "порт") && !strings.Contains(methodName, "водн") {
			errs = append(errs, &contractv1.ValidationError{
				Field:         "BASIS_TYPE_NAME",
				Message:       "Базис поставки через порт допускает только водный способ доставки",
				Severity:      contractv1.Severity_SEVERITY_ERROR,
				RuleCode:      "RULE_EXPORT_PORT_WATER",
				RelatedFields: []string{"BASIS_TYPE_NAME", "DELIVERY_METHOD_NAME"},
			})
		}
	}

	{
		inn := fieldVal(fields, "MANUFACTURER_INN")
		if inn == "" {
			errs = append(errs, &contractv1.ValidationError{
				Field:         "MANUFACTURER_INN",
				Message:       "Рекомендуется заполнить ИНН производителя",
				Severity:      contractv1.Severity_SEVERITY_WARNING,
				RuleCode:      "RULE_MANUFACTURER_INN_RECOMMENDED",
				RelatedFields: []string{"MANUFACTURER_INN"},
			})
		}
	}

	slog.Info("валидация завершена", "ошибок", len(errs))
	return errs
}