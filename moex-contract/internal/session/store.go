package session

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	contractv1 "github.com/team/moex-contract/gen/moex/contract/v1/contractv1"
)

type Entry struct {
	Response  *contractv1.ProcessResponse
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Store struct {
	data   sync.Map
	ttl    time.Duration
	stopCh chan struct{}
}

func NewStore(ttl, cleanupInterval time.Duration) *Store {
	s := &Store{
		ttl:    ttl,
		stopCh: make(chan struct{}),
	}
	go s.cleanupLoop(cleanupInterval)
	return s
}

func (s *Store) Set(sessionID string, resp *contractv1.ProcessResponse) {
	now := time.Now()
	s.data.Store(sessionID, &Entry{
		Response:  resp,
		CreatedAt: now,
		UpdatedAt: now,
	})
	slog.Debug("сессия создана", "session_id", sessionID)
}

func (s *Store) Update(sessionID string, resp *contractv1.ProcessResponse) error {
	val, ok := s.data.Load(sessionID)
	if !ok {
		return fmt.Errorf("сессия не найдена: %s", sessionID)
	}
	entry := val.(*Entry)
	if s.isExpired(entry) {
		s.data.Delete(sessionID)
		return fmt.Errorf("сессия истекла: %s", sessionID)
	}
	s.data.Store(sessionID, &Entry{
		Response:  resp,
		CreatedAt: entry.CreatedAt,
		UpdatedAt: time.Now(),
	})
	slog.Debug("сессия обновлена", "session_id", sessionID, "status", resp.Status)
	return nil
}

func (s *Store) Get(sessionID string) (*contractv1.ProcessResponse, bool) {
	val, ok := s.data.Load(sessionID)
	if !ok {
		return nil, false
	}
	entry := val.(*Entry)
	if s.isExpired(entry) {
		s.data.Delete(sessionID)
		return nil, false
	}
	return entry.Response, true
}

func (s *Store) Delete(sessionID string) {
	s.data.Delete(sessionID)
}

func (s *Store) Len() int {
	count := 0
	s.data.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

func (s *Store) Close() {
	close(s.stopCh)
}

func (s *Store) isExpired(entry *Entry) bool {
	return time.Since(entry.CreatedAt) > s.ttl
}

func (s *Store) cleanupLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.cleanup()
		case <-s.stopCh:
			return
		}
	}
}

func (s *Store) cleanup() {
	deleted := 0
	s.data.Range(func(key, val any) bool {
		if s.isExpired(val.(*Entry)) {
			s.data.Delete(key)
			deleted++
		}
		return true
	})
	if deleted > 0 {
		slog.Info("очистка сессий выполнена", "удалено", deleted)
	}
}