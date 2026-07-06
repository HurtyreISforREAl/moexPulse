package validator

import (
	"testing"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)

func fv(value string) *contractv1.FieldValue {
	return &contractv1.FieldValue{Value: value}
}

func TestValidate_NoErrors(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"DELIVERY_TYPE_NAME":              fv("ЖД"),
		"DELIVERY_METHOD_NAME":            fv("железнодорожный"),
		"IS_EXPORT_DELIVERY_FLAG":         fv("false"),
		"IS_PRICE_NDS":                    fv("false"),
		"PRODUCT_BASIS_PRICE":             fv("10000"),
		"PRICE":                           fv("15000"),
		"AMOUNT":                          fv("500"),
		"IS_PRICE_TRANSPORTATION_COSTS":   fv("false"),
		"BASIS_TYPE_NAME":                 fv("EXW"),
		"MANUFACTURER_INN":                fv("7701234567"),
	}

	errs := Validate(fields)
	if len(errs) != 0 {
		t.Errorf("ожидалось 0 ошибок, получено %d: %v", len(errs), errs)
	}
}

func TestValidate_Rule1_FOB_WaterOnly(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"DELIVERY_TYPE_NAME":   fv("FOB"),
		"DELIVERY_METHOD_NAME": fv("авто"),
		"MANUFACTURER_INN":     fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_FOB_WATER_ONLY" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_ERROR {
				t.Errorf("ожидалась Severity=ERROR, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_FOB_WATER_ONLY")
	}
}

func TestValidate_Rule2_ExportCountryRequired(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"IS_EXPORT_DELIVERY_FLAG": fv("true"),
		"DELIVERY_COUNTRY_NAME":   fv(""),
		"MANUFACTURER_INN":        fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_EXPORT_COUNTRY_REQUIRED" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_ERROR {
				t.Errorf("ожидалась Severity=ERROR, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_EXPORT_COUNTRY_REQUIRED")
	}
}

func TestValidate_Rule3_ExportNoNDS(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"IS_EXPORT_DELIVERY_FLAG": fv("true"),
		"IS_PRICE_NDS":            fv("true"),
		"DELIVERY_COUNTRY_NAME":   fv("Казахстан"),
		"MANUFACTURER_INN":        fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_EXPORT_NO_NDS" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_WARNING {
				t.Errorf("ожидалась Severity=WARNING, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_EXPORT_NO_NDS")
	}
}

func TestValidate_Rule4_BasisPriceExceedsPrice(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"PRODUCT_BASIS_PRICE": fv("20000"),
		"PRICE":               fv("15000"),
		"MANUFACTURER_INN":    fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_BASIS_PRICE_LE_PRICE" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_ERROR {
				t.Errorf("ожидалась Severity=ERROR, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_BASIS_PRICE_LE_PRICE")
	}
}

func TestValidate_Rule5_AmountAnomaly_TooLow(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"AMOUNT":           fv("0.5"),
		"MANUFACTURER_INN": fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_AMOUNT_ANOMALY" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_WARNING {
				t.Errorf("ожидалась Severity=WARNING, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_AMOUNT_ANOMALY при AMOUNT=0.5")
	}
}

func TestValidate_Rule5_AmountAnomaly_TooHigh(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"AMOUNT":           fv("200000"),
		"MANUFACTURER_INN": fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_AMOUNT_ANOMALY" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_WARNING {
				t.Errorf("ожидалась Severity=WARNING, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_AMOUNT_ANOMALY при AMOUNT=200000")
	}
}

func TestValidate_Rule6_CIF_NoTransport(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"DELIVERY_TYPE_NAME":            fv("CIF"),
		"DELIVERY_METHOD_NAME":          fv("водный"),
		"IS_PRICE_TRANSPORTATION_COSTS": fv("false"),
		"MANUFACTURER_INN":              fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_CIF_INCLUDES_TRANSPORT" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_ERROR {
				t.Errorf("ожидалась Severity=ERROR, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_CIF_INCLUDES_TRANSPORT")
	}
}

func TestValidate_Rule7_PortBasisNotWater(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"BASIS_TYPE_NAME":      fv("порт Новороссийск"),
		"DELIVERY_METHOD_NAME": fv("авто"),
		"MANUFACTURER_INN":     fv("7701234567"),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_EXPORT_PORT_WATER" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_ERROR {
				t.Errorf("ожидалась Severity=ERROR, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_EXPORT_PORT_WATER")
	}
}

func TestValidate_Rule8_ManufacturerINN_Missing(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"MANUFACTURER_INN": fv(""),
	}

	errs := Validate(fields)
	found := false
	for _, e := range errs {
		if e.RuleCode == "RULE_MANUFACTURER_INN_RECOMMENDED" {
			found = true
			if e.Severity != contractv1.Severity_SEVERITY_WARNING {
				t.Errorf("ожидалась Severity=WARNING, получено %v", e.Severity)
			}
		}
	}
	if !found {
		t.Error("ожидалась ошибка RULE_MANUFACTURER_INN_RECOMMENDED")
	}
}

func TestValidate_MultipleErrors(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"DELIVERY_TYPE_NAME":   fv("FOB"),
		"DELIVERY_METHOD_NAME": fv("авто"),
		"PRODUCT_BASIS_PRICE":  fv("50000"),
		"PRICE":                fv("10000"),
		"AMOUNT":               fv("0.1"),
		"MANUFACTURER_INN":     fv(""),
	}

	errs := Validate(fields)

	expectedCodes := map[string]bool{
		"RULE_FOB_WATER_ONLY":               false,
		"RULE_BASIS_PRICE_LE_PRICE":         false,
		"RULE_AMOUNT_ANOMALY":               false,
		"RULE_MANUFACTURER_INN_RECOMMENDED": false,
	}

	for _, e := range errs {
		if _, ok := expectedCodes[e.RuleCode]; ok {
			expectedCodes[e.RuleCode] = true
		}
	}

	for code, found := range expectedCodes {
		if !found {
			t.Errorf("ожидалась ошибка %q, но она не была найдена", code)
		}
	}
}

func TestValidate_RelatedFieldsPopulated(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"DELIVERY_TYPE_NAME":            fv("CIF"),
		"DELIVERY_METHOD_NAME":          fv("авто"),
		"IS_EXPORT_DELIVERY_FLAG":       fv("true"),
		"IS_PRICE_NDS":                  fv("true"),
		"DELIVERY_COUNTRY_NAME":         fv(""),
		"PRODUCT_BASIS_PRICE":           fv("99999"),
		"PRICE":                         fv("100"),
		"AMOUNT":                        fv("0.01"),
		"IS_PRICE_TRANSPORTATION_COSTS": fv("false"),
		"BASIS_TYPE_NAME":               fv("порт Туапсе"),
		"MANUFACTURER_INN":              fv(""),
	}

	errs := Validate(fields)

	if len(errs) == 0 {
		t.Fatal("ожидались ошибки валидации, но получен пустой срез")
	}

	for _, e := range errs {
		if len(e.RelatedFields) == 0 {
			t.Errorf("ошибка %q имеет пустой RelatedFields", e.RuleCode)
		}
	}
}