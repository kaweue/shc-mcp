package shc

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
)

type fingerprint [sha256.Size]byte

// boschRootFingerprint is the SHA-256 fingerprint of "Smart Home Controller
// Productive Root CA", valid until August 2035. Controllers send this
// certificate as part of their chain, so pinning the fingerprint is enough.
var boschRootFingerprint = fingerprint{
	0xca, 0xd7, 0x47, 0xfb, 0x48, 0x25, 0xbd, 0x5b, 0x7e, 0xda, 0xe5, 0x65, 0x86, 0xc9, 0x81, 0xb7,
	0x56, 0x3b, 0x30, 0xf7, 0xfe, 0xeb, 0x12, 0x73, 0xc0, 0xe5, 0x52, 0xfe, 0x8b, 0xc1, 0xe3, 0x35,
}

// Identify connects to host, checks that it is a genuine controller and returns its ID.
func Identify(ctx context.Context, host string) (string, error) {
	return identify(ctx, net.JoinHostPort(host, publicPort), boschRootFingerprint)
}

func identify(ctx context.Context, addr string, root fingerprint) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	dialer := tls.Dialer{Config: newTLSConfig(root, "")}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	return conn.(*tls.Conn).ConnectionState().PeerCertificates[0].Subject.CommonName, nil
}

// newTLSConfig trusts controllers whose certificate chain ends in root. If
// controllerID is set, it trusts only that controller.
func newTLSConfig(root fingerprint, controllerID string) *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		// Controller certificates name the controller's ID, not its address, so
		// the standard host name check always fails. VerifyConnection replaces it.
		InsecureSkipVerify: true,
		VerifyConnection: func(state tls.ConnectionState) error {
			id, err := verifyChain(state.PeerCertificates, root)
			if err != nil {
				return err
			}
			if controllerID != "" && id != controllerID {
				return fmt.Errorf("connected to controller %q, expected %q", id, controllerID)
			}
			return nil
		},
	}
}

// verifyChain checks the chain and returns the controller ID it proves.
func verifyChain(chain []*x509.Certificate, root fingerprint) (string, error) {
	if len(chain) == 0 {
		return "", errors.New("controller sent no certificate")
	}
	roots, intermediates := x509.NewCertPool(), x509.NewCertPool()
	for _, cert := range chain[1:] {
		if sha256.Sum256(cert.Raw) == root {
			roots.AddCert(cert)
		} else {
			intermediates.AddCert(cert)
		}
	}
	opts := x509.VerifyOptions{Roots: roots, Intermediates: intermediates}
	if _, err := chain[0].Verify(opts); err != nil {
		return "", fmt.Errorf("not a trusted Bosch Smart Home Controller: %w", err)
	}
	id := chain[0].Subject.CommonName
	if id == "" {
		return "", errors.New("controller certificate has no ID")
	}
	return id, nil
}
