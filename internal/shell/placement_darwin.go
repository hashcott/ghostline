package shell

import "github.com/wailsapp/wails/v3/pkg/application"

// windowScale: on macOS window sizes and positions both use logical points.
func windowScale(*application.WebviewWindow) float64 { return 1 }

// centre centres the window on the active screen using AppKit coordinates.
func centre(w *application.WebviewWindow) { w.Center() }
