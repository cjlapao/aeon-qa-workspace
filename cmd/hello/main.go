// Command hello prints a greeting, optionally addressed to a name given by --name.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// greet writes the greeting for name to w. The value is used verbatim and an
// empty name takes the plain branch, so --name= prints "hello\n" and not
// "hello \n" with a trailing space.
func greet(w io.Writer, name string) error {
	msg := "hello"
	if name != "" {
		msg = "hello " + name
	}
	if _, err := fmt.Fprintln(w, msg); err != nil {
		return err
	}
	return nil
}

// run writes the greeting to w for the --name flag in args, writes any flag
// usage to usage, and returns the process exit code: 0 on success, 1 when the
// greeting cannot be written, 2 when the flags cannot be parsed. All behaviour
// lives here, with the writers injected, so the tests can drive it without
// starting the compiled binary.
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
	if err := greet(w, *name); err != nil {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Args[1:]))
}
