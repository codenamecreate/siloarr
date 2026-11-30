package cache

import (
	"encoding/json"
	"sync"
	"time"
)

// Entry holds cached JSON bytes with expiry.
type Entry struct {
	Data      []byte
	ExpiresAt time.Time
}

// Store is an in-memory TTL cache.
type Store struct {
	mu    sync.RWMutex
	ttl   time.Duration
	items map[string]Entry
}

// NewStore creates a cache with default TTL.
func NewStore(ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	return &Store{ttl: ttl, items: map[string]Entry{}}
}

// SetTTL updates default TTL for subsequent writes.
func (s *Store) SetTTL(ttl time.Duration) {
	s.mu.Lock()
	s.ttl = ttl
	s.mu.Unlock()
}

// Get returns cached bytes if still valid.
func (s *Store) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.items[key]
	if !ok || time.Now().After(e.ExpiresAt) {
		return nil, false
	}
	return e.Data, true
}

// Put stores bytes until TTL elapses.
func (s *Store) Put(key string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = Entry{Data: data, ExpiresAt: time.Now().Add(s.ttl)}
}

// PutJSON marshals v and stores it.
func (s *Store) PutJSON(key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.Put(key, data)
	return nil
}

// Invalidate removes one key.
func (s *Store) Invalidate(key string) {
	s.mu.Lock()
	delete(s.items, key)
	s.mu.Unlock()
}

// InvalidatePrefix removes all keys with prefix.
func (s *Store) InvalidatePrefix(prefix string) {
	s.mu.Lock()
	for k := range s.items {
		if len(prefix) == 0 || (len(k) >= len(prefix) && k[:len(prefix)] == prefix) {
			delete(s.items, k)
		}
	}
	s.mu.Unlock()
}

// Flush clears the cache.
func (s *Store) Flush() {
	s.mu.Lock()
	s.items = map[string]Entry{}
	s.mu.Unlock()
}