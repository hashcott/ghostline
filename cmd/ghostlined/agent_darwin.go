package main

import (
	"fmt"
	"io"
	"os"
)

// restoreHint is the way back after a failed install or uninstall. self is
// named in full: ghostlined may not be in PATH.
func restoreHint(self string) string {
	return fmt.Sprintf("ghostlined: to put DNS back, run: sudo %q --restore", self)
}

// runSessionAgent: macOS has no session tasks yet.
func runSessionAgent(io.Reader, io.Writer) int {
	fmt.Fprintln(os.Stderr, "ghostlined: session agents are Linux only")
	return 2
}
