package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExtractDigitalText_InvalidPDF(t *testing.T) {
	text, err := extractDigitalText([]byte("это не PDF, а просто текст"))
	if err == nil {
		t.Error("extractDigitalText: ожидалась ошибка для невалидного PDF")
	}
	if text != "" {
		t.Errorf("extractDigitalText: ожидалась пустая строка при ошибке, получено %q", text)
	}
}

func TestExtractDigitalText_Empty(t *testing.T) {
	text, err := extractDigitalText([]byte{})
	if err == nil {
		t.Error("extractDigitalText: ожидалась ошибка для пустого ввода")
	}
	if text != "" {
		t.Errorf("extractDigitalText: ожидалась пустая строка, получено %q", text)
	}
}

func TestIsTextMeaningful_True(t *testing.T) {
	text := "Договор купли-продажи ценных бумаг между сторонами заключён в соответствии"
	if !isTextMeaningful(text) {
		t.Error("isTextMeaningful: должен вернуть true для осмысленного текста")
	}
}

func TestIsTextMeaningful_False_Short(t *testing.T) {
	if isTextMeaningful("Привет") {
		t.Error("isTextMeaningful: должен вернуть false для короткого текста")
	}
}

func TestIsTextMeaningful_False_Empty(t *testing.T) {
	if isTextMeaningful("") {
		t.Error("isTextMeaningful: должен вернуть false для пустой строки")
	}
}

func TestIsTextMeaningful_False_Symbols(t *testing.T) {
	if isTextMeaningful("!@#$%^&*()_+-=[]{}|;':\",./<>?") {
		t.Error("isTextMeaningful: должен вернуть false для строки без букв")
	}
}

func TestValidateImageData_PNG(t *testing.T) {
	png := CreateMinimalPNG()
	if err := validateImageData(png); err != nil {
		t.Errorf("validateImageData PNG: неожиданная ошибка: %v", err)
	}
}

func TestValidateImageData_JPEG(t *testing.T) {
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46}
	if err := validateImageData(jpeg); err != nil {
		t.Errorf("validateImageData JPEG: неожиданная ошибка: %v", err)
	}
}

func TestValidateImageData_BMP(t *testing.T) {
	bmp := []byte{0x42, 0x4D, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	if err := validateImageData(bmp); err != nil {
		t.Errorf("validateImageData BMP: неожиданная ошибка: %v", err)
	}
}

func TestValidateImageData_Invalid(t *testing.T) {
	invalid := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07}
	if err := validateImageData(invalid); err == nil {
		t.Error("validateImageData: должен вернуть ошибку для невалидного формата")
	}
}

func TestValidateImageData_TooSmall(t *testing.T) {
	if err := validateImageData([]byte{0x89}); err == nil {
		t.Error("validateImageData: должен вернуть ошибку для слишком маленького файла")
	}
}

func TestCreateMinimalPNG(t *testing.T) {
	data := CreateMinimalPNG()
	if len(data) == 0 {
		t.Error("CreateMinimalPNG: вернул пустые данные")
	}
	if data[0] != 0x89 || data[1] != 0x50 {
		t.Error("CreateMinimalPNG: неверная PNG сигнатура")
	}
}

func TestPDFProcessor_ExtractTextFromImage_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"text":        "Договор купли-продажи",
			"confidence":  0.92,
			"elapsed_sec": 0.5,
		})
	}))
	defer server.Close()

	ocrClient := NewOCRClient(server.URL, 10*time.Second, "ru,en")
	processor := NewPDFProcessor(ocrClient)

	pngData := CreateMinimalPNG()
	text, err := processor.ExtractTextFromImage(context.Background(), pngData, "test.png")
	if err != nil {
		t.Fatalf("ExtractTextFromImage() ошибка: %v", err)
	}
	if text != "Договор купли-продажи" {
		t.Errorf("ExtractTextFromImage(): ожидалось %q, получено %q", "Договор купли-продажи", text)
	}
}

func TestPDFProcessor_ExtractTextFromImage_InvalidFormat(t *testing.T) {
	ocrClient := NewOCRClient("http://localhost:5001", 10*time.Second, "ru,en")
	processor := NewPDFProcessor(ocrClient)

	_, err := processor.ExtractTextFromImage(context.Background(), []byte("not an image"), "test.txt")
	if err == nil {
		t.Error("ExtractTextFromImage() должен вернуть ошибку для невалидного формата")
	}
}

func TestPDFProcessor_ExtractTextFromImage_OCRError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"detail":"OCR error"}`))
	}))
	defer server.Close()

	ocrClient := NewOCRClient(server.URL, 10*time.Second, "ru,en")
	processor := NewPDFProcessor(ocrClient)

	_, err := processor.ExtractTextFromImage(context.Background(), CreateMinimalPNG(), "test.png")
	if err == nil {
		t.Error("ExtractTextFromImage() должен вернуть ошибку при ошибке OCR сервиса")
	}
}