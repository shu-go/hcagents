//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// showNoActivate shows win without taking the focus (auto hide). Wails' Show
// uses SW_SHOW, which activates the window: when hcagents may take the
// foreground (e.g. its window had it last), the keys typed elsewhere went to it.
// The window is shown here first; Show then only syncs Wails' state and the
// WebView, as SW_SHOW on a visible window doesn't activate it.
func showNoActivate(win *application.WebviewWindow) {
	application.InvokeSync(func() {
		if hwnd := win.NativeWindow(); hwnd != nil {
			w32.SetWindowPos(w32.HWND(hwnd), w32.HWND_TOP, 0, 0, 0, 0,
				w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOACTIVATE|w32.SWP_SHOWWINDOW)
		}
	})
	win.Show()
}
