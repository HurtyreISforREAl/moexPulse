package pipeline_test

import (
	"context"
	"testing"
	"time"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
	"github.com/team/moex-contract/internal/config"
	"github.com/team/moex-contract/internal/pipeline"
	"github.com/team/moex-contract/internal/session"
)

func newTestConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Port:         "8080",
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 5 * time.Second,
		},
		Ollama: config.OllamaConfig{
			BaseURL:    "http://localhost:11434",
			Model:      "qwen2.5:7b",
			Timeout:    5 * time.Second,
			MaxRetries: 1,
		},
		OCR: config.OCRConfig{
			BaseURL:       "http://localhost:5001",
			Timeout:       5 * time.Second,
			TesseractLang: "rus+eng",
		},
		Session: config.SessionConfig{
			TTL:             10 * time.Minute,
			CleanupInterval: 1 * time.Minute,
		},
	}
}

func newTestStore() *session.Store {
	return session.NewStore(10*time.Minute, 1*time.Minute)
}

func TestPipeline_Process_ReturnsSessionID(t *testing.T) {
	cfg := newTestConfig()
	store := newTestStore()
	defer store.Close()

	p := pipeline.NewPipeline(cfg, store)

	sessionID, err := p.Process(context.Background(), []byte("fake content"), "test.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if sessionID == "" {
		t.Fatal("session_id не должен быть пустым")
	}
}

func TestPipeline_Process_StorePendingImmediately(t *testing.T) {
	cfg := newTestConfig()
	store := newTestStore()
	defer store.Close()

	p := pipeline.NewPipeline(cfg, store)

	sessionID, err := p.Process(context.Background(), []byte("fake content"), "test.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	resp, ok := store.Get(sessionID)
	if !ok {
		t.Fatal("сессия должна существовать сразу после вызова Process")
	}
	if resp.Status != contractv1.ProcessStatus_PROCESS_STATUS_PENDING {
		t.Fatalf("ожидался PENDING сразу после запуска, получен: %v", resp.Status)
	}
}

func TestPipeline_Process_StoreUpdatedEventually(t *testing.T) {
	cfg := newTestConfig()
	store := newTestStore()
	defer store.Close()

	p := pipeline.NewPipeline(cfg, store)

	sessionID, err := p.Process(context.Background(), []byte("fake pdf content"), "test.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, ok := store.Get(sessionID)
		if !ok {
			t.Fatal("сессия исчезла из store")
		}

		switch resp.Status {
		case contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS,
			contractv1.ProcessStatus_PROCESS_STATUS_ERROR:
			t.Logf("горутина завершила работу: status=%v, error=%q", resp.Status, resp.ErrorMessage)
			return
		case contractv1.ProcessStatus_PROCESS_STATUS_PENDING:
			time.Sleep(200 * time.Millisecond)
		default:
			t.Fatalf("неожиданный статус: %v", resp.Status)
		}
	}

	t.Fatal("горутина не завершилась за отведённое время (15 секунд)")
}