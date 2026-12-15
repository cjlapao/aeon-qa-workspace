// Package notify tells customers what happened to their order.
package notify

import "fmt"

// Sender delivers a message. Tests use a fake.
type Sender interface {
	Send(to, subject, body string) error
}

// Notifier formats and sends order messages.
type Notifier struct{ s Sender }

// New wires a sender.
func New(s Sender) *Notifier { return &Notifier{s: s} }

// OrderConfirmed tells the customer the order went through.
func (n *Notifier) OrderConfirmed(to, orderID string) error {
	return n.s.Send(to, "Order "+orderID+" confirmed", fmt.Sprintf("Your order %s is confirmed.", orderID))
}

// OrderFailed tells the customer why the order did not go through.
func (n *Notifier) OrderFailed(to, orderID string, reason error) error {
	return n.s.Send(to, "Order "+orderID+" failed", fmt.Sprintf("Your order %s could not be completed: %v", orderID, reason))
}
