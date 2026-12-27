// SPDX-License-Identifier: MPL-2.0
//go:build darwin || linux

package identity

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUnixIdentityStateRejectsWorldReadableFiles(t *testing.T) {
	useTempKeystore(t)
	s, err := NewStore(filepath.Join(t.TempDir(), "identity"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Ensure(); err != nil {
		t.Fatal(err)
	}
	identityPath := filepath.Join(s.directory, Filename)
	if err := os.Chmod(identityPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("world-readable host identity: %v", err)
	}
	if _, created, err := s.Ensure(); created || !errors.Is(err, ErrInvalid) {
		t.Fatalf("world-readable identity was replaced: created=%t err=%v", created, err)
	}
	if err := os.Chmod(identityPath, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); err != nil {
		t.Fatal("restored host identity failed", err)
	}

	grants, err := s.OpenPairing()
	if err != nil {
		t.Fatal(err)
	}
	defer grants.Close()
	if err := grants.Save([]byte(`{"devices":[]}`)); err != nil {
		t.Fatal(err)
	}
	grantPath := filepath.Join(s.directory, PairingFilename)
	if err := os.Chmod(grantPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := grants.Load(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("world-readable pairing grants: %v", err)
	}
	if err := os.Chmod(grantPath, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := grants.Load(); err != nil {
		t.Fatal("restored pairing grants failed", err)
	}

	if err := s.SaveRemote([]byte(`{"version":1}`)); err != nil {
		t.Fatal(err)
	}
	remotePath := filepath.Join(s.directory, RemoteFilename)
	if err := os.Chmod(remotePath, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadRemote(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("group-readable remote settings: %v", err)
	}
	if err := os.Chmod(remotePath, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadRemote(); err != nil {
		t.Fatal("restored remote settings failed", err)
	}
}

func TestUnixIdentityStateRejectsSymlinkReplacement(t *testing.T) {
	useTempKeystore(t)
	s, err := NewStore(filepath.Join(t.TempDir(), "identity"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Ensure(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.directory, Filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	decoy := filepath.Join(t.TempDir(), "decoy")
	if err := os.WriteFile(decoy, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(decoy, path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); err == nil {
		t.Fatal("symlink host identity was accepted")
	}
}
