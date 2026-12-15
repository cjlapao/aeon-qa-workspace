// Command orders places one demo order and prints the outcome.
package main

import (
	"fmt"
	"os"

	"example.com/aeon-qa/internal/billing"
	"example.com/aeon-qa/internal/inventory"
	"example.com/aeon-qa/internal/ledger"
	"example.com/aeon-qa/internal/notify"
	"example.com/aeon-qa/internal/order"
)

type printGateway struct{}

func (printGateway) Authorize(id string, cents int64) error { return nil }

type printSender struct{}

func (printSender) Send(to, subject, _ string) error {
	fmt.Printf("to %s: %s\n", to, subject)
	return nil
}

func main() {
	led := ledger.New()
	svc := order.NewService(inventory.NewStock(map[string]int{"widget": 10}), billing.NewBiller(printGateway{}, led), notify.New(printSender{}))
	o := order.Order{ID: "demo-1", Customer: "demo@example.com", Lines: []order.Line{{SKU: "widget", Qty: 2, UnitCents: 450}}}
	if err := svc.Place(o, 1); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("total recorded:", led.Total(o.ID))
}
