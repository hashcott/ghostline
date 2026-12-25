package shell

import "github.com/wailsapp/wails/v3/pkg/application"

func applyWindowPlatformOptions(opts *application.WebviewWindowOptions) {
	opts.Frameless = false
	opts.Mac.TitleBar = application.MacTitleBarHiddenInset
	opts.Mac.Appearance = application.NSAppearanceNameDarkAqua
}
