package shell

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/hashcott/ghostline/internal/logx"
)

// clientLog writes the GUI's log under
// ~/Library/Application Support/Ghostline/logs; without a config directory
// it goes to stderr.
func clientLog() (*slog.Logger, io.Closer) {
	if dir, err := os.UserConfigDir(); err == nil {
		if w, err := logx.NewRotating(filepath.Join(dir, "Ghostline", "logs"), "ghostline-gui", 5<<20, 3); err == nil {
			return slog.New(slog.NewTextHandler(w, nil)), w
		}
	}
	return slog.New(slog.NewTextHandler(os.Stderr, nil)), io.NopCloser(nil)
}
