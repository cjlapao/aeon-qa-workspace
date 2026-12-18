// Command hello prints a greeting, optionally addressed to a name given by
// --name, and refuses any positional argument left over after flag parsing.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// greet writes the greeting for name to w. The name is stripped of control
// characters first and the empty/non-empty branch is chosen on the cleaned
// value, so a name of nothing but control characters prints plain "hello\n".
// The line is coloured green only when w is a character device and nothing in
// the environment forbids colour.
func greet(w io.Writer, name string) error {
	msg := "hello"
	if cleaned := stripControls(name); cleaned != "" {
		msg = "hello " + cleaned
	}
	if colourAllowed(w) {
		// One escape pair around the whole line, reset BEFORE the newline so
		// colour never leaks past it.
		if _, err := fmt.Fprintf(w, "\x1b[32m%s\x1b[0m\n", msg); err != nil {
			return err
		}
		return nil
	}
	if _, err := fmt.Fprintln(w, msg); err != nil {
		return err
	}
	return nil
}

// statMode is the narrow seam the device test needs: an injected writer need
// not be an *os.File, and a *bytes.Buffer simply fails the assertion below.
type statMode interface {
	Stat() (os.FileInfo, error)
}

// colourAllowed reports whether the greeting should be coloured. Both
// environment variables are read at call time so a test can drive them with
// t.Setenv and cannot leak one into another test.
func colourAllowed(w io.Writer) bool {
	f, ok := w.(statMode)
	if !ok {
		return false // a *bytes.Buffer or any non-device writer takes the plain path
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	if st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false // present AND non-empty; NO_COLOR= empty does not suppress
	}
	return os.Getenv("TERM") != "dumb"
}

// stripControls removes C0 bytes 0x00-0x1f except \t, \n and \r, plus DEL
// 0x7f. Raw C1 bytes 0x80-0x9f are deliberately kept: they carry the
// continuation bytes of UTF-8 sequences (Áda is c3 81 64 61) and stripping
// them would break valid text and the 11-byte count pinned by TC-012.
func stripControls(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 && c != '\t' && c != '\n' && c != '\r' {
			continue
		}
		if c == 0x7f {
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// run writes the greeting to w for the --name flag in args, writes any flag
// usage or refusal to usage, and returns the process exit code: 0 on success,
// 1 when the greeting or the refusal cannot be written, 2 when the flags
// cannot be parsed or a positional argument was left over. All behaviour lives
// here, with the writers injected, so the tests can drive it without starting
// the compiled binary.
func run(w io.Writer, usage io.Writer, args []string) int {
	fs := flag.NewFlagSet("hello", flag.ContinueOnError)
	fs.SetOutput(usage)
	name := fs.String("name", "", "the name to greet")
	if err := fs.Parse(args); err != nil {
		// Parse has already written the message and the usage line to usage;
		// only the exit code is ours to decide.
		if errors.Is(err, flag.ErrHelp) {
			return 0 // -h / -help: usage, exit 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		// A positional argument left over after parsing is refused here, ahead
		// of any greeting, so the greeting stream stays empty. The refusal is
		// this fixed line and nothing else: it is written directly rather than
		// through fs.Usage(), whose block varies between Go versions, and the
		// offending arguments are not echoed back.
		if _, err := fmt.Fprint(usage, "usage: hello\n"); err != nil {
			return 1
		}
		return 2
	}
	if err := greet(w, *name); err != nil {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Args[1:]))
}
