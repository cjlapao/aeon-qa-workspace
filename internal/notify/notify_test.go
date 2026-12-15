package notify

import "testing"

type spy struct{ subjects []string }

func (s *spy) Send(_, subject, _ string) error { s.subjects = append(s.subjects, subject); return nil }

func TestOrderConfirmedSendsOneMessage(t *testing.T) {
	sp := &spy{}
	if err := New(sp).OrderConfirmed("a@b.c", "o1"); err != nil || len(sp.subjects) != 1 {
		t.Fatalf("subjects %v err %v", sp.subjects, err)
	}
}
