package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	envKeys := []string{
		"SERVER_PORT", "SERVER_READ_TIMEOUT", "SERVER_WRITE_TIMEOUT", "SERVER_MAX_RECEIVE_SIZE",
		"OLLAMA_BASE_URL", "OLLAMA_MODEL", "OLLAMA_TIMEOUT", "OLLAMA_MAX_RETRIES",
		"OCR_BASE_URL", "OCR_TIMEOUT", "OCR_FALLBACK_TESSERACT", "OCR_TESSERACT_LANG",
		"SESSION_TTL", "SESSION_CLEANUP_INTERVAL",
	}
	for _, k := range envKeys {
		os.Unsetenv(k)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() вернул ошибку: %v", err)
	}
	if cfg.Server.Port != "8080" {
		t.Errorf("Server.Port: ожидалось 8080, получено %s", cfg.Server.Port)
	}
	if cfg.Ollama.BaseURL != "http://localhost:11434" {
		t.Errorf("Ollama.BaseURL: ожидалось http://localhost:11434, получено %s", cfg.Ollama.BaseURL)
	}
	if cfg.Ollama.Model != "qwen2.5:7b" {
		t.Errorf("Ollama.Model: ожидалось qwen2.5:7b, получено %s", cfg.Ollama.Model)
	}
	if cfg.OCR.BaseURL != "http://localhost:5001" {
		t.Errorf("OCR.BaseURL: ожидалось http://localhost:5001, получено %s", cfg.OCR.BaseURL)
	}
	if cfg.Session.TTL != 60*time.Minute {
		t.Errorf("Session.TTL: ожидалось 60m, получено %v", cfg.Session.TTL)
	}
	if cfg.Server.MaxReceiveMessageSize != 32*1024*1024 {
		t.Errorf("MaxReceiveMessageSize: ожидалось %d, получено %d", 32*1024*1024, cfg.Server.MaxReceiveMessageSize)
	}
	if !cfg.OCR.FallbackToTesseract {
		t.Error("OCR.FallbackToTesseract: ожидалось true")
	}
}

func TestLoad_FromEnv(t *testing.T) {
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("OLLAMA_MODEL", "mistral:7b")
	os.Setenv("SESSION_TTL", "30m")
	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("OLLAMA_MODEL")
		os.Unsetenv("SESSION_TTL")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() вернул ошибку: %v", err)
	}
	if cfg.Server.Port != "9090" {
		t.Errorf("Server.Port: ожидалось 9090, получено %s", cfg.Server.Port)
	}
	if cfg.Ollama.Model != "mistral:7b" {
		t.Errorf("Ollama.Model: ожидалось mistral:7b, получено %s", cfg.Ollama.Model)
	}
	if cfg.Session.TTL != 30*time.Minute {
		t.Errorf("Session.TTL: ожидалось 30m, получено %v", cfg.Session.TTL)
	}
}

func TestLoad_ValidationError_EmptyPort(t *testing.T) {
	os.Setenv("SERVER_PORT", "")
	defer os.Unsetenv("SERVER_PORT")

	_, err := Load()
	if err == nil {
		t.Error("Load() должен вернуть ошибку при явно пустом SERVER_PORT")
	}
}

func TestLoad_ValidationError_EmptyModel(t *testing.T) {
	os.Setenv("OLLAMA_MODEL", "")
	defer os.Unsetenv("OLLAMA_MODEL")

	_, err := Load()
	if err == nil {
		t.Error("Load() должен вернуть ошибку при явно пустом OLLAMA_MODEL")
	}
}

func TestLoad_ValidationError_SmallMaxSize(t *testing.T) {
	os.Setenv("SERVER_MAX_RECEIVE_SIZE", "512")
	defer os.Unsetenv("SERVER_MAX_RECEIVE_SIZE")

	_, err := Load()
	if err == nil {
		t.Error("Load() должен вернуть ошибку при SERVER_MAX_RECEIVE_SIZE < 1 MiB")
	}
}

func TestServerConfig_Addr(t *testing.T) {
	cfg := &ServerConfig{Port: "8080"}
	if cfg.Addr() != ":8080" {
		t.Errorf("Addr(): ожидалось :8080, получено %s", cfg.Addr())
	}
}

func TestGetDurationEnv_InvalidFallback(t *testing.T) {
	os.Setenv("TEST_DURATION", "not-a-duration")
	defer os.Unsetenv("TEST_DURATION")

	result := getDurationEnv("TEST_DURATION", 10*time.Second)
	if result != 10*time.Second {
		t.Errorf("getDurationEnv: ожидался дефолт 10s, получено %v", result)
	}
}

func TestLookupEnv_NotSet(t *testing.T) {
	os.Unsetenv("LOOKUP_TEST_KEY")
	result := lookupEnv("LOOKUP_TEST_KEY", "fallback")
	if result != "fallback" {
		t.Errorf("lookupEnv: ожидалось fallback, получено %s", result)
	}
}

func TestLookupEnv_SetToEmpty(t *testing.T) {
	os.Setenv("LOOKUP_TEST_KEY", "")
	defer os.Unsetenv("LOOKUP_TEST_KEY")

	result := lookupEnv("LOOKUP_TEST_KEY", "fallback")
	if result != "" {
		t.Errorf("lookupEnv: ожидалась пустая строка, получено %s", result)
	}
}