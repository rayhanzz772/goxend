//go:build windows

package windows

import (
	"crypto/sha1"
	"encoding/pem"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// InstallTrustedCert adds the self-signed GoXend certificate to the current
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

	// Skip if this exact cert (SHA-1 thumbprint) is already trusted: re-adding
	// with ADD_REPLACE_EXISTING makes Windows prompt to delete + reinstall the
	// root cert on every startup. CERT_FIND_SHA1_HASH expects a CRYPT_HASH_BLOB.
	thumb := sha1.Sum(der)
	blob := struct {
		cbData uint32
		pbData *byte
	}{cbData: uint32(len(thumb)), pbData: &thumb[0]}
	if found, _ := windows.CertFindCertificateInStore(
		store, windows.X509_ASN_ENCODING, 0, windows.CERT_FIND_SHA1_HASH, unsafe.Pointer(&blob), nil,
	); found != nil {
		_ = windows.CertFreeCertificateContext(found)
		return nil
	}

	if err := windows.CertAddCertificateContextToStore(
		store, certCtx, windows.CERT_STORE_ADD_REPLACE_EXISTING, nil,
	); err != nil {
		return fmt.Errorf("CertAddCertificateContextToStore: %w", err)
	}
	return nil
}
