// Command goHipster is an experimental workbench for analytical methods and
// frameworks non-traditional to DFIR and threat hunting.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Stdout))
}

// run writes the banner and returns the process exit code.
func run(w io.Writer) int {
	if _, err := fmt.Fprintln(w, "goHipster: experimental — nothing to run yet"); err != nil {
		return 1
	}
	return 0
}
