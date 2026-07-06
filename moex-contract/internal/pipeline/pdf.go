package pipeline

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"
)

type PDFProcessor struct {
	ocrClient *OCRClient
}

func NewPDFProcessor(ocrClient *OCRClient) *PDFProcessor {
	return &PDFProcessor{ocrClient: ocrClient}
}

func (p *PDFProcessor) ExtractText(ctx context.Context, pdfData []byte) (string, error) {
	slog.Info("обработка PDF", "size_bytes", len(pdfData))

	text, err := extractDigitalText(pdfData)
	if err != nil {
		slog.Warn("не удалось извлечь цифровой текст, переключаемся на OCR", "error", err)
	}

	if isTextMeaningful(text) {
		slog.Info("цифровой текст извлечён из PDF", "text_len", len(text))
		return text, nil
	}

	slog.Info("PDF является сканом или текст не читается, запускаем OCR")
	return p.extractTextViaOCR(ctx, pdfData)
}
func extractDigitalText(pdfData []byte) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			text = ""
			err = fmt.Errorf("паника при извлечении текста PDF: %v", r)
		}
	}()

	reader, err := pdf.NewReader(bytes.NewReader(pdfData), int64(len(pdfData)))
	if err != nil {
		return "", fmt.Errorf("pdf NewReader: %w", err)
	}

	plain, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("pdf GetPlainText: %w", err)
	}

	var sb strings.Builder
	if _, err := io.Copy(&sb, plain); err != nil {
		return "", fmt.Errorf("чтение текста PDF: %w", err)
	}

	return strings.TrimSpace(sb.String()), nil
}

func isTextMeaningful(text string) bool {
	meaningfulCount := 0
	for _, r := range strings.TrimSpace(text) {
		if (r >= 'а' && r <= 'я') || (r >= 'А' && r <= 'Я') ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') {
			meaningfulCount++
		}
	}
	return meaningfulCount >= 50
}

func (p *PDFProcessor) extractTextViaOCR(ctx context.Context, pdfData []byte) (string, error) {
	tmpDir, err := os.MkdirTemp("", "moex-pdf-*")
	if err != nil {
		return "", fmt.Errorf("pdf: не удалось создать временную директорию: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(tmpDir); removeErr != nil {
			slog.Warn("не удалось удалить tmpDir", "dir", tmpDir, "error", removeErr)
		}
	}()

	pdfPath := filepath.Join(tmpDir, "input.pdf")
	if err := os.WriteFile(pdfPath, pdfData, 0600); err != nil {
		return "", fmt.Errorf("pdf: не удалось записать временный PDF: %w", err)
	}

	outputPrefix := filepath.Join(tmpDir, "page")
	pages, err := renderPDFPages(ctx, pdfPath, outputPrefix)
	if err != nil {
		return "", fmt.Errorf("pdf: ошибка рендера страниц: %w", err)
	}

	if len(pages) == 0 {
		return "", fmt.Errorf("pdf: не удалось извлечь ни одной страницы")
	}

	slog.Info("страницы PDF отрендерены", "count", len(pages))

	var allText strings.Builder
	for i, pagePath := range pages {
		pageData, err := os.ReadFile(pagePath)
		if err != nil {
			slog.Warn("не удалось прочитать страницу", "path", pagePath, "error", err)
			continue
		}
		result, ocrErr := p.ocrClient.RecognizeImage(ctx, pageData, fmt.Sprintf("page%d.png", i+1))

		if ocrErr != nil {
			slog.Warn("OCR страницы не удался", "page", i+1, "error", ocrErr)
			continue
		}

		if result.Text != "" {
			allText.WriteString(result.Text)
			allText.WriteString("\n\n")
		}

		slog.Info("страница обработана",
			"page", i+1,
			"text_len", len(result.Text),
			"confidence", result.Confidence,
		)
	}

	finalText := strings.TrimSpace(allText.String())
	if finalText == "" {
		return "", fmt.Errorf("pdf: OCR не смог извлечь текст ни с одной страницы")
	}

	return finalText, nil
}

func renderPDFPages(ctx context.Context, pdfPath, outputPrefix string) ([]string, error) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return nil, fmt.Errorf("pdftoppm не найден, установите: apt install poppler-utils")
	}

	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "pdftoppm",
		"-r", "300",
		"-png",
		pdfPath,
		outputPrefix,
	)
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftoppm ошибка: %w, stderr: %s", err, stderr.String())
	}

	matches, err := filepath.Glob(outputPrefix + "*.png")
	if err != nil {
		return nil, fmt.Errorf("ошибка поиска PNG файлов: %w", err)
	}

	return matches, nil
}

func (p *PDFProcessor) ExtractTextFromImage(ctx context.Context, imageData []byte, filename string) (string, error) {
	slog.Info("OCR изображения", "filename", filename, "size_bytes", len(imageData))

	if err := validateImageData(imageData); err != nil {
		return "", fmt.Errorf("pdf: невалидное изображение %s: %w", filename, err)
	}

	result, err := p.ocrClient.RecognizeImage(ctx, imageData, filename)
	if err != nil {
		return "", fmt.Errorf("pdf: OCR изображения не удался: %w", err)
	}

	slog.Info("OCR изображения выполнен",
		"filename", filename,
		"text_len", len(result.Text),
		"confidence", result.Confidence,
	)

	return result.Text, nil
}

func validateImageData(data []byte) error {
	if len(data) < 8 {
		return fmt.Errorf("файл слишком маленький")
	}
	if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return nil
	}
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return nil
	}
	if data[0] == 0x42 && data[1] == 0x4D {
		return nil
	}
	if (data[0] == 0x49 && data[1] == 0x49) || (data[0] == 0x4D && data[1] == 0x4D) {
		return nil
	}
	return fmt.Errorf("неподдерживаемый формат (ожидается PNG, JPEG, BMP или TIFF)")
}

func CreateMinimalPNG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.White)
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}