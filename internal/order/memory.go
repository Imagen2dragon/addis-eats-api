package order

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strings"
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

func cloneOrder(o *Order) Order {
	cp := *o
	cp.Items = slices.Clone(o.Items)
	return cp
}

// Create assigns an unguessable ID and timestamp, then saves the order.
func (s *MemoryStore) Create(o *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	o.ID = newID()
	o.PlacedAt = time.Now()

	stored := cloneOrder(o)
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
	return cloneOrder(o), nil
}

// Page returns a scoped and paginated slice of orders matching f, newest first.
func (s *MemoryStore) Page(f Filter, page, limit int) ([]Order, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	matches := make([]Order, 0, len(s.orders))
	for _, o := range s.orders {
		if f.UserID != "" && o.UserID != f.UserID {
			continue
		}
		if f.CourierID != "" && o.CourierID != f.CourierID {
			continue
		}
		if f.RestaurantID != "" && !o.HasRestaurant(f.RestaurantID) {
			continue
		}
		if f.Status != nil && o.Status != *f.Status {
			continue
		}
		if f.Area != "" && !strings.EqualFold(o.Area, f.Area) {
			continue
		}
		matches = append(matches, cloneOrder(o))
	}

	slices.SortFunc(matches, func(a, b Order) int {
		if c := b.PlacedAt.Compare(a.PlacedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})

	total := len(matches)
	offset := (page - 1) * limit
	if offset >= total {
		return []Order{}, total, nil
	}
	end := min(offset+limit, total)

	out := make([]Order, end-offset)
	copy(out, matches[offset:end])
	return out, total, nil
}

// Update persists changes to an existing order, or returns ErrNotFound.
func (s *MemoryStore) Update(o *Order, previous Status) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.orders[o.ID]
	if !ok {
		return ErrNotFound
	}
	if current.Status != previous {
		return ErrIllegalTransition
	}
	stored := cloneOrder(o)
	s.orders[o.ID] = &stored
	return nil
}
