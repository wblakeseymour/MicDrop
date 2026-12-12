//go:build windows

package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// SCRATCH, not for upstream: rehearse the 0.1.2 in-app update with the
// published 0.1.2 files on a clean Windows machine. It installs the real
// 0.1.2 for the runner account, then walks DownloadAndInstall's steps with the
// installed MicDrop.exe standing in for the running one. The signer subject is
// never logged, only a short hash of it.
func TestZZRehearseInAppUpdate(t *testing.T) {
	var report []string
	note := func(format string, args ...any) {
		line := fmt.Sprintf(format, args...)
		report = append(report, line)
		t.Log("SCRATCH " + line)
	}
	short := func(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:])[:16] }
	ctx := context.Background()

	c := NewClient(t.TempDir())
	c.CurrentVersion = "0.1.1"
	c.GOOS, c.GOARCH = "windows", "amd64"
	start := time.Now()
	rel, err := c.Check(ctx, true)
	if err != nil || rel == nil {
		t.Fatalf("SCRATCH live check: rel=%v err=%v", rel, err)
	}
	note("check as 0.1.1 found %s: asset %s, %d bytes, sha256 %s..., page %s (%s)", rel.Version, rel.AssetName, rel.AssetBytes, rel.AssetSHA256[:16], rel.PageURL, time.Since(start).Round(time.Millisecond))

	start = time.Now()
	installer, err := c.DownloadAndVerifyInstaller(ctx, *rel, func(s string) { note("progress: %s", s) })
	if err != nil {
		t.Fatalf("SCRATCH DownloadAndVerifyInstaller: %v", err)
	}
	info, err := os.Stat(installer)
	if err != nil {
		t.Fatal(err)
	}
	note("downloaded and verified %s (%d bytes) in %s under the client's updates folder: %v", filepath.Base(installer), info.Size(), time.Since(start).Round(time.Millisecond), strings.HasSuffix(filepath.Dir(installer), `\updates`))

	// Install the real release silently, as a user's earlier install would have left it.
	setupLog := filepath.Join(t.TempDir(), "setup.log")
	start = time.Now()
	install := exec.Command(installer, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-", "/LOG="+setupLog)
	done := make(chan error, 1)
	if err := install.Start(); err != nil {
		t.Fatalf("SCRATCH start silent install: %v", err)
	}
	go func() { done <- install.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			tail, _ := os.ReadFile(setupLog)
			if len(tail) > 3000 {
				tail = tail[len(tail)-3000:]
			}
			t.Fatalf("SCRATCH silent install failed: %v\n%s", err, tail)
		}
	case <-time.After(3 * time.Minute):
		_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprint(install.Process.Pid)).Run()
		t.Fatal("SCRATCH silent install timed out")
	}
	note("silent install of the real 0.1.2 finished in %s", time.Since(start).Round(time.Millisecond))

	exe := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "MicDrop", "MicDrop.exe")
	if _, err := os.Stat(exe); err != nil {
		t.Fatalf("SCRATCH installed MicDrop.exe missing: %v", err)
	}
	note("installed copy: markers=%v CanInstallExecutable(offline)=%v", hasInstallMarkers(exe), CanInstallExecutable(exe))

	start = time.Now()
	expected, err := verifyAuthenticode(exe, true)
	if err != nil || len(expected) == 0 {
		t.Fatalf("SCRATCH installed MicDrop.exe with revocation: %v", err)
	}
	note("installed MicDrop.exe trusted with revocation in %s, subject hash %s", time.Since(start).Round(time.Millisecond), short(expected))

	lock, err := lockFileReadOnly(installer)
	if err != nil {
		t.Fatalf("SCRATCH lockFileReadOnly: %v", err)
	}
	start = time.Now()
	subject, err := verifyAuthenticode(installer, true)
	if err != nil {
		t.Fatalf("SCRATCH installer with revocation while locked: %v", err)
	}
	note("installer trusted with revocation while locked in %s, subject hash %s, same publisher=%v", time.Since(start).Round(time.Millisecond), short(subject), bytes.Equal(subject, expected))
	if !bytes.Equal(subject, expected) {
		t.Fatal("SCRATCH publisher mismatch between the installed app and the installer")
	}

	// Start the wizard exactly as DownloadAndInstall does, lock still held.
	wizard := exec.Command(installer)
	if err := wizard.Start(); err != nil {
		t.Fatalf("SCRATCH could not start the installer while holding the lock: %v", err)
	}
	pid := wizard.Process.Pid
	exited := make(chan error, 1)
	go func() { exited <- wizard.Wait() }()
	select {
	case err := <-exited:
		note("the wizard process exited within 5 s: %v", err)
	case <-time.After(5 * time.Second):
		note("the wizard is running 5 s after start (pid %d), started with the read lock held", pid)
	}
	out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq "+filepath.Base(installer), "/FO", "CSV", "/NH").Output()
	note("tasklist for the setup stub: %s", strings.TrimSpace(string(out)))
	out, _ = exec.Command("powershell", "-NoProfile", "-Command", "Get-CimInstance Win32_Process | Where-Object { $_.Name -like '*.tmp' -or $_.Name -like 'MicDrop*' } | ForEach-Object { $_.Name + ' pid=' + $_.ProcessId + ' parent=' + $_.ParentProcessId }").Output()
	note("setup-related processes: %s", strings.ReplaceAll(strings.TrimSpace(string(out)), "\r\n", "; "))
	_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprint(pid)).Run()
	_ = windows.CloseHandle(lock)

	// Leave the runner as it was.
	if unins := filepath.Join(filepath.Dir(exe), "unins000.exe"); true {
		err := exec.Command(unins, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART").Run()
		note("silent uninstall: %v", err)
	}
	t.Fatalf("SCRATCH REHEARSAL COMPLETE (deliberate failure so the log is shown):\n  %s", strings.Join(report, "\n  "))
}
