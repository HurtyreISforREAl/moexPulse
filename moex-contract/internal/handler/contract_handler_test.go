package handler_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
	"github.com/team/moex-contract/internal/handler"
	"github.com/team/moex-contract/internal/session"
)

type mockProcessor struct {
	store *session.Store
}

func (m *mockProcessor) Process(_ context.Context, _ []byte, _, _ string) (string, error) {
	id := uuid.New().String()
	m.store.Set(id, &contractv1.ProcessResponse{
		SessionId: id,
		Status:    contractv1.ProcessStatus_PROCESS_STATUS_PENDING,
	})
	return id, nil
}

func newTestHandler() (*handler.ContractHandler, *session.Store) {
	store := session.NewStore(10*time.Minute, 1*time.Minute)
	proc := &mockProcessor{store: store}
	return handler.NewContractHandler(proc, store), store
}

func TestProcess_InvalidArgument_EmptyFile(t *testing.T) {
	h, _ := newTestHandler()

	req := connect.NewRequest(&contractv1.ProcessRequest{
		FileContent: []byte{},
		Filename:    "договор.pdf",
		ContentType: "application/pdf",
	})

	_, err := h.Process(context.Background(), req)
	if err == nil {
		t.Fatal("ожидалась ошибка, но получен nil")
	}
	if !isConnectCode(err, connect.CodeInvalidArgument) {
		t.Fatalf("ожидался CodeInvalidArgument, получен: %v", err)
	}
}

func TestProcess_InvalidArgument_BadContentType(t *testing.T) {
	h, _ := newTestHandler()

	req := connect.NewRequest(&contractv1.ProcessRequest{
		FileContent: []byte("data"),
		Filename:    "договор.html",
		ContentType: "text/html",
	})

	_, err := h.Process(context.Background(), req)
	if err == nil {
		t.Fatal("ожидалась ошибка, но получен nil")
	}
	if !isConnectCode(err, connect.CodeInvalidArgument) {
		t.Fatalf("ожидался CodeInvalidArgument, получен: %v", err)
	}
}

func TestProcess_Success_ReturnsPending(t *testing.T) {
	h, _ := newTestHandler()

	req := connect.NewRequest(&contractv1.ProcessRequest{
		FileContent: []byte("pdf content"),
		Filename:    "договор.pdf",
		ContentType: "application/pdf",
	})

	resp, err := h.Process(context.Background(), req)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.Msg.SessionId == "" {
		t.Fatal("session_id не должен быть пустым")
	}
	if resp.Msg.Status != contractv1.ProcessStatus_PROCESS_STATUS_PENDING {
		t.Fatalf("ожидался PENDING, получен: %v", resp.Msg.Status)
	}
}

func TestGetSession_NotFound(t *testing.T) {
	h, _ := newTestHandler()

	req := connect.NewRequest(&contractv1.GetSessionRequest{
		SessionId: "несуществующий-id",
	})

	_, err := h.GetSession(context.Background(), req)
	if err == nil {
		t.Fatal("ожидалась ошибка, но получен nil")
	}
	if !isConnectCode(err, connect.CodeNotFound) {
		t.Fatalf("ожидался CodeNotFound, получен: %v", err)
	}
}

func TestGetSession_Found(t *testing.T) {
	h, store := newTestHandler()

	expectedID := uuid.New().String()
	store.Set(expectedID, &contractv1.ProcessResponse{
		SessionId: expectedID,
		Status:    contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS,
	})

	req := connect.NewRequest(&contractv1.GetSessionRequest{
		SessionId: expectedID,
	})

	resp, err := h.GetSession(context.Background(), req)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.Msg.SessionId != expectedID {
		t.Fatalf("ожидался session_id=%s, получен=%s", expectedID, resp.Msg.SessionId)
	}
	if resp.Msg.Status != contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS {
		t.Fatalf("ожидался SUCCESS, получен: %v", resp.Msg.Status)
	}
}

func isConnectCode(err error, code connect.Code) bool {
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return connectErr.Code() == code
	}
	return false
}