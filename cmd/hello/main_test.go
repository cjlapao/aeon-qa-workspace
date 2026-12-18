package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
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

// refusal is the whole of what a refused invocation may write to the error
// stream: the fixed 13-byte line, with no argument echo and no flag package
// usage block. Asserting it byte-for-byte keeps the contract independent of
// which Go version runs the test.
const refusal = "usage: hello\n"

// TestRunRefusesLeftoverArguments guards the item-52 contract: any positional
// argument left after flag parsing is refused with exit 2, exactly the fixed
// usage line on the error stream and zero bytes on the greeting stream. The
// terminator "--" gets no special case, so "-- foo" is refused like any other
// leftover, while a bare terminator with nothing left over still greets.
func TestRunRefusesLeftoverArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "one leftover", args: []string{"foo"}},
		{name: "two leftovers", args: []string{"foo", "bar"}},
		{name: "leftover after a known flag", args: []string{"--name", "Ada", "foo"}},
		{name: "leftover after the terminator", args: []string{"--", "foo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, usage bytes.Buffer
			code := run(&out, &usage, tt.args)
			if code != 2 {
				t.Errorf("run(%q) exit code = %d, want 2", tt.args, code)
			}
			if got := usage.String(); got != refusal {
				t.Errorf("run(%q) error stream = %q, want %q", tt.args, got, refusal)
			}
			if got := out.String(); got != "" {
				t.Errorf("run(%q) greeting stream = %q, want it empty", tt.args, got)
			}
		})
	}
}

func TestRunAcceptsTerminatorWithNothingLeftOver(t *testing.T) {
	var out, usage bytes.Buffer
	args := []string{"--name=Ada", "--"}
	if code := run(&out, &usage, args); code != 0 {
		t.Fatalf("run(%q) exit code = %d, want 0", args, code)
	}
	if got := out.String(); got != "hello Ada\n" {
		t.Errorf("run(%q) stdout = %q, want %q", args, got, "hello Ada\n")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestRunFailsWhenTheUsageWriteFails pins that the refusal's own write is not
// swallowed: a usage writer that fails must still surface as exit 1, not as
// the refusal's 2 or as a silent success.
func TestRunFailsWhenTheUsageWriteFails(t *testing.T) {
	var out bytes.Buffer
	if code := run(&out, failWriter{}, []string{"extra"}); code != 1 {
		t.Fatalf("exit code = %d, want 1 when the refusal cannot be written", code)
	}
	if out.String() != "" {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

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

// fakeInfo reports a fixed mode so a test can stand in for a character
// device: os.Stat on a temp file reports a regular file, so a real file is
// not a viable device and the fake Stat() writer is the only in-process one.
type fakeInfo struct{ mode os.FileMode }

func (fi fakeInfo) Name() string       { return "fake" }
func (fi fakeInfo) Size() int64        { return 0 }
func (fi fakeInfo) Mode() os.FileMode  { return fi.mode }
func (fi fakeInfo) ModTime() time.Time { return time.Time{} }
func (fi fakeInfo) IsDir() bool        { return false }
func (fi fakeInfo) Sys() any           { return nil }

// deviceWriter writes into a buffer but claims to be a character device via
// its Stat method, the narrow seam colourAllowed reads.
type deviceWriter struct {
	bytes.Buffer
	mode os.FileMode
}

func (d *deviceWriter) Stat() (os.FileInfo, error) { return fakeInfo{d.mode}, nil }

// TestGreetColoursOnACharDevice pins item 54's gate: a character-device
// writer with nothing forbidding colour gets exactly one ANSI-32 pair around
// the whole line, reset emitted before the newline. Byte counts are the
// measured pair from the brief: 15 unnamed, 19 named.
func TestGreetColoursOnACharDevice(t *testing.T) {
	tests := []struct {
		name string
		arg  string
		want string
	}{
		{name: "unnamed", arg: "", want: "\x1b[32mhello\x1b[0m\n"},
		{name: "named", arg: "Ada", want: "\x1b[32mhello Ada\x1b[0m\n"},
	}
	for _, tt := range tests {
		// Pin the colour environment per test: the harness may export
		// TERM=dumb or NO_COLOR, and t.Setenv restores it afterwards so
		// nothing leaks into another test.
		t.Setenv("NO_COLOR", "")
		t.Setenv("TERM", "xterm")
		t.Run(tt.name, func(t *testing.T) {
			var w deviceWriter
			w.mode = os.ModeCharDevice
			if err := greet(&w, tt.arg); err != nil {
				t.Fatalf("greet() error = %v, want nil", err)
			}
			got := w.String()
			if len(got) != len(tt.want) {
				t.Fatalf("greet(%q) wrote %d bytes %q, want %d bytes %q", tt.arg, len(got), got, len(tt.want), tt.want)
			}
			if got != tt.want {
				t.Errorf("greet(%q) = %q, want %q", tt.arg, got, tt.want)
			}
		})
	}
}

// TestGreetStaysPlainWithoutStat is what keeps the eight existing tests green:
// a *bytes.Buffer fails the statMode assertion (comma-ok, no panic) and takes
// the plain path, byte-identical to today.
func TestGreetStaysPlainWithoutStat(t *testing.T) {
	tests := []struct {
		name string
		arg  string
		want string
	}{
		{name: "unnamed", arg: "", want: "hello\n"},
		{name: "named", arg: "Ada", want: "hello Ada\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := greet(&out, tt.arg); err != nil {
				t.Fatalf("greet() error = %v, want nil", err)
			}
			got := out.String()
			if got != tt.want {
				t.Errorf("greet(%q) = %q, want %q", tt.arg, got, tt.want)
			}
			if strings.ContainsRune(got, 0x1b) {
				t.Errorf("greet(%q) output contains 0x1b: %q", tt.arg, got)
			}
		})
	}
}

// TestGreetColourRespectsEnvironment drives the environment gate cell by cell
// with t.Setenv so no variable leaks into another test. Per no-color.org an
// empty NO_COLOR does not opt out; a non-empty one does; TERM=dumb does.
func TestGreetColourRespectsEnvironment(t *testing.T) {
	tests := []struct {
		name   string
		env    [][2]string // explicit assignments for this cell
		colour bool
	}{
		{name: "environment unset", env: nil, colour: true},
		{name: "NO_COLOR empty", env: [][2]string{{"NO_COLOR", ""}}, colour: true},
		{name: "NO_COLOR set", env: [][2]string{{"NO_COLOR", "1"}}, colour: false},
		{name: "TERM dumb", env: [][2]string{{"TERM", "dumb"}}, colour: false},
	}
	for _, tt := range tests {
		// t.Setenv restores the original value at test end, so no variable
		// leaks into another cell; the explicit clears below only pin that
		// the surrounding environment cannot accidentally satisfy a cell.
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", "")
			t.Setenv("TERM", "")
			for _, kv := range tt.env {
				t.Setenv(kv[0], kv[1])
			}
			var w deviceWriter
			w.mode = os.ModeCharDevice
			if err := greet(&w, ""); err != nil {
				t.Fatalf("greet() error = %v, want nil", err)
			}
			got := w.String()
			want := "hello\n"
			if tt.colour {
				want = "\x1b[32mhello\x1b[0m\n"
			}
			if got != want {
				t.Errorf("greet(\"\") = %q (%d bytes), want %q (%d bytes)", got, len(got), want, len(want))
			}
			var n deviceWriter
			n.mode = os.ModeCharDevice
			if err := greet(&n, "Ada"); err != nil {
				t.Fatalf("greet() error = %v, want nil", err)
			}
			wantNamed := "hello Ada\n"
			if tt.colour {
				wantNamed = "\x1b[32mhello Ada\x1b[0m\n"
			}
			if got := n.String(); got != wantNamed {
				t.Errorf("greet(%q) = %q (%d bytes), want %q (%d bytes)", "Ada", got, len(got), wantNamed, len(wantNamed))
			}
		})
	}
}

// TestStripControls pins the enumerated strip set: C0 bytes 0x00-0x1f except
// \t, \n and \r, plus DEL 0x7f. Raw C1 bytes 0x80-0x9f are deliberately kept.
func TestStripControls(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "bare ESC", in: "\x1b", want: ""},
		{name: "CSI reset", in: "A\x1b[0mB", want: "A[0mB"},
		{name: "NUL", in: "\x00", want: ""},
		{name: "DEL", in: "\x7f", want: ""},
		{name: "BEL alone", in: "\a", want: ""},
		{name: "C1 byte kept", in: "A\x9bB", want: "A\x9bB"},
		{name: "exceptions preserved", in: "a\tb\nc\r", want: "a\tb\nc\r"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripControls(tt.in); got != tt.want {
				t.Errorf("stripControls(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestGreetStripsBeforeTheBranch proves the empty/non-empty branch is chosen
// on the cleaned value: a name of nothing but control characters yields the
// plain 6-byte greeting, not "hello \n".
func TestGreetStripsBeforeTheBranch(t *testing.T) {
	var out bytes.Buffer
	if err := greet(&out, "\a"); err != nil {
		t.Fatalf("greet() error = %v, want nil", err)
	}
	if got := out.String(); got != "hello\n" {
		t.Errorf("greet(%q) = %q (%d bytes), want %q (6 bytes)", "\a", got, len(got), "hello\n")
	}
	if len(out.String()) != 6 {
		t.Errorf("greet(%q) wrote %d bytes, want 6", "\a", len(out.String()))
	}
}

// TestGreetKeepsValidUTF8 is the test that catches someone widening the strip
// to raw C1: Áda is the bytes c3 81 64 61, 0x81 sits inside C1 0x80-0x9f, and
// stripping it would leave c3 64 61 which utf8.Valid rejects.
func TestGreetKeepsValidUTF8(t *testing.T) {
	var out bytes.Buffer
	if err := greet(&out, "Áda"); err != nil {
		t.Fatalf("greet() error = %v, want nil", err)
	}
	got := out.String()
	if got != "hello Áda\n" {
		t.Errorf("greet(%q) = %q, want %q", "Áda", got, "hello Áda\n")
	}
	if len(got) != 11 {
		t.Errorf("greet(%q) wrote %d bytes, want 11", "Áda", len(got))
	}
	name := []byte{0xc3, 0x81, 0x64, 0x61}
	if !utf8.Valid(name) {
		t.Errorf("name bytes % x are not valid UTF-8", name)
	}
	if idx := strings.Index(got, "Áda"); idx < 0 {
		t.Errorf("greet(%q) = %q, want the name bytes preserved verbatim", "Áda", got)
	}
}
