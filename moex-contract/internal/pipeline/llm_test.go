package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)


func TestBuildPrompt_ContainsOCRText(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	text := "Договор поставки пшеницы №123"
	prompt := c.BuildPrompt(text)

	if !strings.Contains(prompt, text) {
		t.Errorf("промпт должен содержать OCR-текст %q", text)
	}
	if strings.Contains(prompt, "{{OCR_TEXT}}") {
		t.Error("маркер {{OCR_TEXT}} не был заменён")
	}
}

func TestBuildPrompt_ContainsRequiredFields(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	prompt := c.BuildPrompt("тест")
	for _, field := range []string{
		"CONTRACT_NUMBER", "CONTRACT_DATE", "PRICE",
		"AMOUNT", "CURRENCY_NAME", "MANUFACTURER_NAME", "PURCHASER_NAME",
	} {
		if !strings.Contains(prompt, field) {
			t.Errorf("промпт должен упоминать поле %s", field)
		}
	}
}


func TestParseRawJSON_ValidResponse(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	raw := `{
		"CONTRACT_NUMBER": {"value": "123/2024",   "confidence": 0.95},
		"CONTRACT_DATE":   {"value": "2024-03-15", "confidence": 0.90},
		"PRICE":           {"value": "15000",      "confidence": 0.85},
		"CURRENCY_CODE":   {"value": "RUB",        "confidence": 0.99}
	}`
	result, err := c.parseRawJSON(raw)
	if err != nil {
		t.Fatalf("parseRawJSON вернула ошибку: %v", err)
	}
	want := map[string]string{
		"CONTRACT_NUMBER": "123/2024",
		"CONTRACT_DATE":   "2024-03-15",
		"PRICE":           "15000",
		"CURRENCY_CODE":   "RUB",
	}
	for field, wantVal := range want {
		fv, ok := result[field]
		if !ok {
			t.Errorf("поле %s отсутствует", field)
			continue
		}
		if fv.Value != wantVal {
			t.Errorf("%s: value=%q, хотели %q", field, fv.Value, wantVal)
		}
	}
}

func TestParseRawJSON_MarkdownWrapper(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	raw := "```json\n{\"CONTRACT_NUMBER\": {\"value\": \"АБВ-001\", \"confidence\": 0.9}}\n```"
	result, err := c.parseRawJSON(raw)
	if err != nil {
		t.Fatalf("ошибка при markdown-обёртке: %v", err)
	}
	fv, ok := result["CONTRACT_NUMBER"]
	if !ok {
		t.Fatal("CONTRACT_NUMBER должен присутствовать после снятия обёртки")
	}
	if fv.Value != "АБВ-001" {
		t.Errorf("ожидали 'АБВ-001', получили %q", fv.Value)
	}
}

func TestParseRawJSON_Empty(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	_, err := c.parseRawJSON("   ")
	if err == nil {
		t.Error("ожидали ошибку на пустой строке")
	}
}

func TestParseRawJSON_InvalidJSON(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	_, err := c.parseRawJSON("not json at all")
	if err == nil {
		t.Error("ожидали ошибку на невалидном JSON")
	}
}

func TestParseRawJSON_ZeroConfidence(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	raw := `{"HARVEST_YEAR": {"value": "", "confidence": 0.0}}`
	result, err := c.parseRawJSON(raw)
	if err != nil {
		t.Fatalf("ошибка: %v", err)
	}
	fv := result["HARVEST_YEAR"]
	if fv == nil || fv.Value != "" || fv.Confidence != 0.0 {
		t.Errorf("неожиданное значение: %+v", fv)
	}
}

func TestParseRawJSON_MissingFieldAbsent(t *testing.T) {
	c := NewLLMClient("http://localhost:11434", "qwen2.5:7b", 10*time.Second)
	raw := `{"CONTRACT_NUMBER": {"value": "X", "confidence": 0.5}}`
	result, err := c.parseRawJSON(raw)
	if err != nil {
		t.Fatalf("ошибка: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("ожидали 1 поле, получили %d", len(result))
	}
	if _, exists := result["PRICE"]; exists {
		t.Error("PRICE не должен присутствовать, если LLM его не вернула")
	}
}


func ollamaServerMock(resp ollamaResponse) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
}

func TestExtractFields_Success(t *testing.T) {
	ts := ollamaServerMock(ollamaResponse{
		Response: `{"CONTRACT_NUMBER":{"value":"TEST-2024","confidence":0.97},"CURRENCY_CODE":{"value":"RUB","confidence":1.0}}`,
		Done:     true,
	})
	defer ts.Close()

	c := NewLLMClient(ts.URL, "qwen2.5:7b", 10*time.Second)
	result, err := c.ExtractFields(context.Background(), "Текст контракта")
	if err != nil {
		t.Fatalf("ExtractFields вернула ошибку: %v", err)
	}
	if fv := result["CONTRACT_NUMBER"]; fv == nil || fv.Value != "TEST-2024" {
		t.Errorf("CONTRACT_NUMBER: ожидали 'TEST-2024', получили %+v", fv)
	}
}

func TestExtractFields_RetryOnServerError(t *testing.T) {
	attempts := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			http.Error(w, "временная ошибка", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(ollamaResponse{
			Response: `{"AMOUNT":{"value":"1000","confidence":0.88}}`,
			Done:     true,
		})
	}))
	defer ts.Close()

	c := NewLLMClient(ts.URL, "qwen2.5:7b", 5*time.Second)
	c.maxRetries = 3

	result, err := c.ExtractFields(context.Background(), "текст")
	if err != nil {
		t.Fatalf("должна восстановиться после retry: %v", err)
	}
	if fv := result["AMOUNT"]; fv == nil || fv.Value != "1000" {
		t.Errorf("AMOUNT: ожидали '1000', получили %+v", fv)
	}
	if attempts != 3 {
		t.Errorf("ожидали 3 попытки, было %d", attempts)
	}
}

func TestExtractFields_AllRetriesExhausted(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "503", http.StatusServiceUnavailable)
	}))
	defer ts.Close()

	c := NewLLMClient(ts.URL, "qwen2.5:7b", 2*time.Second)
	c.maxRetries = 2

	_, err := c.ExtractFields(context.Background(), "текст")
	if err == nil {
		t.Error("ожидали ошибку когда все retry исчерпаны")
	}
	if !strings.Contains(err.Error(), "исчерпаны") {
		t.Errorf("ожидали 'исчерпаны' в сообщении, получили: %v", err)
	}
}

func TestExtractFields_ContextCancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	c := NewLLMClient(ts.URL, "qwen2.5:7b", 10*time.Second)
	_, err := c.ExtractFields(ctx, "текст")
	if err == nil {
		t.Error("ожидали ошибку при отмене контекста")
	}
}

func TestExtractFields_OllamaErrorField(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ollamaResponse{
			Error: "model 'qwen2.5:7b' not found",
		})
	}))
	defer ts.Close()

	c := NewLLMClient(ts.URL, "qwen2.5:7b", 5*time.Second)
	c.maxRetries = 1

	_, err := c.ExtractFields(context.Background(), "текст")
	if err == nil {
		t.Error("ожидали ошибку при наличии поля error в ответе Ollama")
	}
}


func TestTruncate(t *testing.T) {
	type tc struct {
		input  string
		maxLen int
		want   string
	}
	cases := []tc{
		{input: "hello", maxLen: 10, want: "hello"},
		{input: "hello world", maxLen: 5, want: "hello…"},
		{input: "", maxLen: 5, want: ""},
		{input: "abc", maxLen: 3, want: "abc"},
		{input: "abcd", maxLen: 3, want: "abc…"},
	}
	for _, c := range cases {
		got := truncate(c.input, c.maxLen)
		if got != c.want {
			t.Errorf("truncate(%q, %d) = %q, хотели %q", c.input, c.maxLen, got, c.want)
		}
	}
}