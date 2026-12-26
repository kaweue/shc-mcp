package shc

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"strings"
	"time"
)

// Bosch's terms require the "oss_" and "OSS " prefixes and the restricted role.
const (
	clientIDPrefix   = "oss_"
	clientNamePrefix = "OSS "
	projectName      = "shc_mcp"
	clientRole       = "ROLE_RESTRICTED_CLIENT"

	certificateValidity = 10 * 365 * 24 * time.Hour
)

// ErrNotInPairingMode means that the controller does not accept new clients right now.
var ErrNotInPairingMode = errors.New("controller is not in pairing mode")

// ErrWrongPassword means that the controller rejected the system password.
var ErrWrongPassword = errors.New("controller rejected the system password")

type registration struct {
	Type        string `json:"@type"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	PrimaryRole string `json:"primaryRole"`
	Certificate string `json:"certificate"`
}

// NewClientID returns a new ID, so that several computers can register with the same controller.
func NewClientID() string {
	suffix := make([]byte, 4)
	rand.Read(suffix) // never fails
	return fmt.Sprintf("%s%s_%x", clientIDPrefix, projectName, suffix)
}

// Register makes the controller accept this client's certificate. The
// controller must be in pairing mode, which its front button starts, or else
// Register returns ErrNotInPairingMode without having sent the password.
func (c *Client) Register(ctx context.Context, systemPassword string) error {
	if c.clientID == "" {
		return errors.New("client ID is required")
	}
	header := http.Header{}
	header.Set("Systempassword", base64.StdEncoding.EncodeToString([]byte(systemPassword)))
	// The controller expects the PEM body on a single line, with carriage returns around it.
	cert := "-----BEGIN CERTIFICATE-----\r" +
		base64.StdEncoding.EncodeToString(c.certificate.Certificate[0]) +
		"\r-----END CERTIFICATE-----"
	err := c.do(ctx, http.MethodPost, c.registerURL, header, registration{
		Type:        "client",
		ID:          c.clientID,
		Name:        clientNamePrefix + strings.TrimPrefix(c.clientID, clientIDPrefix),
		PrimaryRole: clientRole,
		Certificate: cert,
	}, nil)
	// Outside pairing mode, the controller aborts the TLS handshake with an alert.
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "remote error" {
		return fmt.Errorf("%w: %w", ErrNotInPairingMode, err)
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("%w: %w", ErrWrongPassword, err)
	}
	return err
}

// RegisterWhenReady calls Register at the given interval until the controller
// is in pairing mode or ctx is done.
func (c *Client) RegisterWhenReady(ctx context.Context, systemPassword string, interval time.Duration) error {
	for {
		err := c.Register(ctx, systemPassword)
		if !errors.Is(err, ErrNotInPairingMode) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(interval):
		}
	}
}

// GenerateCertificate returns a new self-signed certificate for the client and its private key, as PEM.
func GenerateCertificate(clientID string) (certPEM, keyPEM []byte, err error) {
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
