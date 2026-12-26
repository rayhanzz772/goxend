//go:build windows

package windows

import (
	"encoding/pem"
	"fmt"

	"golang.org/x/sys/windows"
)

// InstallTrustedCert adds the self-signed GoBridge certificate to the current
// user's Trusted Root store so WebView2 trusts the local HTTPS server.
// It is idempotent (ADD_REPLACE_EXISTING).
func InstallTrustedCert(pemBytes []byte) error {
	block, _ := pem.Decode(pemBytes)
	if block == nil || block.Type != "CERTIFICATE" {
		return fmt.Errorf("no certificate found in PEM")
	}
	der := block.Bytes

	certCtx, err := windows.CertCreateCertificateContext(
		windows.X509_ASN_ENCODING|windows.PKCS_7_ASN_ENCODING,
		&der[0], uint32(len(der)),
	)
	if err != nil {
		return fmt.Errorf("CertCreateCertificateContext: %w", err)
	}
	defer windows.CertFreeCertificateContext(certCtx)

	rootName, err := windows.UTF16PtrFromString("Root")
	if err != nil {
		return err
	}
	store, err := windows.CertOpenSystemStore(0, rootName)
	if err != nil {
		return fmt.Errorf("CertOpenStore(Root): %w", err)
	}
	defer windows.CertCloseStore(store, 0)

	if err := windows.CertAddCertificateContextToStore(
		store, certCtx, windows.CERT_STORE_ADD_REPLACE_EXISTING, nil,
	); err != nil {
		return fmt.Errorf("CertAddCertificateContextToStore: %w", err)
	}
	return nil
}
