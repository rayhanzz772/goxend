//go:build windows

package windows

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	webview2 "github.com/jchv/go-webview2"
)

// OpenDesktop opens the GoBridge UI in a native WebView2 window and blocks
// until the user closes it. The backend runs in-process, so no console flash.
func OpenDesktop(url string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	dataPath := ""
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		dataPath = filepath.Join(v, "GoBridge", "WebView2")
		_ = os.MkdirAll(dataPath, 0o755)
	}

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "GoBridge",
			Width:  1200,
			Height: 800,
			IconId: 32512, // IDI_APPLICATION from goversioninfo -application-icon
			Center: true,
		},
	})
	if w == nil {
		return fmt.Errorf("WebView2 runtime not available; install it from https://developer.microsoft.com/en-us/microsoft-edge/webview2/ or run with GOBRIDGE_WINDOW=0 to use a browser")
	}
	defer w.Destroy()

	w.Navigate(url)
	w.Run()
	return nil
}
