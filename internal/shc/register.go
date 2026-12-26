package shc

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"net/http"
	"time"
)

// Bosch's terms require the "oss_" and "OSS " prefixes and the restricted role.
const (
	clientID   = "oss_shc_mcp"
	clientName = "OSS shc_mcp"
	clientRole = "ROLE_RESTRICTED_CLIENT"

	certificateValidity = 10 * 365 * 24 * time.Hour
)

type registration struct {
	Type        string `json:"@type"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	PrimaryRole string `json:"primaryRole"`
	Certificate string `json:"certificate"`
}

// Register makes the controller accept this client's certificate. The
// controller must be in pairing mode, which its front button starts.
func (c *Client) Register(ctx context.Context, systemPassword string) error {
	header := http.Header{}
	header.Set("Systempassword", base64.StdEncoding.EncodeToString([]byte(systemPassword)))
	// The controller expects the PEM body on a single line, with carriage returns around it.
	cert := "-----BEGIN CERTIFICATE-----\r" +
		base64.StdEncoding.EncodeToString(c.certificate.Certificate[0]) +
		"\r-----END CERTIFICATE-----"
	return c.do(ctx, http.MethodPost, c.registerURL, header, registration{
		Type:        "client",
		ID:          clientID,
		Name:        clientName,
		PrimaryRole: clientRole,
		Certificate: cert,
	}, nil)
}

// GenerateCertificate returns a new self-signed client certificate and its private key, as PEM.
func GenerateCertificate() (certPEM, keyPEM []byte, err error) {
	// The controller requires a 2048-bit RSA key.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return nil, nil, err
	}
	name := pkix.Name{CommonName: clientID}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject:      name,
		Issuer:       name,
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(certificateValidity),
		// Matches what "openssl req -x509" creates, as Bosch recommends.
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), nil
}
