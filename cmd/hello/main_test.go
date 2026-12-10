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
		name string // case label
		arg  string // value passed to greet ("" models no-flag and --name "")
		want string
	}{
		{"empty name", "", "hello"},
		{"named", "Ada", "hello Ada"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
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

func TestRunCLIParsesNameFlag(t *testing.T) {
	cases := []struct {
		label    string
		args     []string
		wantOut  string
		wantCode int
	}{
		{"no flag", []string{"hello"}, "hello\n", 0},
		{"empty name", []string{"hello", "--name", ""}, "hello\n", 0},
		{"named", []string{"hello", "--name", "Ada"}, "hello Ada\n", 0},
		{"unknown flag", []string{"hello", "-bogus"}, "", 2},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			var out bytes.Buffer
			var gotCode = -1
			runCLI(c.args, &out, func(code int) { gotCode = code })
			if gotCode != c.wantCode {
				t.Errorf("exit code = %d, want %d", gotCode, c.wantCode)
			}
			if out.String() != c.wantOut {
				t.Errorf("stdout = %q, want %q", out.String(), c.wantOut)
			}
		})
	}
}
