//go:build !windows

package windows

// OpenDesktop is a no-op off Windows; callers fall back to headless serving.
func OpenDesktop(string) error { return ErrDesktopUnsupported }
