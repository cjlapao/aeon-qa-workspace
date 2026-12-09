// Command hello prints a greeting and takes no arguments.
package main

import (
	"fmt"
	"io"
	"os"
)

// run writes the greeting to w and returns the process exit code. All behaviour lives here, with the writer injected, so the tests can drive
// it without starting the compiled binary.
func run(w io.Writer) int {
	if _, err := fmt.Fprintln(w, "hello"); err != nil {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stdout))
}
