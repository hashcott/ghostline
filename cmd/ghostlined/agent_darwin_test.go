package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSessionAgent_LinuxOnly(t *testing.T) {
	require.Equal(t, 2, runSessionAgent(&bytes.Buffer{}, &bytes.Buffer{}))
}

// The installed daemon's path has a space and may not be in PATH.
func TestRestoreHint_QuotesThePath(t *testing.T) {
	require.Equal(t, `ghostlined: to put DNS back, run: sudo "/Library/Application Support/Ghostline/bin/ghostlined" --restore`,
		restoreHint("/Library/Application Support/Ghostline/bin/ghostlined"))
}
