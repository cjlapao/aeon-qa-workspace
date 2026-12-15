package ledger

import "testing"

func TestRecordRefusesADuplicateKey(t *testing.T) {
	l := New()
	if err := l.Record(Entry{Key: "k1", Order: "o1", Amount: 500}); err != nil {
		t.Fatal(err)
	}
	if err := l.Record(Entry{Key: "k1", Order: "o1", Amount: 500}); err != ErrDuplicate {
		t.Fatalf("got %v", err)
	}
	if got := l.Total("o1"); got != 500 {
		t.Fatalf("total %d", got)
	}
}
