package handler

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
	"github.com/team/moex-contract/internal/pipeline"
	"github.com/team/moex-contract/internal/session"
)

var allowedContentTypes = map[string]struct{}{
	"application/pdf": {},
	"image/png":       {},
	"image/jpeg":      {},
	"image/jpg":       {},
}

type ContractHandler struct {
	processor pipeline.Processor
	store     *session.Store
}

func NewContractHandler(processor pipeline.Processor, store *session.Store) *ContractHandler {
	return &ContractHandler{
		processor: processor,
		store:     store,
	}
}

func (h *ContractHandler) Process(
	ctx context.Context,
	req *connect.Request[contractv1.ProcessRequest],
) (*connect.Response[contractv1.ProcessResponse], error) {
	slog.Info("Process: входящий запрос",
		"filename", req.Msg.Filename,
		"content_type", req.Msg.ContentType,
		"file_size", len(req.Msg.FileContent),
	)

	if len(req.Msg.FileContent) == 0 {
		slog.Warn("Process: пустой file_content")
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("file_content не может быть пустым"))
	}

	if req.Msg.Filename == "" {
		slog.Warn("Process: пустой filename")
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("filename не может быть пустым"))
	}

	if _, ok := allowedContentTypes[req.Msg.ContentType]; !ok {
		slog.Warn("Process: недопустимый content_type", "content_type", req.Msg.ContentType)
		return nil, connect.NewError(connect.CodeInvalidArgument,
			errors.New("content_type должен быть одним из: application/pdf, image/png, image/jpeg, image/jpg"),
		)
	}

	sessionID, err := h.processor.Process(ctx, req.Msg.FileContent, req.Msg.Filename, req.Msg.ContentType)
	if err != nil {
		slog.Error("Process: ошибка запуска пайплайна", "err", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	slog.Info("Process: пайплайн запущен", "session_id", sessionID)

	return connect.NewResponse(&contractv1.ProcessResponse{
		SessionId: sessionID,
		Status:    contractv1.ProcessStatus_PROCESS_STATUS_PENDING,
	}), nil
}

func (h *ContractHandler) GetSession(
	ctx context.Context,
	req *connect.Request[contractv1.GetSessionRequest],
) (*connect.Response[contractv1.ProcessResponse], error) {
	slog.Info("GetSession: входящий запрос", "session_id", req.Msg.SessionId)

	if req.Msg.SessionId == "" {
		slog.Warn("GetSession: пустой session_id")
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("session_id не может быть пустым"))
	}

	stored, ok := h.store.Get(req.Msg.SessionId)
	if !ok {
		slog.Warn("GetSession: сессия не найдена", "session_id", req.Msg.SessionId)
		return nil, connect.NewError(connect.CodeNotFound,
			errors.New("сессия не найдена: "+req.Msg.SessionId),
		)
	}

	slog.Info("GetSession: сессия найдена", "session_id", req.Msg.SessionId, "status", stored.Status)
	return connect.NewResponse(stored), nil
}