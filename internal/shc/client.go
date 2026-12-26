// Package shc is a client for the local REST API of the Bosch Smart Home Controller.
//
// It knows about HTTP, TLS and the wire format, and nothing about what the
// data is used for.
package shc

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	apiVersion     = "3.2"
	apiPort        = "8444"
	registerPort   = "8443"
	publicPort     = "8446"
	requestTimeout = 15 * time.Second
	maxResponse    = 10 << 20
)

// Config says which controller to talk to, and as whom.
type Config struct {
	// Host is the controller's IP address or host name.
	Host string
	// ControllerID is the ID the controller must prove with its certificate. See Identify.
	ControllerID string
	// ClientID identifies this client when registering. Only Register needs it. See NewClientID.
	ClientID string
	// Certificate identifies this client. The controller only accepts it once registered.
	Certificate tls.Certificate
}

// Client calls the local API of one controller.
type Client struct {
	http        *http.Client
	apiURL      string
	registerURL string
	clientID    string
	certificate tls.Certificate
}

// New returns a client for the controller described by cfg. It does not connect yet.
func New(cfg Config) (*Client, error) {
	if cfg.Host == "" || cfg.ControllerID == "" {
		return nil, errors.New("host and controller ID are required")
	}
	if len(cfg.Certificate.Certificate) == 0 {
		return nil, errors.New("client certificate is required")
	}
	return &Client{
		http:        newHTTPClient(boschRootFingerprint, cfg.ControllerID, cfg.Certificate),
		apiURL:      "https://" + net.JoinHostPort(cfg.Host, apiPort) + "/smarthome",
		registerURL: "https://" + net.JoinHostPort(cfg.Host, registerPort) + "/smarthome/clients",
		clientID:    cfg.ClientID,
		certificate: cfg.Certificate,
	}, nil
}

func newHTTPClient(root fingerprint, controllerID string, cert tls.Certificate) *http.Client {
	tlsConfig := newTLSConfig(root, controllerID)
	// Controllers announce only already registered clients as accepted issuers.
	// With tls.Config.Certificates, Go would therefore send no certificate at
	// all when registering a new client, so always send ours.
	tlsConfig.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		return &cert, nil
	}
	return &http.Client{
		Timeout:   requestTimeout,
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
	}
}

// Devices returns all devices paired with the controller.
func (c *Client) Devices(ctx context.Context) ([]Device, error) {
	var devices []Device
	err := c.do(ctx, http.MethodGet, c.apiURL+"/devices", nil, nil, &devices)
	return devices, err
}

// Rooms returns all rooms.
func (c *Client) Rooms(ctx context.Context) ([]Room, error) {
	var rooms []Room
	err := c.do(ctx, http.MethodGet, c.apiURL+"/rooms", nil, nil, &rooms)
	return rooms, err
}

// PowerSwitch returns the state of a device's power switch.
func (c *Client) PowerSwitch(ctx context.Context, deviceID string) (SwitchState, error) {
	var state powerSwitchState
	err := c.do(ctx, http.MethodGet, c.powerSwitchURL(deviceID), nil, nil, &state)
	return state.SwitchState, err
}

// SetPowerSwitch asks the controller to switch a device. The controller
// accepts the request before the device has actually switched.
func (c *Client) SetPowerSwitch(ctx context.Context, deviceID string, state SwitchState) error {
	body := powerSwitchState{Type: "powerSwitchState", SwitchState: state}
	return c.do(ctx, http.MethodPut, c.powerSwitchURL(deviceID), nil, body, nil)
}

func (c *Client) powerSwitchURL(deviceID string) string {
	return c.apiURL + "/devices/" + url.PathEscape(deviceID) + "/services/" + ServicePowerSwitch + "/state"
}

// do sends in as JSON, if set, and decodes the response into out, if set.
func (c *Client) do(ctx context.Context, method, url string, header http.Header, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	if header != nil {
		req.Header = header.Clone()
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("api-version", apiVersion)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return newAPIError(resp.StatusCode, data)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}
