package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"
)

func imageMIME(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".tif", ".tiff":
		return "image/tiff"
	case ".bmp":
		return "image/bmp"
	default:
		return "image/png"
	}
}

type OCRResult struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	ElapsedSec float64 `json:"elapsed_sec"`
}

type OCRClient struct {
	baseURL    string
	httpClient *http.Client
	lang       string
}

func NewOCRClient(baseURL string, timeout time.Duration, lang string) *OCRClient {
	return &OCRClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		lang: lang,
	}
}

func (c *OCRClient) RecognizeImage(ctx context.Context, imageData []byte, filename string) (*OCRResult, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if err := writer.WriteField("lang", c.lang); err != nil {
		return nil, fmt.Errorf("ocr: ошибка записи поля lang: %w", err)
	}
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition",
		fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	partHeader.Set("Content-Type", imageMIME(filename))
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return nil, fmt.Errorf("ocr: ошибка создания form file: %w", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(imageData)); err != nil {
		return nil, fmt.Errorf("ocr: ошибка копирования данных изображения: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("ocr: ошибка закрытия multipart writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/ocr", body)
	if err != nil {
		return nil, fmt.Errorf("ocr: ошибка создания запроса: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	slog.Debug("OCR запрос отправлен",
		"url", req.URL.String(),
		"filename", filename,
		"size_bytes", len(imageData),
	)

	start := time.Now()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ocr: HTTP запрос не выполнен (сервис недоступен?): %w", err)
	}
	defer resp.Body.Close()

	elapsed := time.Since(start)

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ocr: ошибка чтения ответа: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ocr: сервис вернул статус %d: %s", resp.StatusCode, string(respBody))
	}

	var result OCRResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("ocr: ошибка парсинга ответа JSON: %w", err)
	}

	slog.Info("OCR выполнен",
		"filename", filename,
		"text_len", len(result.Text),
		"confidence", result.Confidence,
		"elapsed_total", elapsed,
		"elapsed_ocr", result.ElapsedSec,
	)

	return &result, nil
}

func (c *OCRClient) IsAvailable(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return false
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Warn("EasyOCR сервис недоступен", "url", c.baseURL, "error", err)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}