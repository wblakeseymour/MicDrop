// Package discovery publishes address hints, never pairing credentials or trust.
package discovery

import (
	"errors"
	"net"
	"regexp"
	"strings"
	"sync"

	zeroconf "github.com/libp2p/zeroconf/v2"
	"golang.org/x/net/ipv4"
)

const ServiceType = "_micdrop._tcp"

// ErrAdapterMismatch means the listener's IP is missing, shared, or no longer
// on the selected adapter. A QR code cannot disambiguate an IP address either.
var ErrAdapterMismatch = errors.New("listening address does not have a unique matching adapter")

type Record struct {
	Instance string
	Hostname string
	Address  string
	Port     int
	TXT      []string
}

// RecordFor publishes only the endpoint, versions, and public host-key hint.
func RecordFor(ip net.IP, port int, key string) (Record, error) {
	if ip.To4() == nil || !ip.IsPrivate() || port < 1 || port > 65535 || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(key) {
		return Record{}, errors.New("invalid discovery endpoint or public identity")
	}
	name := "MicDrop-" + key[:12]
	return Record{Instance: name, Hostname: strings.ToLower(name) + ".local.", Address: ip.String(), Port: port,
		TXT: []string{"v=1", "p=3", "id=" + key}}, nil
}

// MatchInterface requires one active owner of ip. The desktop also specifies
// the adapter name. The CLI only has --host and passes an empty name.
func MatchInterface(ip net.IP, selected string, interfaces []net.Interface, addresses func(net.Interface) ([]net.Addr, error)) (net.Interface, error) {
	if ip.To4() == nil || !ip.IsPrivate() {
		return net.Interface{}, ErrAdapterMismatch
	}
	var owner *net.Interface
	for i := range interfaces {
		iface := &interfaces[i]
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := addresses(*iface)
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			candidate, _, err := net.ParseCIDR(addr.String())
			if err != nil || !candidate.Equal(ip) {
				continue
			}
			// TCP binds by IP, and Windows IPv4 multicast can select an
			// interface by address too. Count even non-multicast owners.
			if owner != nil && (owner.Index != iface.Index || owner.Name != iface.Name) {
				return net.Interface{}, ErrAdapterMismatch
			}
			owner = iface
			break
		}
	}
	if owner == nil || (selected != "" && owner.Name != selected) {
		return net.Interface{}, ErrAdapterMismatch
	}
	if owner.Flags&net.FlagMulticast == 0 {
		return net.Interface{}, errors.New("listening adapter does not support multicast")
	}
	return *owner, nil
}

type Advertisement struct {
	mu       sync.Mutex
	shutdown func()
	Name     string
	ip       net.IP
	selected string
}

func Start(ip net.IP, port int, key, selected string) (*Advertisement, error) {
	record, err := RecordFor(ip, port, key)
	if err != nil {
		return nil, err
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	iface, err := MatchInterface(ip, selected, interfaces, func(i net.Interface) ([]net.Addr, error) { return i.Addrs() })
	if err != nil {
		return nil, err
	}
	// zeroconf.RegisterProxy can bind UDP 5353 even when later multicast writes
	// fail. Those writes ignore send errors, so Start would otherwise report a
	// live advertisement that phones never see.
	if err := probeMulticastSend(iface); err != nil {
		return nil, err
	}
	server, err := zeroconf.RegisterProxy(record.Instance, ServiceType, "local", record.Port,
		record.Hostname, []string{record.Address}, record.TXT, []net.Interface{iface}, zeroconf.TTL(120))
	if err != nil {
		return nil, err
	}
	return &Advertisement{
		shutdown: server.Shutdown,
		Name:     record.Instance,
		ip:       append(net.IP(nil), ip.To4()...),
		selected: selected,
	}, nil
}

func (a *Advertisement) Close() {
	if a == nil {
		return
	}
	a.mu.Lock()
	shutdown := a.shutdown
	a.shutdown = nil
	a.mu.Unlock()
	if shutdown != nil {
		shutdown() // Sends goodbye records and waits for the responder to stop.
	}
}

// Refresh withdraws the advertisement when the listening address is gone,
// shared, or no longer on the selected adapter. The HTTPS listener still needs
// a restart with the new address; this only stops phones from seeing a stale hint.
func (a *Advertisement) Refresh() {
	if a == nil {
		return
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return
	}
	a.refresh(interfaces, func(i net.Interface) ([]net.Addr, error) { return i.Addrs() })
}

func (a *Advertisement) refresh(interfaces []net.Interface, addresses func(net.Interface) ([]net.Addr, error)) {
	a.mu.Lock()
	live := a.shutdown != nil
	ip, selected := a.ip, a.selected
	a.mu.Unlock()
	if !live {
		return
	}
	if _, err := MatchInterface(ip, selected, interfaces, addresses); err != nil {
		a.Close()
	}
}

// ErrMulticastUnavailable means the selected adapter cannot emit mDNS packets.
var ErrMulticastUnavailable = errors.New("listening adapter cannot send multicast discovery packets")

func probeMulticastSend(iface net.Interface) error {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return ErrMulticastUnavailable
	}
	defer conn.Close()
	packet := ipv4.NewPacketConn(conn)
	if err := packet.SetMulticastInterface(&iface); err != nil {
		return ErrMulticastUnavailable
	}
	if err := packet.SetMulticastTTL(255); err != nil {
		return ErrMulticastUnavailable
	}
	// One empty datagram is enough to surface "no route to host" and similar
	// Local Network or firewall denials before the host claims discovery is on.
	if _, err := packet.WriteTo([]byte{0}, nil, &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}); err != nil {
		return ErrMulticastUnavailable
	}
	return nil
}
