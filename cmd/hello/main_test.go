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

func TestGreetNamed(t *testing.T) {
	if got := greet("Ada"); got != "hello Ada" {
		t.Errorf("greet(%q) = %q, want %q", "Ada", got, "hello Ada")
	}
}

func TestRunCLIParsesNameFlag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
		code int
	}{
		{"no flag", nil, "hello\n", 0},
		{"empty name", []string{`--name=`, ""}, "hello\n", 0},
		{"named", []string{"--name", "Ada"}, "hello Ada\n", 0},
		{"single dash form", []string{"-name", "Ada"}, "hello Ada\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			got := runCLI(tt.args, &out, func(int) {})
			if got != tt.code {
				t.Fatalf("exit code = %d, want %d", got, tt.code)
			}
			if out.String() != tt.want {
				t.Errorf("stdout = %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestRunCLIUnknownFlagExits2(t *testing.T) {
	var out bytes.Buffer
	got := runCLI([]string{"--bogus"}, &out, func(code int) {
		if code != 2 {
			t.Errorf("exit code = %d, want 2", code)
		}
	})
	if got != 2 {
		t.Fatalf("runCLI = %d, want 2", got)
	}
	if out.String() != "" {
		t.Errorf("stdout = %q, want empty", out.String())
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestRunFailsWhenTheWriteFails(t *testing.T) {
	if code := run(failWriter{}, ""); code != 1 {
		t.Fatalf("exit code = %d, want 1 when the greeting cannot be written", code)
	}
}
