package menu

import (
	"cmp"
	"fmt"
	"slices"
	"sync"
)

// MemoryStore holds the in-memory Addis Eats menu.
type MemoryStore struct {
	mu     sync.RWMutex
	nextID int
	dishes []Dish
}

// NewMemoryStore initializes the store with eight seeded Ethiopian dishes.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID: 9,
		dishes: []Dish{
			{ID: "d1", RestaurantID: "u-rest1", Name: "Doro Wat", PriceSantim: 18500, IsFasting: false, Note: "Slow-simmered spicy chicken stew"},
			{ID: "d2", RestaurantID: "u-rest1", Name: "Shiro", PriceSantim: 12000, IsFasting: true, Note: "Classic roasted chickpea stew"},
			{ID: "d3", RestaurantID: "u-rest1", Name: "Tibs", PriceSantim: 24000, IsFasting: false, Note: "Sauteed beef with rosemary and peppers"},
			{ID: "d4", RestaurantID: "u-rest1", Name: "Injera basket", PriceSantim: 4500, IsFasting: true},
			{ID: "d5", RestaurantID: "u-rest1", Name: "Misir Wat", PriceSantim: 13500, IsFasting: true, Note: "Spiced red lentil stew"},
			{ID: "d6", RestaurantID: "u-rest1", Name: "Kitfo", PriceSantim: 28000, IsFasting: false},
			{ID: "d7", RestaurantID: "u-rest1", Name: "Beyaynetu", PriceSantim: 16000, IsFasting: true, Note: "Mixed vegetarian fasting platter"},
			{ID: "d8", RestaurantID: "u-rest1", Name: "Firfir", PriceSantim: 14000, IsFasting: false},
		},
	}
}

// All returns a copy of all dishes in the menu.
func (s *MemoryStore) All() ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Dish, 0, len(s.dishes))
	out = append(out, s.dishes...)
	return out, nil
}

func (s *MemoryStore) filteredSortedLocked(q Query) []Dish {
	out := make([]Dish, 0, len(s.dishes))
	for _, d := range s.dishes {
		if q.Fasting != nil && d.IsFasting != *q.Fasting {
			continue
		}
		out = append(out, d)
	}

	switch q.Sort {
	case "price":
		slices.SortFunc(out, func(a, b Dish) int {
			return cmp.Compare(a.PriceSantim, b.PriceSantim)
		})
	case "-price":
		slices.SortFunc(out, func(a, b Dish) int {
			return cmp.Compare(b.PriceSantim, a.PriceSantim)
		})
	default:
		slices.SortFunc(out, func(a, b Dish) int {
			return cmp.Compare(a.Name, b.Name)
		})
	}
	return out
}

// Filter returns all dishes matching q sorted by q.Sort.
func (s *MemoryStore) Filter(q Query) ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.filteredSortedLocked(q), nil
}

// Page returns a paginated slice of dishes matching q and the total match count.
func (s *MemoryStore) Page(q Query, page, limit int) ([]Dish, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	all := s.filteredSortedLocked(q)
	total := len(all)

	offset := (page - 1) * limit
	if offset >= total {
		return []Dish{}, total, nil
	}
	end := min(offset+limit, total)

	out := make([]Dish, end-offset)
	copy(out, all[offset:end])
	return out, total, nil
}

// ByID returns the dish matching id, or ErrNotFound.
func (s *MemoryStore) ByID(id string) (Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, d := range s.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return Dish{}, ErrNotFound
}

// Create assigns a dish ID and appends a copy of d to the store.
func (s *MemoryStore) Create(d *Dish) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	d.ID = fmt.Sprintf("d%d", s.nextID)
	s.nextID++
	s.dishes = append(s.dishes, *d)
	return nil
}

// Update replaces the stored dish matching d.ID, or returns ErrNotFound.
func (s *MemoryStore) Update(d *Dish) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.dishes {
		if s.dishes[i].ID == d.ID {
			s.dishes[i] = *d
			return nil
		}
	}
	return ErrNotFound
}

// SetImage atomically updates a dish's stored image metadata and returns any prior storage key.
func (s *MemoryStore) SetImage(id, key, contentType, url string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.dishes {
		if s.dishes[i].ID == id {
			prev := s.dishes[i].ImageKey
			s.dishes[i].ImageKey = key
			s.dishes[i].ImageType = contentType
			s.dishes[i].ImageURL = url
			return prev, nil
		}
	}
	return "", ErrNotFound
}
