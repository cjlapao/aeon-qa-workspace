// Package ledger keeps the append-only record of money movements.
package ledger

import (
	"errors"
	"sync"
)

// Entry is one movement. Amounts are in cents; a refund is negative.
type Entry struct {
	Key    string // idempotency key: one entry per key, ever
	Order  string
	Amount int64
}

// ErrDuplicate means the key was already recorded.
var ErrDuplicate = errors.New("ledger: duplicate idempotency key")

// Ledger is safe for concurrent use.
type Ledger struct {
	mu      sync.Mutex
	entries []Entry
	keys    map[string]bool
}

// New returns an empty ledger.
func New() *Ledger { return &Ledger{keys: map[string]bool{}} }

// Record appends an entry, refusing a key it has seen.
func (l *Ledger) Record(e Entry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.keys[e.Key] {
		return ErrDuplicate
	}
	l.keys[e.Key] = true
	l.entries = append(l.entries, e)
	return nil
}

// Total is the sum of every entry recorded for the order.
func (l *Ledger) Total(order string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	var t int64
	for _, e := range l.entries {
		if e.Order == order {
			t += e.Amount
		}
	}
	return t
}
