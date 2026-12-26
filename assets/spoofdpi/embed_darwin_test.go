//go:build darwin

package spoofdpi_test

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"runtime"
	"testing"

	spoofdpi "github.com/hashcott/ghostline/assets/spoofdpi"
	pins "github.com/hashcott/ghostline/internal/dpi/spoofdpi"
	"github.com/stretchr/testify/require"
)

func TestEmbeddedFilesMatchPinnedHashes(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		_, err := fs.ReadFile(spoofdpi.FS, "spoofdpi")
		require.Error(t, err)
		return
	}
	for name, want := range pins.Arm64Pins {
		b, err := fs.ReadFile(spoofdpi.FS, name)
		require.NoError(t, err, name)
		h := sha256.Sum256(b)
		require.Equal(t, want, hex.EncodeToString(h[:]), name)
	}
}
