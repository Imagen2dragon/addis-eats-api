package order

import (
	"errors"
	"testing"
)

func TestStaleStatusUpdate(t *testing.T) {
	store := NewMemoryStore()
	o := Order{Status: Placed}
	if err := store.Create(&o); err != nil {
		t.Fatal(err)
	}
	stale := o
	o.Status = Accepted
	if err := store.Update(&o, Placed); err != nil {
		t.Fatal(err)
	}
	stale.Status = Cancelled
	if err := store.Update(&stale, Placed); !errors.Is(err, ErrIllegalTransition) {
		t.Fatalf("stale update returned %v", err)
	}
	got, err := store.ByID(o.ID)
	if err != nil || got.Status != Accepted {
		t.Fatalf("status %v, err %v", got.Status, err)
	}
}
