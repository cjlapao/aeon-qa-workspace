// Package billing charges and refunds orders against the ledger.
package billing

import (
	"errors"
	"fmt"

	"example.com/aeon-qa/internal/ledger"
)

// ErrInvalidAmount is returned for a zero or negative charge.
var ErrInvalidAmount = errors.New("billing: amount must be positive")

// Gateway is the payment provider. The real one is out of scope; tests use a fake.
type Gateway interface {
	Authorize(orderID string, cents int64) error
}

// Biller charges through a gateway and records every movement.
type Biller struct {
	gw  Gateway
	led *ledger.Ledger
}

// NewBiller wires a gateway and a ledger.
func NewBiller(gw Gateway, led *ledger.Ledger) *Biller { return &Biller{gw: gw, led: led} }

// idempotencyKey is derived from the order and the attempt so a retried charge never double-records.
func idempotencyKey(orderID string, attempt int) string {
	return fmt.Sprintf("charge:%s:%d", orderID, attempt)
}

// ChargePayment authorizes cents for the order and records it. A retry of the same attempt is a no-op.
func (b *Biller) ChargePayment(orderID string, cents int64, attempt int) error {
	if cents <= 0 {
		return ErrInvalidAmount
	}
	if err := b.gw.Authorize(orderID, cents); err != nil {
		return fmt.Errorf("billing: authorize %s: %w", orderID, err)
	}
	if err := b.led.Record(ledger.Entry{Key: idempotencyKey(orderID, attempt), Order: orderID, Amount: cents}); err != nil && err != ledger.ErrDuplicate {
		return err
	}
	return nil
}

// RefundPayment records a negative entry for the order.
func (b *Biller) RefundPayment(orderID string, cents int64) error {
	if cents <= 0 {
		return ErrInvalidAmount
	}
	return b.led.Record(ledger.Entry{Key: "refund:" + orderID, Order: orderID, Amount: -cents})
}
