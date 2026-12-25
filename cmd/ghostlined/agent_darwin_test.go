package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSessionAgent_LinuxOnly(t *testing.T) {
	require.Equal(t, 2, runSessionAgent(&bytes.Buffer{}, &bytes.Buffer{}))
}

// The installed daemon's path has a space and may not be in PATH. The line is
// pasted into a shell after sudo, which must see the path as it is.
func TestRestoreHint_QuotesThePathForTheShell(t *testing.T) {
	require.Equal(t, `ghostlined: to put DNS back, run: sudo '/Library/Application Support/Ghostline/bin/ghostlined' --restore`,
		restoreHint("/Library/Application Support/Ghostline/bin/ghostlined"))
	for _, path := range []string{"/a b/ghostlined", "/$(echo no)/`echo no`/$HOME/ghostlined", "/Harry's Mac/ghostlined"} {
		line := strings.TrimPrefix(restoreHint(path), "ghostlined: to put DNS back, run: sudo ")
		out, err := exec.Command("/bin/sh", "-c", `printf '%s\n' `+line).Output()
		require.NoError(t, err, line)
		require.Equal(t, path+"\n--restore\n", string(out))
	}
}
