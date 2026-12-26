//go:build !windows

package windows

func ShowFatalError(error) {}

func DefaultLogPath() string { return "" }
