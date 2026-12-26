//go:build !windows

package windows

// InstallTrustedCert is a no-op off Windows.
func InstallTrustedCert([]byte) error { return nil }
