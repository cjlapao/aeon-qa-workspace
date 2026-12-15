package order

import (
	"errors"
	"testing"

	"example.com/aeon-qa/internal/billing"
	"example.com/aeon-qa/internal/inventory"
	"example.com/aeon-qa/internal/ledger"
	"example.com/aeon-qa/internal/notify"
)

type okGateway struct{}

func (okGateway) Authorize(string, int64) error { return nil }

type failGateway struct{}

func (failGateway) Authorize(string, int64) error { return errors.New("declined") }

type sink struct{ n int }

func (s *sink) Send(_, _, _ string) error { s.n++; return nil }

func service(gw billing.Gateway, stock map[string]int) (*Service, *inventory.Stock, *ledger.Ledger, *sink) {
	st, led, sk := inventory.NewStock(stock), ledger.New(), &sink{}
	return NewService(st, billing.NewBiller(gw, led), notify.New(sk)), st, led, sk
}

func TestPlaceChargesAndConfirms(t *testing.T) {
	svc, st, led, sk := service(okGateway{}, map[string]int{"a": 5})
	o := Order{ID: "o1", Customer: "c@x.y", Lines: []Line{{SKU: "a", Qty: 2, UnitCents: 300}}}
	if err := svc.Place(o, 1); err != nil {
		t.Fatal(err)
	}
	if led.Total("o1") != 600 || st.Level("a") != 3 || sk.n != 1 {
		t.Fatalf("total %d level %d messages %d", led.Total("o1"), st.Level("a"), sk.n)
	}
}

func TestAFailedChargeGivesTheStockBack(t *testing.T) {
	svc, st, _, _ := service(failGateway{}, map[string]int{"a": 5})
	o := Order{ID: "o2", Customer: "c@x.y", Lines: []Line{{SKU: "a", Qty: 2, UnitCents: 300}}}
	if err := svc.Place(o, 1); err == nil {
		t.Fatal("a declined card must fail the order")
	}
	if st.Level("a") != 5 {
		t.Fatalf("stock must be released, level %d", st.Level("a"))
	}
}

func TestAnEmptyOrderIsRefusedBeforeAnythingHappens(t *testing.T) {
	svc, _, _, _ := service(okGateway{}, nil)
	if err := svc.Place(Order{ID: "o3"}, 1); !errors.Is(err, ErrEmpty) {
		t.Fatalf("got %v", err)
	}
}
