package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maskarauder/MicDrop/internal/pairing"
	"github.com/maskarauder/MicDrop/internal/rendezvous"
)

func TestLANAddressPresentTracksAssignedIPv4(t *testing.T) {
	if !lanAddressPresent(net.ParseIP("127.0.0.1")) {
		t.Fatal("loopback IPv4 should be present")
	}
	if lanAddressPresent(net.ParseIP("192.168.222.71")) {
		t.Fatal("unused test address reported as present")
	}
	if lanAddressPresent(nil) || lanAddressPresent(net.ParseIP("::1")) {
		t.Fatal("non-IPv4 address reported as present")
	}
}

func TestRemoteInvitationMatchesPhoneURLContract(t *testing.T) {
	manager, err := pairing.New(&qrTestStore{}, strings.Repeat("a", 64), nil)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := manager.Open("192.168.255.255", 65535)
	if err != nil {
		t.Fatal(err)
	}
	cfg := rendezvous.RemoteConfig{
		Version:     1,
		URL:         "https://relay.example.test:8443/",
		HostToken:   rendezvous.NewToken(),
		ClientToken: rendezvous.NewToken(),
		ForceRelay:  true,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	link := cfg.Invitation(inv.Link())
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(link, "micdrop://remote/v1/"))
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		URL        string `json:"url"`
		Token      string `json:"token"`
		Connection string `json:"connection"`
		ForceRelay bool   `json:"force_relay"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.URL != cfg.URL || payload.Token != cfg.ClientToken || payload.Connection != inv.Link() || !payload.ForceRelay {
		t.Fatalf("wrapped payload %+v", payload)
	}
	if strings.Contains(string(raw), cfg.HostToken) {
		t.Fatal("host token leaked into the phone invitation")
	}
	rejected := cfg
	for _, endpoint := range []string{
		"HTTPS://relay.example.test",
		"https://relay.example.test#",
		"https://example.123",
		"https://192.168.001.1",
		"https://127.1",
	} {
		rejected.URL = endpoint
		if rejected.Validate() == nil {
			t.Fatalf("accepted phone-unparseable remote URL %s", endpoint)
		}
		if wrapped := rejected.Invitation(inv.Link()); wrapped == "" {
			t.Fatal("invitation helper returned empty link")
		}
	}
	if _, _, err := pairingQR(link); err != nil {
		t.Fatalf("remote invitation QR: %v", err)
	}
}

func TestLANHostStopsAndRetiresInvitationWhenAddressDisappears(t *testing.T) {
	if !streamingSupported() {
		t.Skip("streaming host is not built for this platform")
	}
	alias := "192.168.222.71"
	if lanAddressPresent(net.ParseIP(alias)) {
		t.Skip("test address already assigned")
	}
	if err := addLoopbackAlias(alias); err != nil {
		t.Skip("cannot assign a temporary LAN address: " + err.Error())
	}
	t.Cleanup(func() { _ = removeLoopbackAlias(alias) })

	port := freeTCPPort(t, alias)
	directory := t.TempDir()
	if err := os.Chmod(directory, 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stdout, stderr lockedBuffer
	done := make(chan int, 1)
	go func() {
		done <- runStream(ctx, []string{
			"--paired", "--pair", "--no-discovery", "--no-log",
			"--host", alias, "--port", port, "--state-dir", directory,
		}, &stdout, &stderr)
	}()

	deadline := time.Now().Add(8 * time.Second)
	for !strings.Contains(stdout.String(), "micdrop://pair/v1/") && time.Now().Before(deadline) {
		select {
		case code := <-done:
			t.Fatalf("host exited before invitation: code=%d stderr=%s", code, stderr.String())
		default:
			time.Sleep(20 * time.Millisecond)
		}
	}
	if !strings.Contains(stdout.String(), "micdrop://pair/v1/") {
		cancel()
		t.Fatalf("invitation missing: stdout=%s stderr=%s", stdout.String(), stderr.String())
	}

	if err := removeLoopbackAlias(alias); err != nil {
		cancel()
		t.Fatal(err)
	}
	select {
	case code := <-done:
		if code == 0 {
			t.Fatal("host kept a successful exit after its LAN address disappeared")
		}
		if !strings.Contains(stderr.String(), "LAN address is no longer available") {
			t.Fatalf("missing address-loss error: %s", stderr.String())
		}
	case <-time.After(8 * time.Second):
		cancel()
		t.Fatal("host kept running with a stale pairing invitation after the LAN address disappeared")
	}
}

type lockedBuffer struct {
	mu sync.Mutex
	bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.String()
}

func freeTCPPort(t *testing.T, host string) string {
	t.Helper()
	ln, err := net.Listen("tcp4", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func addLoopbackAlias(ip string) error {
	switch runtime.GOOS {
	case "darwin":
		if err := exec.Command("ifconfig", "lo0", "alias", ip, "netmask", "255.255.255.255").Run(); err == nil {
			return nil
		}
		return exec.Command("sudo", "-n", "ifconfig", "lo0", "alias", ip, "netmask", "255.255.255.255").Run()
	case "linux":
		if err := exec.Command("ip", "addr", "add", ip+"/32", "dev", "lo").Run(); err == nil {
			return nil
		}
		return exec.Command("sudo", "-n", "ip", "addr", "add", ip+"/32", "dev", "lo").Run()
	default:
		return os.ErrPermission
	}
}

func removeLoopbackAlias(ip string) error {
	switch runtime.GOOS {
	case "darwin":
		if err := exec.Command("ifconfig", "lo0", "-alias", ip).Run(); err == nil {
			return nil
		}
		return exec.Command("sudo", "-n", "ifconfig", "lo0", "-alias", ip).Run()
	case "linux":
		if err := exec.Command("ip", "addr", "del", ip+"/32", "dev", "lo").Run(); err == nil {
			return nil
		}
		return exec.Command("sudo", "-n", "ip", "addr", "del", ip+"/32", "dev", "lo").Run()
	default:
		return os.ErrPermission
	}
}
