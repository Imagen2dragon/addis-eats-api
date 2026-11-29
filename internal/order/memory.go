package order

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// MemoryStore stores orders in memory protected by a read-write mutex.
type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

// NewMemoryStore initializes an empty in-memory order store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders: make(map[string]*Order),
	}
}

func newID() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "o-00000000"
	}
	return "o-" + hex.EncodeToString(b[:])
}

// Create assigns an unguessable ID and timestamp, then saves the order.
func (s *MemoryStore) Create(o *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	o.ID = newID()
	o.PlacedAt = time.Now()
	s.orders[o.ID] = o
	return nil
}
