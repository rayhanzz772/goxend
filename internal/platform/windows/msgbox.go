//go:build windows

package windows

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// ShowFatalError reports startup failures when built with -H=windowsgui (no console).
func ShowFatalError(err error) {
	user32 := syscall.NewLazyDLL("user32.dll")
	messageBox := user32.NewProc("MessageBoxW")
	text, errText := syscall.UTF16PtrFromString(
		fmt.Sprintf("GoBridge could not start:\n\n%s\n\nSee %s for details.", err, DefaultLogPath()),
	)
	caption, errCaption := syscall.UTF16PtrFromString("GoBridge")
	if errText != nil || errCaption != nil {
		return
	}
	messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), 0x10) // MB_ICONERROR
}

// DefaultLogPath is %LOCALAPPDATA%\GoBridge\gobridge.log, empty if LOCALAPPDATA is unset.
func DefaultLogPath() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "GoBridge", "gobridge.log")
	}
	return ""
}
