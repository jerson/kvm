package websecure

import (
	"bytes"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

var (
	fixtureEd25519Certificate = `-----BEGIN CERTIFICATE-----
MIIBQDCB86ADAgECAhQdB4qB6dV0/u1lwhJofQgkmjjV1zAFBgMrZXAwLzELMAkG
A1UEBhMCREUxIDAeBgNVBAMMF2VkMjU1MTktdGVzdC5qZXRrdm0uY29tMB4XDTI1
MDUyMzEyNTkyN1oXDTI3MDQyMzEyNTkyN1owLzELMAkGA1UEBhMCREUxIDAeBgNV
BAMMF2VkMjU1MTktdGVzdC5qZXRrdm0uY29tMCowBQYDK2VwAyEA9tLyoulJn7Ev
bf8kuD1ZGdA092773pCRjFEDKpXHonyjITAfMB0GA1UdDgQWBBRkmrVMfsLY57iy
r/0POP0S4QxCADAFBgMrZXADQQBfTRvqavLHDYQiKQTgbGod+Yn+fIq2lE584+1U
C4wh9peIJDFocLBEAYTQpEMKxa4s0AIRxD+a7aCS5oz0e/0I
-----END CERTIFICATE-----`

	fixtureEd25519PrivateKey = `-----BEGIN PRIVATE KEY-----
MC4CAQAwBQYDK2VwBCIEIKV08xUsLRHBfMXqZwxVRzIbViOp8G7aQGjPvoRFjujB
-----END PRIVATE KEY-----`
)

func TestSaveAndReloadEd25519Certificate(t *testing.T) {
	const hostname = "ed25519-test.jetkvm.com"
	dir := t.TempDir()
	store := NewCertStore(dir, nil)
	if err, warning := store.ValidateAndSaveCertificate(hostname, fixtureEd25519Certificate, fixtureEd25519PrivateKey, true); err != nil || warning != nil {
		t.Fatalf("failed to save certificate: error=%v, warning=%v", err, warning)
	}
	assertReloadedEd25519Certificate(t, dir, hostname)
}

func TestReloadLegacyEd25519Certificate(t *testing.T) {
	const hostname = "ed25519-test.jetkvm.com"
	dir := t.TempDir()
	cert, err := tls.X509KeyPair([]byte(fixtureEd25519Certificate), []byte(fixtureEd25519PrivateKey))
	if err != nil {
		t.Fatalf("invalid test fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, hostname+".crt"), []byte(fixtureEd25519Certificate), 0600); err != nil {
		t.Fatal(err)
	}
	legacyKey := pem.EncodeToMemory(&pem.Block{Type: "ED25519 PRIVATE KEY", Bytes: cert.PrivateKey.(ed25519.PrivateKey)})
	if err := os.WriteFile(filepath.Join(dir, hostname+".key"), legacyKey, 0600); err != nil {
		t.Fatal(err)
	}
	assertReloadedEd25519Certificate(t, dir, hostname)
}

func assertReloadedEd25519Certificate(t *testing.T, dir, hostname string) {
	t.Helper()
	freshStore := NewCertStore(dir, nil)
	freshStore.LoadCertificates()
	got := freshStore.GetCertificate(hostname)
	if got == nil {
		t.Fatal("certificate was not loaded from disk")
	}

	want, err := tls.X509KeyPair([]byte(fixtureEd25519Certificate), []byte(fixtureEd25519PrivateKey))
	if err != nil {
		t.Fatalf("invalid test fixture: %v", err)
	}
	if len(got.Certificate) != 1 || !bytes.Equal(got.Certificate[0], want.Certificate[0]) {
		t.Fatal("reloaded certificate differs from the original")
	}
	key, ok := got.PrivateKey.(ed25519.PrivateKey)
	if !ok || !key.Equal(want.PrivateKey) {
		t.Fatal("reloaded Ed25519 key differs from the original")
	}
}
