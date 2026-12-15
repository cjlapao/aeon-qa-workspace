package inventory

import "testing"

func TestReserveTakesAllOrNothing(t *testing.T) {
	s := NewStock(map[string]int{"a": 2})
	if err := s.Reserve("a", 3); err != ErrOutOfStock {
		t.Fatalf("got %v", err)
	}
	if s.Level("a") != 2 {
		t.Fatalf("a failed reservation must leave the level alone, got %d", s.Level("a"))
	}
}
