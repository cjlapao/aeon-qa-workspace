package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestGreet(t *testing.T) {
	tests := []struct {
		name string
		arg  string
		want string
	}{
		{name: "empty", arg: "", want: "hello\n"},
		{name: "named", arg: "Ada", want: "hello Ada\n"},
		{name: "untrimmed", arg: " Ada ", want: "hello  Ada \n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := greet(&out, tt.arg); err != nil {
				t.Fatalf("greet() error = %v, want nil", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("greet(%q) = %q, want %q", tt.arg, got, tt.want)
			}
		})
	}
}

func TestRunPrintsHello(t *testing.T) {
	var out, usage bytes.Buffer
	if code := run(&out, &usage, nil); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello\n" {
		t.Errorf("stdout = %q, want %q", got, "hello\n")
	}
}

func TestRunPrintsNamed(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "long flag with value", args: []string{"--name", "Ada"}},
		{name: "short flag with value", args: []string{"-name", "Ada"}},
		{name: "long flag with equals", args: []string{"--name=Ada"}},
		{name: "short flag with equals", args: []string{"-name=Ada"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, usage bytes.Buffer
			if code := run(&out, &usage, tt.args); code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			if got := out.String(); got != "hello Ada\n" {
				t.Errorf("stdout = %q, want %q", got, "hello Ada\n")
			}
		})
	}
}

func TestRunPrintsHelloWithEmptyName(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "flag present with equals", args: []string{"--name="}},
		{name: "flag present with empty value", args: []string{"--name", ""}},
		{name: "short flag with equals", args: []string{"-name="}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, usage bytes.Buffer
			if code := run(&out, &usage, tt.args); code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			// The quiet failure: "hello "+name would print "hello \n" here.
			if got := out.String(); got != "hello\n" {
				t.Errorf("stdout = %q, want %q", got, "hello\n")
			}
		})
	}
}

func TestRunPrintsNameVerbatim(t *testing.T) {
	var out, usage bytes.Buffer
	args := []string{"--name", " Ada "}
	if code := run(&out, &usage, args); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "hello  Ada \n" {
		t.Errorf("stdout = %q, want the value untrimmed as %q", got, "hello  Ada \n")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestRunFailsWhenTheWriteFails(t *testing.T) {
	var usage bytes.Buffer
	if code := run(failWriter{}, &usage, nil); code != 1 {
		t.Fatalf("exit code = %d, want 1 when the greeting cannot be written", code)
	}
}

func TestRunRejectsUnknownFlag(t *testing.T) {
	var out, usage bytes.Buffer
	if code := run(&out, &usage, []string{"--nope"}); code != 2 {
		t.Fatalf("exit code = %d, want 2 on a malformed flag", code)
	}
	if usage.Len() == 0 {
		t.Error("usage writer received nothing, want the flag package's message and usage line")
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing written on a parse failure", out.String())
	}
}

func TestRunHelpExitsZero(t *testing.T) {
	for _, flagName := range []string{"-h", "-help"} {
		t.Run(flagName, func(t *testing.T) {
			var out, usage bytes.Buffer
			if code := run(&out, &usage, []string{flagName}); code != 0 {
				t.Fatalf("exit code = %d, want 0 for %s", code, flagName)
			}
			if usage.Len() == 0 {
				t.Errorf("usage writer received nothing, want usage on the %s path", flagName)
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want nothing written on the %s path", out.String(), flagName)
			}
		})
	}
}
