//go:build windows

package updater

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// SCRATCH, not for upstream: run the updater's real trust checks against the
// published release files on a clean Windows machine. Never logs the signer
// subject itself, only a short hash of it.
func TestZZRealReleaseArtifacts(t *testing.T) {
	dir := t.TempDir()
	client := &http.Client{Timeout: 3 * time.Minute}
	fetch := func(tag, name, wantSHA string) string {
		t.Helper()
		resp, err := client.Get("https://github.com/maskarauder/MicDrop/releases/download/" + tag + "/" + name)
		if err != nil {
			t.Fatalf("download %s: %v", name, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("download %s: HTTP %d", name, resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		sum := sha256.Sum256(data)
		got := hex.EncodeToString(sum[:])
		if wantSHA != "" && got != wantSHA {
			t.Fatalf("%s: SHA-256 %s, want %s", name, got, wantSHA)
		}
		path := filepath.Join(dir, tag+"-"+name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("SCRATCH downloaded %s %s: %d bytes, sha256 %s", tag, name, len(data), got[:16])
		return path
	}
	setup012 := fetch("v0.1.2", "MicDrop-0.1.2-windows-x64-setup.exe", "c30e9995978b2b0f96c4c38dde50c1ec3615073591bff5ae33faab9f4b2a8163")
	zip012 := fetch("v0.1.2", "MicDrop-0.1.2-windows-x64-portable.zip", "57819b49b081c7a98ab6b2662f4404bc04d5074e13e124e9ba417fb05e094bfc")
	setup010 := fetch("v0.1.0", "MicDrop-0.1.0-windows-x64-setup.exe", "")

	archive, err := zip.OpenReader(zip012)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	exe012 := filepath.Join(dir, "MicDrop.exe")
	found := false
	for _, f := range archive.File {
		if filepath.Base(f.Name) == "MicDrop.exe" {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(io.LimitReader(r, 64<<20))
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(exe012, data, 0o700); err != nil {
				t.Fatal(err)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("MicDrop.exe not in the portable zip")
	}

	subjects := map[string][]byte{}
	for _, c := range []struct{ name, path string }{
		{"MicDrop.exe 0.1.2", exe012}, {"setup 0.1.2", setup012}, {"setup 0.1.0", setup010},
	} {
		for _, revocation := range []bool{false, true} {
			start := time.Now()
			subject, err := verifyAuthenticode(c.path, revocation)
			if err != nil {
				t.Errorf("SCRATCH %s (revocation=%v): %v", c.name, revocation, err)
				continue
			}
			sum := sha256.Sum256(subject)
			t.Logf("SCRATCH %s (revocation=%v): trusted in %s, subject %d bytes, hash %s", c.name, revocation, time.Since(start).Round(time.Millisecond), len(subject), hex.EncodeToString(sum[:])[:16])
			if revocation {
				subjects[c.name] = subject
			}
		}
	}
	t.Logf("SCRATCH CanInstallExecutable(MicDrop.exe 0.1.2 outside an install folder) = %v", CanInstallExecutable(exe012))
	if a, b := subjects["MicDrop.exe 0.1.2"], subjects["setup 0.1.2"]; a == nil || !bytes.Equal(a, b) {
		t.Errorf("SCRATCH the 0.1.2 app and the 0.1.2 setup do not share a signer subject")
	}
	if a, b := subjects["MicDrop.exe 0.1.2"], subjects["setup 0.1.0"]; a == nil || !bytes.Equal(a, b) {
		t.Errorf("SCRATCH the 0.1.2 app and the 0.1.0 setup do not share a signer subject")
	}
}
