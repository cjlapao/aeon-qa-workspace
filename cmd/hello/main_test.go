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

func TestRunPrintsNamed(t *testing.T) {
	var out bytes.Buffer
	if code := run(&out, "Ada"); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello Ada\n" {
		t.Errorf("stdout = %q, want %q", got, "hello Ada\n")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestRunFailsWhenTheWriteFails(t *testing.T) {
	if code := run(failWriter{}, ""); code != 1 {
		t.Fatalf("exit code = %d, want 1 when the greeting cannot be written", code)
	}
}
