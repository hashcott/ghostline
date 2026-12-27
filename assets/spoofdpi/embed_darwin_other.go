//go:build darwin && !arm64 && !amd64

package spoofdpi

import (
	"embed"
	"io/fs"
)

var FS fs.FS = embed.FS{}
