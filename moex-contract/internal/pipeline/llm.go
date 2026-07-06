package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)


type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Format string `json:"format"` 
}

type ollamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
	Error    string `json:"error,omitempty"`
}


const promptTemplate = `Ты — система извлечения данных из контрактов на русском языке.
Из текста ниже извлеки поля в формате JSON.

Извлекай значения из текста договора. Если данные в тексте ЕСТЬ — извлекай их.
Если же значения в тексте НЕТ — не придумывай его: оставь value: "", confidence: 0.0.
Особенно не достраивай из общих знаний товар, адреса и ГОСТы у рамочного договора
без спецификации — там этих данных может не быть, и пустое поле это нормально.

Для каждого поля укажи: "value" (строка) и "confidence" (от 0.0 до 1.0).
Если поле не найдено — value: "", confidence: 0.0.
Даты форматируй как YYYY-MM-DD.
Булевые значения: "true" или "false".
Числа — только цифры (точка как десятичный разделитель), без пробелов и символов валют.

Несколько подсказок по полям:
- GLUTEN_PERCENTAGE — массовая доля клейковины, % (только число).
- PROTEIN_PERCENTAGE — массовая доля белка/протеина, % (только число).
- *_ZIP_CODE — почтовый индекс (6 цифр) ОТДЕЛЬНО от адреса; если адрес содержит
  индекс — вынеси его в *_ZIP_CODE, а в *_ADDRESS оставь адрес без индекса.
- ORIGIN_GOODS_NAME — страна происхождения товара (например Российская Федерация).
- CALCULATION_TYPE_NAME — порядок расчётов (предоплата, оплата по факту поставки,
  отсрочка платежа, аккредитив и т.п.) — как указано в договоре.
- PRICE — цена за ОДНУ тонну (за единицу), НЕ общая сумма договора. Если в тексте
  только итоговая сумма — раздели её на объём (AMOUNT) и укажи цену за тонну.
- *_RF_SUBJECT_NAME — субъект РФ (область/край/республика, например «Краснодарский край»),
  а НЕ страна. Не пиши сюда «Российская Федерация».
- ORGANIZATION_NAME/ORGANIZATION_INN — заявитель отчёта; если отчёт подаёт
  продавец, это та же организация, что MANUFACTURER_NAME/MANUFACTURER_INN.
- DELIVERY_TYPE_NAME — условия поставки Incoterms 2020, один код из:
  EXW, FCA, FAS, FOB, CFR, CIF, CPT, CIP, DAP, DPU, DDP.
- DELIVERY_METHOD_NAME — один из: железнодорожный транспорт, автомобильный
  транспорт, водный, воздушный, иное.
- BASIS_TYPE_NAME — базис поставки (склад продавца, элеватор продавца, франко-склад,
  франко-вагон станция отправления/назначения, порт, элеватор, экспортная
  железнодорожная станция и т.п.); если иной — как в тексте.
- CURRENCY_NAME — российский рубль, доллар США, евро, китайский юань, тенге,
  дирхам, турецкая лира; если иная — как в тексте.

Список полей для извлечения (ровно эти 55 кодов, периметр участника):
CONTRACT_NUMBER, CONTRACT_DATE, CONTRACT_START_DATE, DELIVERY_DATE,
AGREEMENT_NUMBER, AGREEMENT_DATE, AGREEMENT_START_DATE, PRICE_DETERMINING_DATE,
MANUFACTURER_NAME, MANUFACTURER_INN, MANUFACTURER_ZIP_CODE,
MANUFACTURER_RF_SUBJECT_NAME, MANUFACTURER_ADDRESS,
PURCHASER_NAME, PURCHASER_INN, ORGANIZATION_NAME, ORGANIZATION_INN,
OWNER_NAME, OWNER_INN, FAMILY_NAME,
PRODUCT_TYPE_NAME, ORIGIN_GOODS_NAME, AMOUNT, PRICE, CURRENCY_NAME,
PRODUCT_BASIS_PRICE, HARVEST_YEAR, PROTEIN_PERCENTAGE, GLUTEN_PERCENTAGE,
NORMATIVE_ACT_REQUISITES, CALCULATION_TYPE_NAME,
DELIVERY_TYPE_NAME, DELIVERY_METHOD_NAME, BASIS_TYPE_NAME, PORT_NAME,
DELIVERY_ZIP_CODE, DELIVERY_RF_SUBJECT_NAME, DELIVERY_ADDRESS,
DELIVERY_COUNTRY_NAME,
PRODUCTION_PLACE_TYPE, SHIPMENT_PLACE_TYPE,
SHIPMENT_ZIP_CODE, SHIPMENT_RF_SUBJECT_NAME, SHIPMENT_ADDRESS, SHIPMENT_FACT_DATE,
TRANS_COST_FROM_MFC, TRANS_COST_FROM_SHIP,
TRANSPORT_INCLUDED_PLACE_NAME, TRANSPORT_INCLUDED_PLACE_TYPE,
IS_EXPORT_DELIVERY_FLAG, IS_PRICE_NDS, IS_PRICE_TRANSPORTATION_COSTS,
IS_AFFILIATION_FLAG, IS_INTERDEPENDENCE_FLAG, IS_PREFERENTIAL_PRICING

Текст контракта:
{{OCR_TEXT}}

Ответь ТОЛЬКО валидным JSON объектом без markdown-обёрток.`


type FieldExtraction struct {
	Value      string  `json:"value"`
	Confidence float32 `json:"confidence"`
}


type LLMClient struct {
	baseURL    string
	model      string
	httpClient *http.Client
	maxRetries int
}

const defaultMaxRetries = 2

func NewLLMClient(baseURL, model string, timeout time.Duration) *LLMClient {
	return &LLMClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		httpClient: &http.Client{Timeout: timeout},
		maxRetries: defaultMaxRetries,
	}
}

func (c *LLMClient) SetMaxRetries(n int) {
	if n > 0 {
		c.maxRetries = n
	}
}

func (c *LLMClient) BuildPrompt(ocrText string) string {
	return strings.ReplaceAll(promptTemplate, "{{OCR_TEXT}}", ocrText)
}

func (c *LLMClient) ExtractFields(
	ctx context.Context,
	ocrText string,
) (map[string]*contractv1.FieldValue, error) {
	prompt := c.BuildPrompt(ocrText)

	var lastErr error
	for attempt := 1; attempt <= c.maxRetries; attempt++ {
		slog.Info("llm: запрос к Ollama",
			"attempt", attempt,
			"model", c.model,
			"text_len", len(ocrText),
		)

		raw, err := c.callOllama(ctx, prompt)
		if err != nil {
			lastErr = fmt.Errorf("попытка %d — HTTP-ошибка: %w", attempt, err)
			slog.Warn("llm: HTTP-ошибка", "attempt", attempt, "error", err)
			if waitErr := c.waitBeforeRetry(ctx, attempt); waitErr != nil {
				return nil, waitErr
			}
			continue
		}

		result, err := c.parseRawJSON(raw)
		if err != nil {
			lastErr = fmt.Errorf("попытка %d — ошибка парсинга: %w", attempt, err)
			slog.Warn("llm: ошибка парсинга JSON",
				"attempt", attempt,
				"error", err,
				"raw_preview", truncate(raw, 300),
			)
			if waitErr := c.waitBeforeRetry(ctx, attempt); waitErr != nil {
				return nil, waitErr
			}
			continue
		}

		slog.Info("llm: поля успешно извлечены", "fields_returned", len(result))
		return result, nil
	}

	return nil, fmt.Errorf("llm: все %d попытки исчерпаны: %w", c.maxRetries, lastErr)
}

func (c *LLMClient) callOllama(ctx context.Context, prompt string) (string, error) {
	body, err := json.Marshal(ollamaRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
		Format: "json",
	})
	if err != nil {
		return "", fmt.Errorf("маршалинг запроса: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost,
		c.baseURL+"/api/generate",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("создание HTTP-запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("выполнение HTTP-запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		preview, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("Ollama вернула статус %d: %s", resp.StatusCode, string(preview))
	}

	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("декодирование ответа Ollama: %w", err)
	}
	if ollamaResp.Error != "" {
		return "", fmt.Errorf("Ollama вернула ошибку: %s", ollamaResp.Error)
	}

	return ollamaResp.Response, nil
}

func (c *LLMClient) parseRawJSON(raw string) (map[string]*contractv1.FieldValue, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return nil, fmt.Errorf("пустой ответ от LLM")
	}

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &rawMap); err != nil {
		return nil, fmt.Errorf("невалидный JSON от LLM: %w", err)
	}

	result := make(map[string]*contractv1.FieldValue, len(rawMap))
	for fieldName, rm := range rawMap {
		fe := parseFieldValue(rm)
		result[fieldName] = &contractv1.FieldValue{
			Value:      fe.Value,
			Confidence: fe.Confidence,
			Kind:       contractv1.FieldKind_FIELD_KIND_UNSPECIFIED,
			Required:   false,
		}
	}
	return result, nil
}

func parseFieldValue(rm json.RawMessage) FieldExtraction {
	trimmed := strings.TrimSpace(string(rm))
	if trimmed == "" || trimmed == "null" {
		return FieldExtraction{}
	}

	if trimmed[0] == '{' {
		var fe FieldExtraction
		if err := json.Unmarshal(rm, &fe); err == nil {
			return fe
		}
	}

	var s string
	if err := json.Unmarshal(rm, &s); err == nil {
		return FieldExtraction{Value: s, Confidence: 0}
	}

	return FieldExtraction{Value: strings.Trim(trimmed, `"`), Confidence: 0}
}

func (c *LLMClient) waitBeforeRetry(ctx context.Context, attempt int) error {
	delay := time.Duration(attempt) * 2 * time.Second
	select {
	case <-ctx.Done():
		return fmt.Errorf("контекст отменён во время ожидания retry: %w", ctx.Err())
	case <-time.After(delay):
		return nil
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "…"
}