package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestRunPrintsHello(t *testing.T) {
	var out bytes.Buffer
	if code := run(&out, nil); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello\n" {
		t.Errorf("stdout = %q, want %q", got, "hello\n")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestRunFailsWhenTheWriteFails(t *testing.T) {
	if code := run(failWriter{}, nil); code != 1 {
		t.Fatalf("exit code = %d, want 1 when the greeting cannot be written", code)
	}
}

func TestGreet(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "no flag", in: "", want: "hello\n"},
		{name: "named", in: "Ada", want: "hello Ada\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := greet(&out, tt.in); code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("greet(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRunPrintsNamed(t *testing.T) {
	var out bytes.Buffer
	if code := run(&out, []string{"--name", "Ada"}); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello Ada\n" {
		t.Errorf("stdout = %q, want %q", got, "hello Ada\n")
	}
}

func TestRunPrintsHelloWithEmptyName(t *testing.T) {
	var out bytes.Buffer
	if code := run(&out, []string{"--name", ""}); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello\n" {
		t.Errorf("stdout = %q, want %q", got, "hello\n")
	}
}
