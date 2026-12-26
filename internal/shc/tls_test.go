package shc

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// startController starts a TLS server with a certificate for id, issued by a
// new root CA, and returns its address and the fingerprint of that CA.
// configure, if not nil, can adjust the server's TLS settings.
func startController(t *testing.T, id string, configure func(*tls.Config)) (addr string, root fingerprint) {
	t.Helper()
	newKey := func() *ecdsa.PrivateKey {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	issue := func(template, parent *x509.Certificate, key, signer *ecdsa.PrivateKey) *x509.Certificate {
		template.SerialNumber = big.NewInt(1)
		template.NotBefore, template.NotAfter = time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
		der, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, signer)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return cert
	}
	caKey, leafKey := newKey(), newKey()
	caTemplate := &x509.Certificate{Subject: pkix.Name{CommonName: "root"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	ca := issue(caTemplate, caTemplate, caKey, caKey)
	leaf := issue(&x509.Certificate{
		Subject:     pkix.Name{CommonName: id},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, ca, leafKey, caKey)

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`[]`))
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{leaf.Raw, ca.Raw}, PrivateKey: leafKey}}}
	if configure != nil {
		configure(server.TLS)
	}
	server.StartTLS()
	t.Cleanup(server.Close)
	return server.Listener.Addr().String(), sha256.Sum256(ca.Raw)
}

func TestIdentify(t *testing.T) {
	addr, root := startController(t, "controller-1", nil)
	id, err := identify(t.Context(), addr, root)
	if err != nil || id != "controller-1" {
		t.Errorf("got %q, %v", id, err)
	}
	if _, err := identify(t.Context(), addr, boschRootFingerprint); err == nil {
		t.Error("a certificate from another CA was accepted")
	}
}

func TestClientChecksControllerID(t *testing.T) {
	addr, root := startController(t, "controller-1", nil)
	get := func(id string) error {
		client := &Client{
			http:   newHTTPClient(root, id, tls.Certificate{}),
			apiURL: "https://" + addr,
		}
		_, err := client.Devices(t.Context())
		return err
	}
	if err := get("controller-1"); err != nil {
		t.Errorf("right controller: %v", err)
	}
	if err := get("controller-2"); err == nil || !strings.Contains(err.Error(), "expected") {
		t.Errorf("wrong controller: got error %v", err)
	}
}

// A real controller announces only its registered clients as accepted issuers,
// and still expects an unregistered client to send its certificate.
func TestClientSendsUnannouncedCertificate(t *testing.T) {
	newCert := func() tls.Certificate {
		certPEM, keyPEM, err := GenerateCertificate(testClientID)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := tls.X509KeyPair(certPEM, keyPEM)
		if err != nil {
			t.Fatal(err)
		}
		return cert
	}
	registered := newCert().Leaf
	registered.RawSubject = []byte("\x30\x00") // differs from the subject of our certificate
	addr, root := startController(t, "controller-1", func(cfg *tls.Config) {
		cfg.MaxVersion = tls.VersionTLS12
		cfg.ClientAuth = tls.RequireAnyClientCert
		cfg.ClientCAs = x509.NewCertPool()
		cfg.ClientCAs.AddCert(registered)
	})
	client := &Client{http: newHTTPClient(root, "controller-1", newCert()), apiURL: "https://" + addr}
	if _, err := client.Devices(t.Context()); err != nil {
		t.Errorf("the certificate was not sent: %v", err)
	}
}

func TestRegisterWhenReadyWaitsForPairingMode(t *testing.T) {
	certPEM, keyPEM, err := GenerateCertificate(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	var attempts atomic.Int32
	pairingFrom := int32(3)
	addr, root := startController(t, "controller-1", func(cfg *tls.Config) {
		cfg.MaxVersion = tls.VersionTLS12
		cfg.ClientAuth = tls.RequireAnyClientCert
		cfg.VerifyPeerCertificate = func([][]byte, [][]*x509.Certificate) error {
			if attempts.Add(1) < pairingFrom {
				return errors.New("not in pairing mode")
			}
			return nil
		}
	})
	client := &Client{http: newHTTPClient(root, "controller-1", cert), registerURL: "https://" + addr, clientID: testClientID, certificate: cert}

	if err := client.Register(t.Context(), "secret"); !errors.Is(err, ErrNotInPairingMode) {
		t.Errorf("got error %v, want ErrNotInPairingMode", err)
	}
	if err := client.RegisterWhenReady(t.Context(), "secret", time.Millisecond); err != nil {
		t.Errorf("got error %v after pairing mode started", err)
	}

	pairingFrom = 1 << 30
	client.http.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := client.RegisterWhenReady(ctx, "secret", 10*time.Millisecond); err == nil {
		t.Error("expected an error when pairing mode never starts")
	}
}
