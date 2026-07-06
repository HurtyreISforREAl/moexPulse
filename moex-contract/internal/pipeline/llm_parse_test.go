package pipeline

import "testing"

func TestParseMixedFormat(t *testing.T) {
	raw := `{
		"CONTRACT_NUMBER": {"value": "ЗП-114/2025", "confidence": 1.0},
		"AGREEMENT_NUMBER": "",
		"HARVEST_YEAR": 2025,
		"PRICE": "19080.80",
		"PORT_NAME": null
	}`
	c := &LLMClient{}
	res, err := c.parseRawJSON(raw)
	if err != nil {
		t.Fatalf("не должно падать на смешанном формате: %v", err)
	}
	if res["CONTRACT_NUMBER"].Value != "ЗП-114/2025" {
		t.Errorf("CONTRACT_NUMBER object: got %q", res["CONTRACT_NUMBER"].Value)
	}
	if res["AGREEMENT_NUMBER"].Value != "" {
		t.Errorf("AGREEMENT_NUMBER empty string: got %q", res["AGREEMENT_NUMBER"].Value)
	}
	if res["HARVEST_YEAR"].Value != "2025" {
		t.Errorf("HARVEST_YEAR number: got %q", res["HARVEST_YEAR"].Value)
	}
	if res["PRICE"].Value != "19080.80" {
		t.Errorf("PRICE string: got %q", res["PRICE"].Value)
	}
	t.Logf("OK: распознано полей=%d", len(res))
}
