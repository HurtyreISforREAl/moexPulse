package fields

import (
	"testing"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)

func TestSchema_Length(t *testing.T) {
	if got := len(Schema); got != 92 {
		t.Errorf("ожидалось 92 поля, получено %d", got)
	}
}

func TestSchema_ParticipantCount(t *testing.T) {
	count := 0
	for _, fd := range Schema {
		if fd.FilledBy == FilledByParticipant {
			count++
		}
	}
	if count != 55 {
		t.Errorf("ожидалось 55 participant-полей, получено %d", count)
	}
}

func TestSchema_ParticipantHasBlock(t *testing.T) {
	validBlocks := map[string]bool{
		BlockApplicant: true, BlockDelivery: true, BlockContract: true,
		BlockProduction: true, BlockShipment: true, BlockExtra: true,
	}
	for _, fd := range Schema {
		switch fd.FilledBy {
		case FilledByParticipant:
			if fd.FormBlock == "" {
				t.Errorf("participant-поле %q без form_block", fd.Name)
			} else if !validBlocks[fd.FormBlock] {
				t.Errorf("participant-поле %q имеет неизвестный form_block %q", fd.Name, fd.FormBlock)
			}
		case FilledBySystem:
			if fd.FormBlock != "" {
				t.Errorf("system-поле %q не должно иметь form_block, получено %q", fd.Name, fd.FormBlock)
			}
		default:
			t.Errorf("поле %q имеет неизвестный filled_by %q", fd.Name, fd.FilledBy)
		}
	}
}

func TestSchema_RequiredFields(t *testing.T) {
	wantRequired := map[string]bool{
		"CONTRACT_NUMBER": true, "CONTRACT_DATE": true, "DELIVERY_DATE": true,
		"IS_PRICE_NDS": true, "IS_EXPORT_DELIVERY_FLAG": true,
		"IS_PRICE_TRANSPORTATION_COSTS": true, "DELIVERY_TYPE_NAME": true,
		"DELIVERY_METHOD_NAME": true, "MANUFACTURER_NAME": true,
		"PURCHASER_NAME": true, "PURCHASER_INN": true, "ORGANIZATION_NAME": true,
		"PRODUCT_TYPE_NAME": true, "AMOUNT": true, "PRICE": true,
		"CURRENCY_NAME": true, "BASIS_TYPE_NAME": true, "PRODUCT_BASIS_PRICE": true,
	}

	for name := range wantRequired {
		fd, ok := Lookup(name)
		if !ok {
			t.Errorf("обязательное поле %q не найдено в схеме", name)
			continue
		}
		if !fd.Required {
			t.Errorf("поле %q должно быть Required=true", name)
		}
		if fd.FilledBy != FilledByParticipant {
			t.Errorf("обязательное поле %q должно быть participant, а filled_by=%q", name, fd.FilledBy)
		}
	}

	gotRequired := 0
	for _, fd := range Schema {
		if fd.Required {
			gotRequired++
			if !wantRequired[fd.Name] {
				t.Errorf("неожиданно обязательное поле %q (нет в списке 18)", fd.Name)
			}
		}
	}
	if gotRequired != 18 {
		t.Errorf("ожидалось ровно 18 обязательных полей, получено %d", gotRequired)
	}
}

func TestSchema_CurrencyRequiredFix(t *testing.T) {
	name, _ := Lookup("CURRENCY_NAME")
	if !name.Required || name.FilledBy != FilledByParticipant {
		t.Errorf("CURRENCY_NAME должно быть Required participant, получено Required=%v filled_by=%q", name.Required, name.FilledBy)
	}
	code, _ := Lookup("CURRENCY_CODE")
	if code.Required || code.FilledBy != FilledBySystem {
		t.Errorf("CURRENCY_CODE должно быть НЕ обязательным system, получено Required=%v filled_by=%q", code.Required, code.FilledBy)
	}
}

func TestSchema_Lookup_Found(t *testing.T) {
	fd, ok := Lookup("CONTRACT_NUMBER")
	if !ok {
		t.Fatal("CONTRACT_NUMBER не найден в схеме")
	}
	if fd.Name != "CONTRACT_NUMBER" {
		t.Errorf("ожидалось Name=CONTRACT_NUMBER, получено %q", fd.Name)
	}
	if fd.Kind != contractv1.FieldKind_FIELD_KIND_FREE_TEXT {
		t.Errorf("ожидалось Kind=FIELD_KIND_FREE_TEXT, получено %v", fd.Kind)
	}
	if fd.Type != FieldTypeVarchar {
		t.Errorf("ожидалось Type=VARCHAR, получено %q", fd.Type)
	}
	if !fd.Required {
		t.Error("ожидалось Required=true")
	}
}

func TestSchema_Lookup_NotFound(t *testing.T) {
	_, ok := Lookup("NONEXISTENT")
	if ok {
		t.Error("ожидалось ok=false для несуществующего поля NONEXISTENT")
	}
}

func TestEnrich_SetsKindAndRequired(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"CONTRACT_NUMBER": {
			Value:      "Д-2024-001",
			Confidence: 0.95,
		},
	}

	result := Enrich(fields)

	fv, ok := result["CONTRACT_NUMBER"]
	if !ok {
		t.Fatal("CONTRACT_NUMBER отсутствует в результате Enrich")
	}
	if fv.Kind != contractv1.FieldKind_FIELD_KIND_FREE_TEXT {
		t.Errorf("ожидалось Kind=FIELD_KIND_FREE_TEXT, получено %v", fv.Kind)
	}
	if !fv.Required {
		t.Error("ожидалось Required=true")
	}
}

func TestEnrich_ReferenceMatched(t *testing.T) {
	fields := map[string]*contractv1.FieldValue{
		"CURRENCY_NAME": {Value: "Российский рубль", Confidence: 0.9},
		"DELIVERY_METHOD_NAME": {Value: "телепортация", Confidence: 0.5},
		"CONTRACT_NUMBER": {Value: "Д-2024-001", Confidence: 0.95},
	}

	result := Enrich(fields)

	if !result["CURRENCY_NAME"].ReferenceMatched {
		t.Error("CURRENCY_NAME=Российский рубль должно дать ReferenceMatched=true")
	}
	if result["DELIVERY_METHOD_NAME"].ReferenceMatched {
		t.Error("DELIVERY_METHOD_NAME с неизвестным значением должно дать ReferenceMatched=false")
	}
	if result["CONTRACT_NUMBER"].ReferenceMatched {
		t.Error("FREE_TEXT поле CONTRACT_NUMBER не должно матчиться по справочнику")
	}
}

func TestEnrich_ReturnsParticipantPerimeterOnly(t *testing.T) {
	var wantParticipant int
	for _, fd := range Schema {
		if fd.FilledBy == FilledByParticipant {
			wantParticipant++
		}
	}

	result := Enrich(map[string]*contractv1.FieldValue{})

	if len(result) != wantParticipant {
		t.Errorf("ожидалось %d participant-полей после Enrich, получено %d", wantParticipant, len(result))
	}

	for _, fd := range Schema {
		if fd.FilledBy == FilledBySystem {
			if _, ok := result[fd.Name]; ok {
				t.Errorf("system-поле %q не должно попадать в ответ Enrich", fd.Name)
			}
		}
	}

	fv, ok := result["DELIVERY_DATE"]
	if !ok {
		t.Fatal("DELIVERY_DATE (participant) отсутствует после Enrich")
	}
	if fv.Value != "" {
		t.Errorf("ожидалось Value=\"\", получено %q", fv.Value)
	}
	if fv.Confidence != 0 {
		t.Errorf("ожидалось Confidence=0, получено %f", fv.Confidence)
	}
}
