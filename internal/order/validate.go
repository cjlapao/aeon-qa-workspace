package order

import "fmt"

// validateOrder checks the order is placeable before anything is reserved or charged.
func validateOrder(o Order) error {
	if len(o.Lines) == 0 {
		return ErrEmpty
	}
	for _, l := range o.Lines {
		if l.Qty <= 0 {
			return fmt.Errorf("order %s: line %s has quantity %d", o.ID, l.SKU, l.Qty)
		}
		if l.UnitCents < 0 {
			return fmt.Errorf("order %s: line %s has a negative price", o.ID, l.SKU)
		}
	}
	return nil
}
