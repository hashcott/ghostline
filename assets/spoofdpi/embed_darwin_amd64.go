//go:build darwin && amd64

package spoofdpi

import (
	"embed"
	"io/fs"
)

//go:embed amd64/spoofdpi
var raw embed.FS

// FS holds the darwin/amd64 SpoofDPI binary at the root ("spoofdpi").
var FS fs.FS = mustSub(raw, "amd64")
