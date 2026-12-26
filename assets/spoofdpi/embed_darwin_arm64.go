//go:build darwin && arm64

package spoofdpi

import "embed"

//go:embed spoofdpi
var FS embed.FS
