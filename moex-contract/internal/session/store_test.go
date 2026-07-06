package session

import (
	"fmt"
	"testing"
	"time"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)

func newTestResponse(sessionID string, status contractv1.ProcessStatus) *contractv1.ProcessResponse {
	return &contractv1.ProcessResponse{SessionId: sessionID, Status: status}
}

func TestStore_SetAndGet(t *testing.T) {
	store := NewStore(5*time.Minute, 10*time.Minute)
	defer store.Close()
	store.Set("s1", newTestResponse("s1", contractv1.ProcessStatus_PROCESS_STATUS_PENDING))
	got, ok := store.Get("s1")
	if !ok {
		t.Fatal("Get() вернул false для существующей сессии")
	}
	if got.Status != contractv1.ProcessStatus_PROCESS_STATUS_PENDING {
		t.Errorf("неверный статус: %v", got.Status)
	}
}

func TestStore_GetNotFound(t *testing.T) {
	store := NewStore(5*time.Minute, 10*time.Minute)
	defer store.Close()
	_, ok := store.Get("nonexistent")
	if ok {
		t.Error("Get() должен вернуть false для несуществующей сессии")
	}
}

func TestStore_Update(t *testing.T) {
	store := NewStore(5*time.Minute, 10*time.Minute)
	defer store.Close()
	store.Set("s2", newTestResponse("s2", contractv1.ProcessStatus_PROCESS_STATUS_PENDING))
	if err := store.Update("s2", newTestResponse("s2", contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS)); err != nil {
		t.Fatalf("Update() ошибка: %v", err)
	}
	got, _ := store.Get("s2")
	if got.Status != contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS {
		t.Errorf("статус после Update: ожидалось SUCCESS, получено %v", got.Status)
	}
}

func TestStore_TTLExpiry(t *testing.T) {
	store := NewStore(50*time.Millisecond, 1*time.Second)
	defer store.Close()
	store.Set("exp", newTestResponse("exp", contractv1.ProcessStatus_PROCESS_STATUS_PENDING))
	time.Sleep(100 * time.Millisecond)
	_, ok := store.Get("exp")
	if ok {
		t.Error("сессия должна быть удалена после истечения TTL")
	}
}

func TestStore_Concurrency(t *testing.T) {
	store := NewStore(5*time.Minute, 10*time.Minute)
	defer store.Close()
	done := make(chan struct{}, 100)
	for i := 0; i < 100; i++ {
		go func(n int) {
			id := fmt.Sprintf("session-%d", n)
			store.Set(id, newTestResponse(id, contractv1.ProcessStatus_PROCESS_STATUS_PENDING))
			store.Get(id)
			store.Update(id, newTestResponse(id, contractv1.ProcessStatus_PROCESS_STATUS_SUCCESS))
			done <- struct{}{}
		}(i)
	}
	for i := 0; i < 100; i++ {
		<-done
	}
}