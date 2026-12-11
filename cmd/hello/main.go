// Command hello prints a greeting, optionally to a named person via --name.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// greet writes the greeting for name to w and returns the process exit code.
// An empty name behaves exactly like no flag: the greeting is "hello".
func greet(w io.Writer, name string) int {
	msg := "hello"
	if name != "" {
		msg = "hello " + name
	}
	if _, err := fmt.Fprintln(w, msg); err != nil {
		return 1
	}
	return 0
}

// run parses args (a fresh FlagSet each call, so tests stay independent),
// then delegates to greet. Flag-parse errors exit 2 (flag.Error handling);
// a write failure still returns 1, as TestRunFailsWhenTheWriteFails pins.
func run(w io.Writer, args []string) int {
	fs := flag.NewFlagSet("hello", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // keep usage noise out of the greeting stream
	name := fs.String("name", "", "greet a named person")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return greet(w, *name)
}

func main() {
	os.Exit(run(os.Stdout, os.Args[1:]))
}
