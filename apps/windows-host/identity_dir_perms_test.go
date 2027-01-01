package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/maskarauder/MicDrop/internal/identity"
)

func TestUnixIdentityDirectoryPermissionAdvice(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("Unix identity directory permissions")
	}
	directory := t.TempDir()
	if err := os.Chmod(directory, 0700); err != nil {
		t.Fatal(err)
	}
	if run([]string{"identity", "init", "--state-dir", directory}, io.Discard, io.Discard) != 0 {
		t.Fatal("setup identity")
	}
	if err := os.Chmod(directory, 0755); err != nil {
		t.Fatal(err)
	}

	assertPerms := func(args []string) {
		t.Helper()
		var stderr bytes.Buffer
		if code := run(args, io.Discard, &stderr); code != 1 {
			t.Fatalf("%q: code=%d stderr=%q", args, code, stderr.String())
		}
		got := stderr.String()
		if !strings.Contains(got, "accessible to other users") || !strings.Contains(got, "chmod 700") {
			t.Fatalf("%q: missing permission advice: %q", args, got)
		}
		if strings.Contains(got, directory) {
			t.Fatalf("%q: printed identity path: %q", args, got)
		}
	}
	assertNoPerms := func(args []string) {
		t.Helper()
		var stderr bytes.Buffer
		if code := run(args, io.Discard, &stderr); code != 1 {
			t.Fatalf("%q: code=%d stderr=%q", args, code, stderr.String())
		}
		if strings.Contains(stderr.String(), "chmod 700") {
			t.Fatalf("%q: chmod advice on a non-permission failure: %q", args, stderr.String())
		}
	}

	assertPerms([]string{"identity", "status", "--state-dir", directory})
	assertPerms([]string{"identity", "init", "--state-dir", directory})
	assertPerms([]string{"remote", "status", "--state-dir", directory})
	assertPerms([]string{"remote", "forget", "--state-dir", directory})
	assertPerms([]string{"stream", "--host", "192.168.1.2", "--paired", "--state-dir", directory, "--no-log"})

	if err := os.Chmod(directory, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "identity-link")
	if err := os.Symlink(directory, link); err != nil {
		t.Fatal(err)
	}
	assertNoPerms([]string{"identity", "status", "--state-dir", link})
	assertNoPerms([]string{"stream", "--host", "192.168.1.2", "--paired", "--state-dir", link, "--no-log"})
	assertNoPerms([]string{"remote", "status", "--state-dir", link})

	if err := os.Chmod(filepath.Join(directory, identity.Filename), 0644); err != nil {
		t.Fatal(err)
	}
	assertNoPerms([]string{"identity", "status", "--state-dir", directory})
}
