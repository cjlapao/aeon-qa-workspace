// Command hello prints a greeting.
//
// Usage:
//
//	hello                # prints "Hello, world!"
//	hello Alice          # prints "Hello, Alice!"
//	hello Alice pt       # prints "Olá, Alice!"
//
// The name is the first argument and the language the second, optional one.
// Any language the greet package does not support is answered in English.
// More than two arguments is a usage error: the usage line goes to stderr and
// the exit code is 1.
package main

import (
	"fmt"
	"io"
	"os"

	"example.com/aeon-qa/internal/greet"
)

// maxArgs is how many positional arguments the command accepts: a name and an
// optional language. Anything more is a mistake worth reporting rather than
// silently ignoring, because the extra word is usually a typo in the name or
// the language.
const maxArgs = 2

// usageLine names the accepted arguments. It is a package-level value so the
// tests can compare against it instead of retyping it.
const usageLine = "usage: hello [name] [language]"

// parseArgs turns the command-line arguments into the name and language to
// greet in. Zero arguments ask for the default greeting in English, one
// argument names someone, and two name someone in a specific language. More
// than two arguments is an error, and the returned error text carries the
// usage line so the caller can print it verbatim.
func parseArgs(args []string) (name, lang string, err error) {
	switch len(args) {
	case 0:
		return "", "", nil
	case 1:
		return args[0], "", nil
	case 2:
		return args[0], args[1], nil
	default:
		return "", "", fmt.Errorf("hello: got %d arguments, want at most %d\n%s", len(args), maxArgs, usageLine)
	}
}

// writeln writes line and a trailing newline to w, reporting any write
// failure. Every output in run goes through it so no write error is silently
// dropped: a greeting that never reached its destination is a failed run, not
// a successful one.
func writeln(w io.Writer, line string) error {
	_, err := fmt.Fprintln(w, line)
	return err
}

// run parses args, prints the greeting to stdout, and returns the process exit
// code: 0 on success, 1 when the arguments are not accepted or the greeting
// could not be written. All behaviour lives here — with the output writers
// injected and no os.Exit — so the tests can drive it directly instead of
// starting the compiled binary.
func run(args []string, stdout, stderr io.Writer) int {
	name, lang, err := parseArgs(args)
	if err != nil {
		// A diagnostic that cannot be written has no second channel to
		// complain through, so the write error is dropped on purpose: the
		// exit code below is the only report left to give.
		_ = writeln(stderr, err.Error())
		return 1
	}
	if err := writeln(stdout, greet.GreetIn(name, lang)); err != nil {
		// Say where we can that the greeting did not land, then fail rather
		// than exit 0 on a line the reader never received.
		_ = writeln(stderr, "hello: writing greeting: "+err.Error())
		return 1
	}
	return 0
}

// main is the thin OS edge: it hands the real arguments and writers to run and
// forwards its exit code. flag.ExitOnError-style handling is deliberately
// avoided — it would hand the exit codes to another package and make this
// behaviour untestable without a subprocess.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
