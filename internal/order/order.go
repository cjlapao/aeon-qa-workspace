// Package order places orders: it validates, reserves stock, charges and tells the customer.
package order

import (
	"errors"
	"fmt"

	"example.com/aeon-qa/internal/billing"
	"example.com/aeon-qa/internal/inventory"
	"example.com/aeon-qa/internal/notify"
)

// Line is one SKU and quantity at a unit price in cents.
type Line struct {
	SKU       string
	Qty       int
	UnitCents int64
}

// Order is what a customer asks for.
type Order struct {
	ID       string
	Customer string
	Lines    []Line
}

// ErrEmpty is returned for an order with no lines.
var ErrEmpty = errors.New("order: no lines")

// Total is the order's price in cents.
func (o Order) Total() int64 {
	var t int64
	for _, l := range o.Lines {
		t += int64(l.Qty) * l.UnitCents
	}
	return t
}

// Service ties the pieces together.
type Service struct {
	stock *inventory.Stock
	bill  *billing.Biller
	note  *notify.Notifier
}

// NewService wires the dependencies.
func NewService(s *inventory.Stock, b *billing.Biller, n *notify.Notifier) *Service {
	return &Service{stock: s, bill: b, note: n}
}

// Place runs the whole flow. A failure after the stock was reserved gives the stock back.
func (s *Service) Place(o Order, attempt int) error {
	if err := validateOrder(o); err != nil {
		_ = s.note.OrderFailed(o.Customer, o.ID, err)
		return err
	}
	reserved, err := s.reserveAll(o)
	if err != nil {
		s.releaseAll(reserved)
		_ = s.note.OrderFailed(o.Customer, o.ID, err)
		return err
	}
	if err := s.bill.ChargePayment(o.ID, o.Total(), attempt); err != nil {
		s.releaseAll(reserved)
		_ = s.note.OrderFailed(o.Customer, o.ID, err)
		return fmt.Errorf("order %s: %w", o.ID, err)
	}
	return s.note.OrderConfirmed(o.Customer, o.ID)
}

func (s *Service) reserveAll(o Order) ([]Line, error) {
	var done []Line
	for _, l := range o.Lines {
		if err := s.stock.Reserve(l.SKU, l.Qty); err != nil {
			return done, err
		}
		done = append(done, l)
	}
	return done, nil
}

func (s *Service) releaseAll(lines []Line) {
	for _, l := range lines {
		s.stock.Release(l.SKU, l.Qty)
	}
}
