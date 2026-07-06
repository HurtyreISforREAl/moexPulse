package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func mockOCRServer(t *testing.T, statusCode int, response any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		if response != nil {
			json.NewEncoder(w).Encode(response)
		}
	}))
}

func TestOCRClient_RecognizeImage_Success(t *testing.T) {
	expectedText := "Договор купли-продажи №123"
	server := mockOCRServer(t, http.StatusOK, map[string]any{
		"text":        expectedText,
		"confidence":  0.95,
		"elapsed_sec": 1.23,
		"blocks":      []any{},
	})
	defer server.Close()

	client := NewOCRClient(server.URL, 10*time.Second, "ru,en")

	fakeImage := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	}

	result, err := client.RecognizeImage(context.Background(), fakeImage, "test.png")
	if err != nil {
		t.Fatalf("RecognizeImage() вернул ошибку: %v", err)
	}
	if result.Text != expectedText {
		t.Errorf("Text: ожидалось %q, получено %q", expectedText, result.Text)
	}
	if result.Confidence != 0.95 {
		t.Errorf("Confidence: ожидалось 0.95, получено %f", result.Confidence)
	}
}

func TestOCRClient_RecognizeImage_ServiceError(t *testing.T) {
	server := mockOCRServer(t, http.StatusInternalServerError, map[string]any{
		"detail": "OCR внутренняя ошибка",
	})
	defer server.Close()

	client := NewOCRClient(server.URL, 10*time.Second, "ru,en")

	_, err := client.RecognizeImage(context.Background(), []byte("fake"), "test.png")
	if err == nil {
		t.Error("RecognizeImage() должен вернуть ошибку при статусе 500")
	}
}

func TestOCRClient_RecognizeImage_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer server.Close()

	client := NewOCRClient(server.URL, 50*time.Millisecond, "ru,en")

	_, err := client.RecognizeImage(context.Background(), []byte("fake"), "test.png")
	if err == nil {
		t.Error("RecognizeImage() должен вернуть ошибку при таймауте")
	}
}

func TestOCRClient_RecognizeImage_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("не валидный JSON {{{"))
	}))
	defer server.Close()

	client := NewOCRClient(server.URL, 10*time.Second, "ru,en")

	_, err := client.RecognizeImage(context.Background(), []byte("fake"), "test.png")
	if err == nil {
		t.Error("RecognizeImage() должен вернуть ошибку при невалидном JSON")
	}
}

func TestOCRClient_IsAvailable_True(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewOCRClient(server.URL, 5*time.Second, "ru,en")
	if !client.IsAvailable(context.Background()) {
		t.Error("IsAvailable() должен вернуть true когда сервис доступен")
	}
}

func TestOCRClient_IsAvailable_False(t *testing.T) {
	client := NewOCRClient("http://localhost:19999", 1*time.Second, "ru,en")
	if client.IsAvailable(context.Background()) {
		t.Error("IsAvailable() должен вернуть false когда сервис недоступен")
	}
}

func TestOCRClient_RecognizeImage_ContextCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer server.Close()

	client := NewOCRClient(server.URL, 10*time.Second, "ru,en")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.RecognizeImage(ctx, []byte("fake"), "test.png")
	if err == nil {
		t.Error("RecognizeImage() должен вернуть ошибку при отменённом контексте")
	}
}