package discovery

import (
	"net"
	"strings"
	"testing"
	"time"

	zeroconf "github.com/libp2p/zeroconf/v2"
)

func TestZeroconfShutdownDoesNotHang(t *testing.T) {
	ip, iface, ok := firstPrivateLAN()
	if !ok {
		t.Skip("no unique private IPv4 adapter")
	}
	key := strings.Repeat("ab", 32)
	record, err := RecordFor(ip, 9844, key)
	if err != nil {
		t.Fatal(err)
	}
	server, err := zeroconf.RegisterProxy(record.Instance, ServiceType, "local", record.Port, record.Hostname, []string{record.Address}, record.TXT, []net.Interface{iface}, zeroconf.TTL(120))
	if err != nil {
		t.Skipf("register: %v", err)
	}
	done := make(chan struct{})
	go func() {
		server.Shutdown()
		server.Shutdown()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		t.Fatal("zeroconf Shutdown hung")
	}
}
