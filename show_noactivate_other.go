//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// showNoActivate shows win. A background accessory app's window doesn't take
// the focus here; only Windows needed more (show_noactivate_windows.go).
func showNoActivate(win *application.WebviewWindow) {
	win.Show()
}
