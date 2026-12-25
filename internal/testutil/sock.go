package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// SockPath returns a path for a test's unix socket. t.TempDir() is too long
// on macOS, where a socket path holds 104 bytes.
func SockPath(t testing.TB) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "gl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "ctl.sock")
}
