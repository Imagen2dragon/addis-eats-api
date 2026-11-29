package order

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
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
	stored := *o
	stored.Items = append([]menu.Dish(nil), o.Items...)
	s.orders[o.ID] = &stored
	return nil
}

// ByID returns the order matching id, or ErrNotFound.
func (s *MemoryStore) ByID(id string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	cp := *o
	cp.Items = append([]menu.Dish(nil), o.Items...)
	return cp, nil
}

// Update persists changes to an existing order, or returns ErrNotFound.
func (s *MemoryStore) Update(o *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[o.ID]; !ok {
		return ErrNotFound
	}
	stored := *o
	stored.Items = append([]menu.Dish(nil), o.Items...)
	s.orders[o.ID] = &stored
	return nil
}
