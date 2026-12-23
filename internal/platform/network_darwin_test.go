package platform

import (
	"maps"
	"net"
	"os"
	"reflect"
	"testing"

	"howett.net/plist"
)

// Exercise the actual macOS frameworks without requesting authorization or
// changing the runner's network settings.
func TestMacSystemConfig(t *testing.T) {
	sc, err := loadSystemConfig()
	if err != nil {
		t.Fatal(err)
	}
	name := sc.str(0, "Clash Moon 月亮猫", cfUTF8)
	if name == 0 {
		t.Fatal("CFStringCreateWithCString failed")
	}
	defer sc.release(name)
	if got := sc.text(name); got != "Clash Moon 月亮猫" {
		t.Fatalf("CFString round trip: %q", got)
	}
	if err := sc.visit(0, false, func(_ map[string]macService) (bool, error) {
		return false, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMacProxyRecovery(t *testing.T) {
	state := macProxyState{
		Before: map[string]proxyDict{"wifi": {"HTTPEnable": uint64(0), "ExceptionsList": []any{"local"}}},
		After: proxyDict{"HTTPEnable": uint64(1), "HTTPProxy": "127.0.0.1", "HTTPPort": uint64(7890),
			"ExceptionsList": []any{"localhost"}, "ProxyAutoConfigEnable": uint64(0)},
	}
	data, err := plist.Marshal(state, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	var saved macProxyState
	if _, err := plist.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	current := maps.Clone(state.After)
	if !saved.restore("wifi", current) || !reflect.DeepEqual(current, state.Before["wifi"]) {
		t.Fatalf("restore: %#v", current)
	}
	current = maps.Clone(state.After)
	current["HTTPProxy"] = "other.example"
	current["ExceptionsList"] = []any{"other.local"}
	want := maps.Clone(current)
	delete(want, "ProxyAutoConfigEnable")
	saved.restore("wifi", current)
	if !reflect.DeepEqual(current, want) {
		t.Fatalf("external changes lost: %#v", current)
	}
}

func TestMacNetworkOptions(t *testing.T) {
	n, err := networkOptions([]byte(`ipv6: true
dns: {fake-ip-range: 198.19.0.1/16}
tun: {device: utun, mtu: 1500, auto-route: true, dns-hijack: ["any:53"], route-exclude-address: [10.0.0.0/8, "fc00::/7"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if n.Device != "utun" || n.MTU != 1500 || !n.IPv6 || !n.DNS || n.Address.String() != "198.19.0.1/30" || len(n.Exclude) != 2 {
		t.Fatalf("wrong network settings: %+v", n)
	}
	if n, err = networkOptions([]byte(`tun: {auto-route: false, dns-hijack: ["any:53"]}`)); err != nil || n.DNS {
		t.Fatalf("manual routing: %+v, %v", n, err)
	}
}

func TestMacSessionPeers(t *testing.T) {
	dir, err := os.MkdirTemp("/private/tmp", "clash-moon-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dir)
	addr := &net.UnixAddr{Name: dir + "/tun.sock", Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	client, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := ln.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	for _, c := range []*net.UnixConn{client, server} {
		peer, err := macPeer(c)
		if err != nil || int(peer.Uid) != os.Geteuid() || peer.Ngroups < 1 {
			t.Fatalf("unexpected peer: %+v, %v", peer, err)
		}
	}
}
