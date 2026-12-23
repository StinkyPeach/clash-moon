package platform

import (
	"context"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Only modify resolved's transient state on the interface held by our child.
// Neither the device name nor a DNS address is accepted from the GUI.
type linkDNS struct {
	index  int
	server netip.Addr
}

func tunLink(pid int) (linkDNS, error) {
	base := "/proc/" + strconv.Itoa(pid)
	dir := filepath.Join(base, "fdinfo")
	files, err := os.ReadDir(dir)
	if err != nil {
		return linkDNS{}, err
	}
	for _, f := range files {
		if target, _ := os.Readlink(filepath.Join(base, "fd", f.Name())); target != "/dev/net/tun" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			continue
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			name, ok := strings.CutPrefix(line, "iff:\t")
			if !ok {
				continue
			}
			link, err := net.InterfaceByName(name)
			if err != nil || link.Flags&net.FlagPointToPoint == 0 {
				continue
			}
			addrs, err := link.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				prefix, err := netip.ParsePrefix(addr.String())
				if err != nil || !prefix.Addr().Is4() {
					continue
				}
				peer := prefix.Addr().Next()
				if prefix.Contains(peer) {
					return linkDNS{link.Index, peer}, nil
				}
			}
		}
	}
	return linkDNS{}, errTunDNS
}

func (d linkDNS) run(verb string, values ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	args := []string{verb, strconv.Itoa(d.index)}
	return exec.CommandContext(ctx, "/usr/bin/resolvectl", append(args, values...)...).Run()
}

func (d *linkDNS) apply(pid int, enable bool) error {
	if !enable && d.index == 0 {
		return nil
	}
	// Without systemd-resolved, keep Mihomo's port 53 interception. Never
	// edit resolv.conf or launch an additional authorization dialog.
	if _, err := os.Stat("/run/systemd/resolve/stub-resolv.conf"); os.IsNotExist(err) {
		return nil
	}
	var link linkDNS
	var err error
	for i := 0; i < 20; i++ {
		link, err = tunLink(pid)
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		return err
	}
	if !enable {
		if link.index == d.index {
			if err := link.run("revert"); err != nil {
				return err
			}
		}
		*d = linkDNS{}
		return nil
	}
	// A newly created link can appear in rtnetlink just before resolved
	// observes it. Reapply on reload even if the device name is unchanged.
	for i := 0; i < 3; i++ {
		if err = link.run("dns", link.server.String()); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return err
	}
	if err = link.run("domain", "~."); err != nil {
		_ = link.run("revert")
		return err
	}
	*d = link
	return nil
}
