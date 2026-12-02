package session

import (
	"context"
	"sync"
	"time"

	"github.com/alexedwards/scs/v2/memstore"
)

// memoryStore keeps the sessions in process memory and tracks their expiry for ClearExpired.
type memoryStore struct {
	*memstore.MemStore

	mu       sync.Mutex
	expiries map[string]time.Time
}

// newMemoryStore creates a memoryStore.
func newMemoryStore() *memoryStore {
	return &memoryStore{
		// The cleanup goroutine of memstore cannot be stopped safely, since it creates its stop channel on that goroutine,
		// so the store tracks the expiry of every session and leaves the cleanup to ClearExpired.
		MemStore: memstore.NewWithCleanupInterval(0),
		expiries: make(map[string]time.Time),
	}
}

// Delete implements scs.Store. It also forgets the expiry of the session.
func (m *memoryStore) Delete(token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.expiries, token)
	return m.MemStore.Delete(token)
}

// Commit implements scs.Store. It also remembers the expiry of the session.
func (m *memoryStore) Commit(token string, b []byte, expiry time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.MemStore.Commit(token, b, expiry); err != nil {
		return err
	}
	m.expiries[token] = expiry
	return nil
}

// ClearExpired implements Prunable.
func (m *memoryStore) ClearExpired(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for token, expiry := range m.expiries {
		if expiry.Before(now) {
			_ = m.MemStore.Delete(token)
			delete(m.expiries, token)
		}
	}
	return nil
}
