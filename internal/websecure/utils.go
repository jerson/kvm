package websecure

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
)

// Up to 128 bits, per Go stdlib's generate_cert.go example.
// RFC 5280 §4.1.2.2 caps serial numbers at 20 octets and Apple's DER
// parser enforces this; a wider limit produces ~500-byte serials that
// macOS rejects with "Unknown format in import" before any trust eval.
var serialNumberLimit = new(big.Int).Lsh(big.NewInt(1), 128)

// maxValidSerialBits is the upper bound (in bits) at which an X.509
// serial number still fits within RFC 5280's 20-octet cap once
// ASN.1-encoded. Anything beyond this is rejected by Apple's TLS stack.
const maxValidSerialBits = 159

func withSecretFile(filename string, f func(*os.File) error) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer file.Close()

	return f(file)
}

func keyToFile(cert *tls.Certificate, filename string) error {
	var keyBlock pem.Block
	switch k := cert.PrivateKey.(type) {
	case *rsa.PrivateKey:
		keyBlock = pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(k),
		}
	case *ecdsa.PrivateKey:
		b, e := x509.MarshalECPrivateKey(k)
		if e != nil {
			return fmt.Errorf("failed to marshal EC private key: %v", e)
		}
		keyBlock = pem.Block{
			Type:  "EC PRIVATE KEY",
			Bytes: b,
		}
	case ed25519.PrivateKey:
		block, err := ed25519KeyBlock(k)
		if err != nil {
			return err
		}
		keyBlock = *block
	default:
		return fmt.Errorf("unknown private key type: %T", k)
	}

	err := withSecretFile(filename, func(file *os.File) error {
		return pem.Encode(file, &keyBlock)
	})

	if err != nil {
		return fmt.Errorf("failed to save private key: %w", err)
	}

	return nil
}

func ed25519KeyBlock(key ed25519.PrivateKey) (*pem.Block, error) {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Ed25519 private key: %w", err)
	}
	return &pem.Block{Type: "PRIVATE KEY", Bytes: der}, nil
}

func loadStoredKeyPair(certFile, keyFile string) (tls.Certificate, error) {
	certPEM, err := os.ReadFile(certFile)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM, err := os.ReadFile(keyFile)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err == nil {
		return cert, nil
	}

	// Older JetKVM versions saved raw Ed25519 keys under this PEM label.
	// Read those files too, but still let TLS check the key against the certificate.
	block, rest := pem.Decode(keyPEM)
	if block == nil || block.Type != "ED25519 PRIVATE KEY" ||
		len(block.Bytes) != ed25519.PrivateKeySize || len(bytes.TrimSpace(rest)) != 0 {
		return cert, err
	}
	key := ed25519.PrivateKey(block.Bytes)
	if !key.Equal(ed25519.NewKeyFromSeed(key.Seed())) {
		return cert, fmt.Errorf("invalid stored Ed25519 private key")
	}
	pkcs8, err := ed25519KeyBlock(key)
	if err != nil {
		return cert, err
	}
	return tls.X509KeyPair(certPEM, pem.EncodeToMemory(pkcs8))
}

func certToFile(cert *tls.Certificate, filename string) error {
	return withSecretFile(filename, func(file *os.File) error {
		for _, c := range cert.Certificate {
			block := pem.Block{
				Type:  "CERTIFICATE",
				Bytes: c,
			}

			err := pem.Encode(file, &block)
			if err != nil {
				return fmt.Errorf("failed to save certificate: %w", err)
			}
		}

		return nil
	})
}

func generateSerialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, serialNumberLimit)
}
