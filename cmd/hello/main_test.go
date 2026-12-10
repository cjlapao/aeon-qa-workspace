package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestRunPrintsHello(t *testing.T) {
	var out bytes.Buffer
	if code := run(&out, ""); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello\n" {
		t.Errorf("stdout = %q, want %q", got, "hello\n")
	}
}

func TestGreet(t *testing.T) {
	cases := []struct {
		label string // case label
		arg   string // value passed to greet ("" models no-flag and --name "")
		want  string
	}{
		{"no flag / empty name", "", "hello"},
		{"named", "Ada", "hello Ada"},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			if got := greet(c.arg); got != c.want {
				t.Errorf("greet(%q) = %q, want %q", c.arg, got, c.want)
			}
		})
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestRunFailsWhenTheWriteFails(t *testing.T) {
	if code := run(failWriter{}, ""); code != 1 {
		t.Fatalf("exit code = %d, want 1 when the greeting cannot be written", code)
	}
}
