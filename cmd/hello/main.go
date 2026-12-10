// Command hello prints a greeting. With no --name flag it prints
// "hello"; with --name it prints "hello <name>".
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// greet returns the greeting line for a name: plain "hello" when name is
// empty (flag absent or explicitly ""), "hello <name>" otherwise.
func greet(name string) string {
	if name == "" {
		return "hello"
	}
	return "hello " + name
}

// run writes the greeting for name to w and returns the process exit code.
// All behaviour lives here, with the writer injected, so the tests can drive
// it without starting the compiled binary.
func run(w io.Writer, name string) int {
	if _, err := fmt.Fprintln(w, greet(name)); err != nil {
		return 1
	}
	return 0
}

func main() {
	name := flag.String("name", "", "name to greet (optional)")
	flag.Parse()
	os.Exit(run(os.Stdout, *name))
}
