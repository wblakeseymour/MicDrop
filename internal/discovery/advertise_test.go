package discovery

import (
	"errors"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRecordPublishesOnlyPublicAddressHints(t *testing.T) {
	key := strings.Repeat("ab", 32)
	got, err := RecordFor(net.ParseIP("192.168.1.20"), 9844, key)
	if err != nil {
		t.Fatal(err)
	}
	want := Record{Instance: "MicDrop-abababababab", Hostname: "micdrop-abababababab.local.",
		Address: "192.168.1.20", Port: 9844, TXT: []string{"v=1", "p=3", "id=" + key}}
	if !reflect.DeepEqual(got, want) || ServiceType != "_micdrop._tcp" {
		t.Fatalf("unexpected discovery wire contract: %+v", got)
	}
}

func TestRecordRejectsInvalidEndpointAndIdentity(t *testing.T) {
	key := strings.Repeat("a", 64)
	for _, address := range []string{"", "0.0.0.0", "127.0.0.1", "8.8.8.8", "169.254.1.2", "224.0.0.251", "fc00::1", "::1"} {
		if _, err := RecordFor(net.ParseIP(address), 9844, key); err == nil {
			t.Errorf("accepted invalid address %q", address)
		}
	}
	for _, port := range []int{-1, 0, 65536} {
		if _, err := RecordFor(net.ParseIP("10.0.0.20"), port, key); err == nil {
			t.Errorf("accepted port %d", port)
		}
	}
	for _, bad := range []string{"", key[:63], key + "a", strings.Repeat("A", 64), strings.Repeat("z", 64), key + "\n"} {
		if _, err := RecordFor(net.ParseIP("10.0.0.20"), 9844, bad); err == nil {
			t.Errorf("accepted invalid key %q", bad)
		}
	}
}

func TestInterfaceMustOwnTheExactListeningAddress(t *testing.T) {
	ip := net.ParseIP("192.168.1.20")
	flags := net.FlagUp | net.FlagMulticast
	interfaces := []net.Interface{
		{Index: 1, Name: "down", Flags: net.FlagMulticast},
		{Index: 2, Name: "loopback", Flags: flags | net.FlagLoopback},
		{Index: 3, Name: "no-multicast", Flags: net.FlagUp},
		{Index: 4, Name: "unreadable", Flags: flags},
		{Index: 5, Name: "other-private", Flags: flags},
		{Index: 6, Name: "selected", Flags: flags},
	}
	addresses := func(i net.Interface) ([]net.Addr, error) {
		if i.Index == 4 {
			return nil, errors.New("adapter disappeared")
		}
		if i.Index == 3 || i.Index == 5 {
			return []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.1.21"), Mask: net.CIDRMask(24, 32)}}, nil
		}
		return []net.Addr{&net.IPNet{IP: ip, Mask: net.CIDRMask(24, 32)}}, nil
	}
	for _, selected := range []string{"", "selected"} {
		got, err := MatchInterface(ip, selected, interfaces, addresses)
		if err != nil || got.Index != 6 {
			t.Fatalf("selected %+v: %v", got, err)
		}
		if _, err := MatchInterface(ip, selected, interfaces[:5], addresses); !errors.Is(err, ErrAdapterMismatch) {
			t.Fatal("fell back to an adapter that does not own the listening address")
		}
	}
	for _, selected := range []string{"renamed", "other-private", "down", "unreadable", "loopback", "*"} {
		if _, err := MatchInterface(ip, selected, interfaces, addresses); !errors.Is(err, ErrAdapterMismatch) {
			t.Errorf("fell back to another adapter when %q lost the address", selected)
		}
	}
	if _, err := MatchInterface(net.ParseIP("192.168.1.21"), "no-multicast", interfaces[:3], addresses); err == nil || errors.Is(err, ErrAdapterMismatch) {
		t.Fatalf("unique owner without multicast should allow manual setup, got %v", err)
	}
}

func TestCloseAbsentAdvertisement(t *testing.T) {
	var advertisement *Advertisement
	advertisement.Close() // Startup failure must not break host teardown.
	advertisement.Refresh()
	(&Advertisement{Name: "unstarted"}).Close()
}

func TestRefreshWithdrawsAdvertisementAfterAddressChange(t *testing.T) {
	closed := 0
	ad := &Advertisement{
		Name:     "MicDrop-abababababab",
		ip:       net.ParseIP("192.168.1.20").To4(),
		selected: "Wi-Fi",
		shutdown: func() { closed++ },
	}
	moved := []net.Interface{{Index: 1, Name: "Wi-Fi", Flags: net.FlagUp | net.FlagMulticast}}
	ad.refresh(moved, func(net.Interface) ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.1.21"), Mask: net.CIDRMask(24, 32)}}, nil
	})
	if closed != 1 || ad.shutdown != nil {
		t.Fatalf("stale advertisement after address change: closed=%d shutdown=%v", closed, ad.shutdown != nil)
	}
	ad.Close()
	ad.Refresh()
	if closed != 1 {
		t.Fatal("Close after withdraw ran shutdown twice")
	}

	kept := 0
	live := &Advertisement{
		Name:     "MicDrop-abababababab",
		ip:       net.ParseIP("192.168.1.20").To4(),
		selected: "Wi-Fi",
		shutdown: func() { kept++ },
	}
	live.refresh(moved, func(net.Interface) ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.1.20"), Mask: net.CIDRMask(24, 32)}}, nil
	})
	if kept != 0 || live.shutdown == nil {
		t.Fatal("withdrew an advertisement whose address was still on the selected adapter")
	}
}

func TestStartDoesNotClaimDiscoveryWhenMulticastSendFails(t *testing.T) {
	ip, iface, ok := firstPrivateLAN()
	if !ok {
		t.Skip("no unique private IPv4 adapter")
	}
	sendErr := probeMulticastSend(iface)
	ad, err := Start(ip, 9844, strings.Repeat("ab", 32), iface.Name)
	if sendErr != nil {
		if err == nil {
			ad.Close()
			t.Fatal("Start reported a live advertisement after multicast send failed")
		}
		if !errors.Is(err, ErrMulticastUnavailable) {
			t.Fatalf("Start error %v, want multicast unavailable", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("multicast send succeeded but Start failed: %v", err)
	}
	done := make(chan struct{})
	go func() {
		ad.Close()
		ad.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		t.Fatal("advertisement Close hung")
	}
}

func firstPrivateLAN() (net.IP, net.Interface, bool) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, net.Interface{}, false
	}
	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err != nil || ip.To4() == nil || !ip.IsPrivate() {
				continue
			}
			matched, err := MatchInterface(ip, iface.Name, interfaces, func(i net.Interface) ([]net.Addr, error) { return i.Addrs() })
			if err == nil {
				return ip, matched, true
			}
		}
	}
	return nil, net.Interface{}, false
}

func TestDiscoveryRefusesSharedLANAddress(t *testing.T) {
	ip := net.ParseIP("192.168.1.20")
	flags := net.FlagUp | net.FlagMulticast
	wifi := net.Interface{Index: 1, Name: "Wi-Fi", Flags: flags}
	vpn := net.Interface{Index: 2, Name: "VPN", Flags: flags}
	unicast := net.Interface{Index: 3, Name: "VM", Flags: net.FlagUp}
	addresses := func(net.Interface) ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: ip, Mask: net.CIDRMask(24, 32)}}, nil
	}
	for _, adapters := range [][]net.Interface{{wifi, vpn}, {vpn, wifi}, {wifi, unicast}, {unicast, wifi}} {
		for _, selected := range []string{"", adapters[0].Name, adapters[1].Name} {
			if got, err := MatchInterface(ip, selected, adapters, addresses); !errors.Is(err, ErrAdapterMismatch) {
				t.Errorf("selected %q with %s on both %q and %q, got %q, %v", selected, ip, adapters[0].Name, adapters[1].Name, got.Name, err)
			}
		}
	}
}

func TestDiscoveryCountsOwnersOfOnlyTheListeningIP(t *testing.T) {
	wifi := net.Interface{Index: 1, Name: "Wi-Fi", Flags: net.FlagUp | net.FlagMulticast}
	vpn := net.Interface{Index: 2, Name: "VPN", Flags: net.FlagUp | net.FlagMulticast}
	ip := net.ParseIP("192.168.1.20")
	addrs := func(i net.Interface) ([]net.Addr, error) {
		a := []net.Addr{&net.IPNet{IP: net.ParseIP("10.0.0.1"), Mask: net.CIDRMask(24, 32)}}
		if i.Index == wifi.Index {
			a = append(a, &net.IPNet{IP: ip, Mask: net.CIDRMask(24, 32)}, &net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)})
		}
		return a, nil
	}
	got, err := MatchInterface(ip, wifi.Name, []net.Interface{vpn, wifi}, addrs)
	if err != nil || got.Index != wifi.Index {
		t.Fatalf("unrelated overlap or repeated address suppressed valid discovery: %+v, %v", got, err)
	}
	for _, invalid := range []net.IP{nil, net.IPv4zero, net.IPv6unspecified} {
		if _, err := MatchInterface(invalid, "", []net.Interface{wifi}, func(net.Interface) ([]net.Addr, error) {
			return []net.Addr{&net.IPNet{IP: invalid, Mask: net.CIDRMask(0, 32)}}, nil
		}); !errors.Is(err, ErrAdapterMismatch) {
			t.Errorf("accepted wildcard %v", invalid)
		}
	}
}
