package windows

import "errors"

// ErrDesktopUnsupported means the desktop window is unavailable on this OS.
var ErrDesktopUnsupported = errors.New("desktop window is only supported on Windows")
