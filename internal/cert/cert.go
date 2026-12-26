// Package cert manages the self-signed TLS certificate for the HTTPS server.
package cert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Manager holds the current server certificate and rotates it when the
// advertised LAN addresses change or it nears expiry.
type Manager struct {
	dir     string
	current atomic.Pointer[tls.Certificate]
	leaf    atomic.Pointer[x509.Certificate]
	ips     atomic.Value // []string sorted
}

// LoadOrCreate loads cert.pem/key.pem from dir, generating them when missing,
// expired, or not covering ips.
func LoadOrCreate(dir string, ips []string) (*Manager, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	m := &Manager{dir: dir}
	if err := m.loadOrCreate(ips); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) certPath() string { return filepath.Join(m.dir, "cert.pem") }
func (m *Manager) keyPath() string  { return filepath.Join(m.dir, "key.pem") }

// GetCertificate implements tls.Config.GetCertificate.
func (m *Manager) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return m.current.Load(), nil
}

// Fingerprint is the SHA-256 of the DER certificate, colon-separated uppercase hex.
func (m *Manager) Fingerprint() string {
	leaf := m.leaf.Load()
	if leaf == nil {
		return ""
	}
	sum := sha256.Sum256(leaf.Raw)
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

// CertPEM returns the current certificate in PEM form (for trust installation).
func (m *Manager) CertPEM() []byte {
	leaf := m.leaf.Load()
	if leaf == nil {
		return nil
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leaf.Raw})
}

// TLSConfig returns the server TLS configuration pinning AES-256-GCM.
// Go's crypto/tls cannot pin a TLS 1.3 cipher suite (those are always
// negotiated, AES-128-GCM included), so the suite is pinned at TLS 1.2 with
// ECDHE key exchange (forward secrecy) and AES-256-GCM.
func (m *Manager) TLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		MaxVersion: tls.VersionTLS12,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		},
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
		GetCertificate:   m.GetCertificate,
	}
}

// EnsureForIPs regenerates the certificate when ips differ from the current SANs.
func (m *Manager) EnsureForIPs(ips []string) error {
	want := sortedIPs(ips)
	if cur, _ := m.ips.Load().([]string); slices.Equal(cur, want) {
		return nil
	}
	return m.loadOrCreate(ips)
}

func (m *Manager) loadOrCreate(ips []string) error {
	key, err := m.loadOrCreateKey()
	if err != nil {
		return err
	}
	if pair, err := m.tryLoad(ips); err == nil && pair != nil {
		m.setCurrent(pair)
		m.ips.Store(sortedIPs(ips))
		return nil
	}
	pair, err := m.generate(key, ips)
	if err != nil {
		return err
	}
	m.setCurrent(pair)
	m.ips.Store(sortedIPs(ips))
	return nil
}

func (m *Manager) tryLoad(ips []string) (*tls.Certificate, error) {
	pair, err := tls.LoadX509KeyPair(m.certPath(), m.keyPath())
	if err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, err
	}
	if time.Until(leaf.NotAfter) < 30*24*time.Hour {
		return nil, fmt.Errorf("certificate expiring")
	}
	for _, want := range ips {
		found := false
		for _, have := range leaf.IPAddresses {
			if have.String() == want {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("certificate missing SAN %s", want)
		}
	}
	return &pair, nil
}

func (m *Manager) generate(key *ecdsa.PrivateKey, ips []string) (*tls.Certificate, error) {
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	hostname, _ := os.Hostname()
	dnsNames := []string{"localhost"}
	if hostname != "" {
		dnsNames = append(dnsNames, hostname)
	}
	ipAddresses := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	for _, s := range ips {
		if ip := net.ParseIP(s); ip != nil {
			ipAddresses = append(ipAddresses, ip)
		}
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "GoBridge", Organization: []string{"GoBridge"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     dnsNames,
		IPAddresses:  ipAddresses,
		// Self-signed leaf that can also be installed as a local trust anchor.
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(m.certPath(), certPEM, 0o644); err != nil {
		return nil, err
	}
	pair, err := tls.X509KeyPair(certPEM, m.keyPEM(key))
	if err != nil {
		return nil, err
	}
	return &pair, nil
}

func (m *Manager) setCurrent(pair *tls.Certificate) {
	leaf, _ := x509.ParseCertificate(pair.Certificate[0])
	m.leaf.Store(leaf)
	m.current.Store(pair)
}

func (m *Manager) loadOrCreateKey() (*ecdsa.PrivateKey, error) {
	if data, err := os.ReadFile(m.keyPath()); err == nil {
		block, _ := pem.Decode(data)
		if block != nil {
			if k, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
				return k, nil
			}
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(m.keyPath(), m.keyPEM(key), 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

func (m *Manager) keyPEM(key *ecdsa.PrivateKey) []byte {
	der, _ := x509.MarshalECPrivateKey(key)
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
}

func sortedIPs(ips []string) []string {
	out := slices.Clone(ips)
	slices.Sort(out)
	return slices.Compact(out)
}

// FingerprintBytes is a small helper for tests/logging.
func FingerprintBytes(der []byte) string {
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])
}
