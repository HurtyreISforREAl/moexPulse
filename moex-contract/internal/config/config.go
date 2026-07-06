package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server  ServerConfig
	Ollama  OllamaConfig
	OCR     OCRConfig
	Session SessionConfig
}

type ServerConfig struct {
	Port                  string
	ReadTimeout           time.Duration
	WriteTimeout          time.Duration
	MaxReceiveMessageSize int
}

type OllamaConfig struct {
	BaseURL    string
	Model      string
	Timeout    time.Duration
	MaxRetries int
}

type OCRConfig struct {
	BaseURL             string
	Timeout             time.Duration
	FallbackToTesseract bool
	EasyOCRLang string
	TesseractLang string
}

type SessionConfig struct {
	TTL             time.Duration
	CleanupInterval time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:                  lookupEnv("SERVER_PORT", "8080"),
			ReadTimeout:           getDurationEnv("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout:          getDurationEnv("SERVER_WRITE_TIMEOUT", 30*time.Second),
			MaxReceiveMessageSize: getIntEnv("SERVER_MAX_RECEIVE_SIZE", 32*1024*1024),
		},
		Ollama: OllamaConfig{
			BaseURL:    lookupEnv("OLLAMA_BASE_URL", "http://localhost:11434"),
			Model:      lookupEnv("OLLAMA_MODEL", "qwen2.5:7b"),
			Timeout:    getDurationEnv("OLLAMA_TIMEOUT", 120*time.Second),
			MaxRetries: getIntEnv("OLLAMA_MAX_RETRIES", 2),
		},
		OCR: OCRConfig{
			BaseURL:             lookupEnv("OCR_BASE_URL", "http://localhost:5001"),
			Timeout:             getDurationEnv("OCR_TIMEOUT", 60*time.Second),
			FallbackToTesseract: getBoolEnv("OCR_FALLBACK_TESSERACT", true),
			EasyOCRLang:         lookupEnv("OCR_EASYOCR_LANG", "ru,en"),
			TesseractLang:       lookupEnv("OCR_TESSERACT_LANG", "rus+eng"),
		},
		Session: SessionConfig{
			TTL:             getDurationEnv("SESSION_TTL", 60*time.Minute),
			CleanupInterval: getDurationEnv("SESSION_CLEANUP_INTERVAL", 5*time.Minute),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}

	slog.Info("конфигурация загружена",
		"server_port", cfg.Server.Port,
		"ollama_url", cfg.Ollama.BaseURL,
		"ollama_model", cfg.Ollama.Model,
		"ocr_url", cfg.OCR.BaseURL,
		"session_ttl", cfg.Session.TTL,
	)

	return cfg, nil
}

func (c *Config) validate() error {
	if c.Server.Port == "" {
		return fmt.Errorf("SERVER_PORT не может быть пустым")
	}
	if c.Ollama.BaseURL == "" {
		return fmt.Errorf("OLLAMA_BASE_URL не может быть пустым")
	}
	if c.Ollama.Model == "" {
		return fmt.Errorf("OLLAMA_MODEL не может быть пустым")
	}
	if c.Server.MaxReceiveMessageSize < 1*1024*1024 {
		return fmt.Errorf("SERVER_MAX_RECEIVE_SIZE должен быть не менее 1 MiB")
	}
	return nil
}

func (c *ServerConfig) Addr() string {
	return ":" + c.Port
}


func lookupEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

func getIntEnv(key string, defaultVal int) int {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		slog.Warn("не удалось разобрать int env, используется дефолт",
			"key", key, "value", val, "default", defaultVal)
		return defaultVal
	}
	return n
}

func getDurationEnv(key string, defaultVal time.Duration) time.Duration {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		slog.Warn("не удалось разобрать duration env, используется дефолт",
			"key", key, "value", val, "default", defaultVal)
		return defaultVal
	}
	return d
}

func getBoolEnv(key string, defaultVal bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		slog.Warn("не удалось разобрать bool env, используется дефолт",
			"key", key, "value", val, "default", defaultVal)
		return defaultVal
	}
	return b
}