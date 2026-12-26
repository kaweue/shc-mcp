package shc

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testClientID = "oss_test"

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Client{http: server.Client(), apiURL: server.URL, registerURL: server.URL + "/clients", clientID: testClientID}
}

func TestDevicesDecodesResponse(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices" || r.Header.Get("api-version") != apiVersion {
			t.Errorf("got path %q, api-version %q", r.URL.Path, r.Header.Get("api-version"))
		}
		w.Write([]byte(`[{"@type":"device","id":"d1","name":"Lamp","deviceModel":"PSM","roomId":"r1","status":"AVAILABLE","deviceServiceIds":["PowerSwitch"]}]`))
	})
	devices, err := client.Devices(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].Model != "PSM" || devices[0].RoomID != "r1" || devices[0].ServiceIDs[0] != ServicePowerSwitch {
		t.Errorf("got %+v", devices)
	}
}

func TestSetPowerSwitchRequest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// IDs of child devices contain "#", which must not end the path.
		if want := "/devices/hdm:1%232/services/PowerSwitch/state"; r.Method != http.MethodPut || r.URL.EscapedPath() != want {
			t.Errorf("got %s %s, want PUT %s", r.Method, r.URL.EscapedPath(), want)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["@type"] != "powerSwitchState" || body["switchState"] != "ON" {
			t.Errorf("got body %v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	if err := client.SetPowerSwitch(t.Context(), "hdm:1#2", On); err != nil {
		t.Fatal(err)
	}
}

func TestErrorResponse(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"errorCode":"ENTITY_NOT_FOUND","statusCode":404}`))
	})
	_, err := client.PowerSwitch(t.Context(), "missing")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 || apiErr.Code != "ENTITY_NOT_FOUND" {
		t.Errorf("got error %v", err)
	}
}

func TestRegisterRequest(t *testing.T) {
	certPEM, keyPEM, err := GenerateCertificate(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Systempassword"), base64.StdEncoding.EncodeToString([]byte("sécret")); got != want {
			t.Errorf("got password header %q, want %q", got, want)
		}
		var got registration
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		if got.Type != "client" || got.ID != testClientID || got.Name != "OSS test" || got.PrimaryRole != "ROLE_RESTRICTED_CLIENT" {
			t.Errorf("got %+v", got)
		}
		w.WriteHeader(http.StatusCreated)
	})
	client.certificate = cert
	if err := client.Register(t.Context(), "sécret"); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateCertificate(t *testing.T) {
	certPEM, _, err := GenerateCertificate(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		t.Errorf("not self-signed: %v", err)
	}
}

func TestRegisterWrongPassword(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	client.certificate = tls.Certificate{Certificate: [][]byte{[]byte("certificate")}}
	if err := client.RegisterWhenReady(t.Context(), "wrong", 0); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("got error %v, want ErrWrongPassword", err)
	}
}

func TestNewClientID(t *testing.T) {
	first, second := NewClientID(), NewClientID()
	if !strings.HasPrefix(first, "oss_shc_mcp_") {
		t.Errorf("got %q, Bosch requires the oss_ prefix and the project name", first)
	}
	if first == second {
		t.Error("IDs must be unique")
	}
}
