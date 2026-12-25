//go:build !darwin

package shell

import "github.com/wailsapp/wails/v3/pkg/application"

func applyWindowPlatformOptions(opts *application.WebviewWindowOptions) {
	opts.Frameless = true
}
