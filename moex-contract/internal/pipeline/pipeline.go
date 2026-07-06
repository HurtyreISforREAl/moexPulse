package pipeline

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
	"github.com/team/moex-contract/internal/config"
	"github.com/team/moex-contract/internal/fields"
	"github.com/team/moex-contract/internal/session"
	"github.com/team/moex-contract/internal/validator"
)

type Pipeline struct {
	cfg   *config.Config
	store *session.Store
	ocr   *OCRClient
	pdf   *PDFProcessor
	llm   *LLMClient
}

func NewPipeline(cfg *config.Config, store *session.Store) *Pipeline {
	ocrClient := NewOCRClient(
		cfg.OCR.BaseURL,
		cfg.OCR.Timeout,
		cfg.OCR.TesseractLang,
	)
	pdfProcessor := NewPDFProcessor(ocrClient)
	llmClient := NewLLMClient(
		cfg.Ollama.BaseURL,
		cfg.Ollama.Model,
		cfg.Ollama.Timeout,
	)
	llmClient.SetMaxRetries(cfg.Ollama.MaxRetries)

	return &Pipeline{
		cfg:   cfg,
		store: store,
		ocr:   ocrClient,
		pdf:   pdfProcessor,
		llm:   llmClient,
	}
}

func (p *Pipeline) Process(_ context.Context, fileContent []byte, filename, contentType string) (string, error) {
	sessionID := uuid.New().String()

	p.store.Set(sessionID, &contractv1.ProcessResponse{
		SessionId: sessionID,
		Status:    contractv1.ProcessStatus_PROCESS_STATUS_PENDING,
	})

	slog.Info("pipeline: задача поставлена в очередь",
		"session_id", sessionID,
		"filename", filename,
		"content_type", contentType,
		"file_size", len(fileContent),
	)

	go p.runAsync(sessionID, fileContent, filename, contentType)

	return sessionID, nil
}

func (p *Pipeline) runAsync(sessionID string, fileContent []byte, filename, contentType string) {
	totalTimeout := p.cfg.OCR.Timeout + p.cfg.Ollama.Timeout + 30*time.Second
	ctx, cancel := context.WithTimeout(context.Background(), totalTimeout)
	defer cancel()

	slog.Info("pipeline: начало обработки", "session_id", sessionID)

	result, err := p.run(ctx, fileContent, filename, contentType)
	if err != nil {
		slog.Error("pipeline: обработка завершилась ошибкой",
			"session_id", sessionID,
			"err", err,
		)
		p.store.Set(sessionID, &contractv1.ProcessResponse{
			SessionId:    sessionID,
			Status:       contractv1.ProcessStatus_PROCESS_STATUS_ERROR,
			ErrorMessage: err.Error(),
		})
		return
	}

	result.SessionId = sessionID
	result.Status = contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS
	p.store.Set(sessionID, result)

	slog.Info("pipeline: обработка завершена успешно",
		"session_id", sessionID,
		"fields", len(result.Fields),
		"validation_errors", len(result.ValidationErrors),
	)
}

func (p *Pipeline) run(ctx context.Context, fileContent []byte, filename, contentType string) (*contractv1.ProcessResponse, error) {
	ocrText, err := p.extractText(ctx, fileContent, filename, contentType)
	if err != nil {
		return nil, fmt.Errorf("извлечение текста: %w", err)
	}

	slog.Info("pipeline: текст извлечён", "text_len", len(ocrText))

	llmCtx, llmCancel := context.WithTimeout(ctx, p.cfg.Ollama.Timeout)
	defer llmCancel()

	llmFields, err := p.llm.ExtractFields(llmCtx, ocrText)
	if err != nil {
		return nil, fmt.Errorf("LLM извлечение полей: %w", err)
	}

	slog.Info("pipeline: поля извлечены LLM", "fields_count", len(llmFields))

	enrichedFields := fields.Enrich(llmFields)

	validationErrs := validator.Validate(enrichedFields)

	slog.Info("pipeline: валидация выполнена", "errors_count", len(validationErrs))

	return &contractv1.ProcessResponse{
		Fields:           enrichedFields,
		ValidationErrors: validationErrs,
	}, nil
}

func (p *Pipeline) extractText(ctx context.Context, fileContent []byte, filename, contentType string) (string, error) {
	ocrCtx, ocrCancel := context.WithTimeout(ctx, p.cfg.OCR.Timeout)
	defer ocrCancel()

	switch {
	case contentType == "application/pdf":
		text, err := p.pdf.ExtractText(ocrCtx, fileContent)
		if err != nil {
			return "", fmt.Errorf("PDF обработка: %w", err)
		}
		return text, nil

	case strings.HasPrefix(contentType, "image/"):
		text, err := p.pdf.ExtractTextFromImage(ocrCtx, fileContent, filename)
		if err != nil {
			return "", fmt.Errorf("OCR изображения: %w", err)
		}
		return text, nil

	default:
		return "", fmt.Errorf("неподдерживаемый content_type: %s", contentType)
	}
}