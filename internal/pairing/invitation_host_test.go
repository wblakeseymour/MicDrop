package pairing

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"strings"
	"testing"
)

func TestInvitationStoresCanonicalPrivateIPv4(t *testing.T) {
	m := testManager(t, &memoryStore{})
	for _, host := range []string{"192.168.1.2", "::ffff:192.168.1.2", "10.0.0.8", "172.16.4.5"} {
		inv, err := m.Open(host, 9844)
		if err != nil {
			t.Fatalf("Open(%q): %v", host, err)
		}
		want := net.ParseIP(host).String()
		if inv.Host != want {
			t.Fatalf("Open(%q) stored host %q, want canonical %q", host, inv.Host, want)
		}
		raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(inv.Link(), "micdrop://pair/v1/"))
		if err != nil {
			t.Fatal(err)
		}
		var decoded Invitation
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.Host != want || decoded.Port != 9844 {
			t.Fatalf("link payload %+v", decoded)
		}
	}
	for _, host := range []string{"192.168.001.2", "127.0.0.1", "8.8.8.8", "example.local", ""} {
		if _, err := m.Open(host, 9844); err == nil {
			t.Fatalf("Open(%q) accepted a host phones cannot use", host)
		}
	}
}
