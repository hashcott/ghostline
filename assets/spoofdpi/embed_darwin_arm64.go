//go:build darwin && arm64

package spoofdpi

import (
	"embed"
	"io/fs"
)

//go:embed arm64/spoofdpi
var raw embed.FS

// FS holds the darwin/arm64 SpoofDPI binary at the root ("spoofdpi").
var FS fs.FS = mustSub(raw, "arm64")
