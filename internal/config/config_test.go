package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kaweue/shc-mcp/internal/shc"
)

func generate() (certPEM, keyPEM []byte, err error) { return shc.GenerateCertificate("oss_test") }

func TestSaveAndLoad(t *testing.T) {
	dir := Dir(filepath.Join(t.TempDir(), "new"))
	if _, err := dir.Load(); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("got error %v, want ErrNotConfigured", err)
	}
	want := Config{Host: "192.0.2.1", ControllerID: "id", ClientID: "client"}
	if err := dir.Save(want); err != nil {
		t.Fatal(err)
	}
	if got, err := dir.Load(); err != nil || got != want {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestEnsureCertificate(t *testing.T) {
	dir := Dir(filepath.Join(t.TempDir(), "new"))
	first, err := dir.EnsureCertificate(generate)
	if err != nil {
		t.Fatal(err)
	}
	second, err := dir.EnsureCertificate(generate)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Certificate[0], second.Certificate[0]) {
		t.Error("the existing certificate was replaced")
	}
	info, err := os.Stat(dir.path(keyFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("private key has mode %o, want 600", info.Mode().Perm())
	}
}

func TestEnsureCertificateKeepsLoneKey(t *testing.T) {
	dir := Dir(t.TempDir())
	if err := os.WriteFile(dir.path(keyFile), []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := dir.EnsureCertificate(generate); err == nil {
		t.Error("expected an error when only the key exists")
	}
	if data, _ := os.ReadFile(dir.path(keyFile)); string(data) != "key" {
		t.Error("the existing key was replaced")
	}
}
