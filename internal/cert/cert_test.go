package cert

import (
	"crypto/tls"
	"crypto/x509"
	"testing"
)

func TestLoadOrCreateAndReuse(t *testing.T) {
	dir := t.TempDir()
	ips := []string{"192.168.1.5", "10.0.0.2"}
	m, err := LoadOrCreate(dir, ips)
	if err != nil {
		t.Fatal(err)
	}
	fp := m.Fingerprint()
	if len(fp) != 95 { // 32 bytes, colon-separated hex
		t.Fatalf("fingerprint format: %q", fp)
	}
	pair, err := m.GetCertificate(nil)
	if err != nil || pair == nil {
		t.Fatalf("GetCertificate: %v", err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ip := range leaf.IPAddresses {
		if ip.String() == "192.168.1.5" {
			found = true
		}
	}
	if !found {
		t.Fatalf("SANs missing 192.168.1.5: %v", leaf.IPAddresses)
	}
	if len(m.CertPEM()) == 0 {
		t.Fatal("empty CertPEM")
	}

	// Same dir + same IPs reuses the certificate (stable fingerprint).
	m2, err := LoadOrCreate(dir, ips)
	if err != nil {
		t.Fatal(err)
	}
	if m2.Fingerprint() != fp {
		t.Fatalf("fingerprint changed on reuse: %s vs %s", m2.Fingerprint(), fp)
	}

	// New IP rotates the certificate.
	if err := m2.EnsureForIPs([]string{"192.168.1.9"}); err != nil {
		t.Fatal(err)
	}
	if m2.Fingerprint() == fp {
		t.Fatal("fingerprint should change after IP rotation")
	}
}

func TestTLSConfigPinsAES256GCM(t *testing.T) {
	m, err := LoadOrCreate(t.TempDir(), []string{"127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := m.TLSConfig()
	if cfg.MinVersion != tls.VersionTLS12 || cfg.MaxVersion != tls.VersionTLS12 {
		t.Fatalf("version range = %v..%v, want TLS1.2 pinned", cfg.MinVersion, cfg.MaxVersion)
	}
	want := map[uint16]bool{tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384: true, tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384: true}
	if len(cfg.CipherSuites) == 0 {
		t.Fatal("empty CipherSuites")
	}
	for _, cs := range cfg.CipherSuites {
		if !want[cs] {
			t.Fatalf("unexpected cipher suite %d (want AES-256-GCM only)", cs)
		}
	}
}
