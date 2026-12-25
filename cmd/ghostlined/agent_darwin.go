package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// details: M1 has no GUI, so the commands say what is wrong.
const details = true

// restoreHint is the way back after a failed install or uninstall. self is
// named in full (ghostlined may not be in PATH) and single-quoted, so the
// shell it is pasted into expands nothing.
func restoreHint(self string) string {
	quoted := "'" + strings.ReplaceAll(self, "'", `'\''`) + "'"
	return "ghostlined: to put DNS back, run: sudo " + quoted + " --restore"
}

// runSessionAgent: macOS has no session tasks yet.
func runSessionAgent(io.Reader, io.Writer) int {
	fmt.Fprintln(os.Stderr, "ghostlined: session agents are Linux only")
	return 2
}
