package billing

import (
	"errors"
	"testing"

	"example.com/aeon-qa/internal/ledger"
)

type fakeGateway struct{ err error }

func (f fakeGateway) Authorize(string, int64) error { return f.err }

func TestChargeIsIdempotentPerAttempt(t *testing.T) {
	led := ledger.New()
	b := NewBiller(fakeGateway{}, led)
	for i := 0; i < 2; i++ {
		if err := b.ChargePayment("o1", 700, 1); err != nil {
			t.Fatal(err)
		}
	}
	if got := led.Total("o1"); got != 700 {
		t.Fatalf("total %d, want 700", got)
	}
}

func TestChargeRefusesANonPositiveAmount(t *testing.T) {
	if err := NewBiller(fakeGateway{}, ledger.New()).ChargePayment("o1", 0, 1); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("got %v", err)
	}
}
