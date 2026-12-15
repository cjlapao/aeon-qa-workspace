// Package inventory tracks stock per SKU.
package inventory

import (
	"errors"
	"sync"
)

// ErrOutOfStock is returned when a reservation cannot be met.
var ErrOutOfStock = errors.New("inventory: out of stock")

// Stock is safe for concurrent use.
type Stock struct {
	mu    sync.Mutex
	units map[string]int
}

// NewStock seeds the stock levels.
func NewStock(levels map[string]int) *Stock {
	m := map[string]int{}
	for k, v := range levels {
		m[k] = v
	}
	return &Stock{units: m}
}

// Reserve takes qty units of sku, or none.
func (s *Stock) Reserve(sku string, qty int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.units[sku] < qty {
		return ErrOutOfStock
	}
	s.units[sku] -= qty
	return nil
}

// Release puts qty units back.
func (s *Stock) Release(sku string, qty int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.units[sku] += qty
}

// Level reports the units on hand.
func (s *Stock) Level(sku string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.units[sku]
}
