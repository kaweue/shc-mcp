// Package config stores the controller's address and this client's identity on disk.
package config

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	configFile = "config.json"
	certFile   = "client-cert.pem"
	keyFile    = "client-key.pem"
)

// ErrNotConfigured means that no controller has been set up yet.
var ErrNotConfigured = errors.New("no controller configured, run the pair command with --host first")

// Config is the content of config.json.
type Config struct {
	Host         string `json:"host"`
	ControllerID string `json:"controllerId"`
	// ClientID is the ID this computer registers with.
	ClientID string `json:"clientId"`
}

// Dir is a configuration directory.
type Dir string

// DefaultDir returns ~/.config/shc-mcp.
func DefaultDir() (Dir, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return Dir(filepath.Join(home, ".config", "shc-mcp")), nil
}

// Load reads the configuration. It returns ErrNotConfigured if there is none.
func (d Dir) Load() (Config, error) {
	data, err := os.ReadFile(d.path(configFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, ErrNotConfigured
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing %s: %w", d.path(configFile), err)
	}
	return cfg, nil
}

// Save writes the configuration.
func (d Dir) Save(cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := d.create(); err != nil {
		return err
	}
	return os.WriteFile(d.path(configFile), append(data, '\n'), 0o600)
}

// Certificate reads the client certificate and its private key.
func (d Dir) Certificate() (tls.Certificate, error) {
	cert, err := tls.LoadX509KeyPair(d.path(certFile), d.path(keyFile))
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("loading client certificate: %w", err)
	}
	return cert, nil
}

// EnsureCertificate is like Certificate, but first stores a certificate from
// generate if there is none. It never replaces existing files.
func (d Dir) EnsureCertificate(generate func() (certPEM, keyPEM []byte, err error)) (tls.Certificate, error) {
	if d.missing(certFile) && d.missing(keyFile) {
		certPEM, keyPEM, err := generate()
		if err != nil {
			return tls.Certificate{}, fmt.Errorf("generating client certificate: %w", err)
		}
		if err := d.create(); err != nil {
			return tls.Certificate{}, err
		}
		if err := d.writeNew(keyFile, keyPEM); err != nil {
			return tls.Certificate{}, err
		}
		if err := d.writeNew(certFile, certPEM); err != nil {
			return tls.Certificate{}, err
		}
	}
	return d.Certificate()
}

func (d Dir) path(name string) string { return filepath.Join(string(d), name) }

func (d Dir) create() error { return os.MkdirAll(string(d), 0o700) }

func (d Dir) missing(name string) bool {
	_, err := os.Stat(d.path(name))
	return errors.Is(err, fs.ErrNotExist)
}

func (d Dir) writeNew(name string, data []byte) error {
	f, err := os.OpenFile(d.path(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}
