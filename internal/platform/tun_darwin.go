package platform

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	tun "github.com/metacubex/sing-tun"
	"go.yaml.in/yaml/v3"
	"golang.org/x/sys/unix"
)

const macPath = "/usr/bin:/bin:/usr/sbin:/sbin"

var errMacTUN = errors.New("无法创建 macOS 虚拟网卡，请检查授权和网卡名称")

// Only fixed network options cross the privilege boundary. The GUI writes
// the subscription straight to the user-owned core through a separate pipe.
type macNetwork struct {
	Device                       string
	MTU                          uint32
	AutoRoute, Strict, DNS, IPv6 bool
	Address                      netip.Prefix
	Exclude                      []netip.Prefix
}

func networkOptions(data []byte) (macNetwork, error) {
	var cfg struct {
		IPv6 bool `yaml:"ipv6"`
		DNS  struct {
			Range string `yaml:"fake-ip-range"`
		} `yaml:"dns"`
		Tun struct {
			Device    string         `yaml:"device"`
			MTU       uint32         `yaml:"mtu"`
			AutoRoute bool           `yaml:"auto-route"`
			Strict    bool           `yaml:"strict-route"`
			Hijack    []string       `yaml:"dns-hijack"`
			Exclude   []netip.Prefix `yaml:"route-exclude-address"`
		} `yaml:"tun"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return macNetwork{}, err
	}
	prefix := netip.MustParsePrefix("198.18.0.1/16")
	if cfg.DNS.Range != "" {
		p, err := netip.ParsePrefix(cfg.DNS.Range)
		if err != nil || !p.Addr().Is4() {
			return macNetwork{}, errMacTUN
		}
		prefix = p
	}
	f := cfg.Tun
	return macNetwork{Device: f.Device, MTU: f.MTU, AutoRoute: f.AutoRoute, Strict: f.Strict, IPv6: cfg.IPv6,
		DNS: f.AutoRoute && slices.Contains(f.Hijack, "any:53"), Address: netip.PrefixFrom(prefix.Addr(), 30), Exclude: f.Exclude}, nil
}

func TunPermission() error {
	if unix.Access("/usr/bin/osascript", unix.X_OK) != nil {
		return errMacTUN
	}
	return nil
}

// Arguments are passed as data to AppleScript. The authorized process has
// no public listener and exits as soon as the desktop closes the socket.
const authorizeMacTUN = `on run argv
 set cmd to "exec " & quoted form of (item 1 of argv) & " --tun-session " & quoted form of (item 2 of argv)
 with timeout of 86400 seconds
  do shell script cmd with administrator privileges
 end timeout
end run`

func macPeer(c *net.UnixConn) (*unix.Xucred, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return nil, err
	}
	var cred *unix.Xucred
	var peerErr error
	if err = raw.Control(func(fd uintptr) {
		cred, peerErr = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	}); err != nil {
		return nil, err
	}
	return cred, peerErr
}

func authorizeTUN() (*net.UnixConn, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("/private/tmp", "clash-moon-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(dir)
	addr := &net.UnixAddr{Name: filepath.Join(dir, "tun.sock"), Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	cmd := exec.Command("/usr/bin/osascript", "-e", authorizeMacTUN, self, addr.Name)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, errMacTUN
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done); ln.Close() }()
	_ = ln.SetDeadline(time.Now().Add(2 * time.Minute))
	for {
		c, err := ln.AcceptUnix()
		if err != nil {
			select {
			case <-done:
				if strings.Contains(stderr.String(), "-128") {
					return nil, ErrAdminCanceled
				}
			default:
				_ = cmd.Process.Kill()
			}
			return nil, errMacTUN
		}
		if peer, err := macPeer(c); err == nil && peer.Uid == 0 {
			return c, nil
		}
		c.Close()
	}
}

func PrepareTUN(exe, work string) (*PreparedCore, error) {
	if err := TunPermission(); err != nil {
		return nil, err
	}
	c, err := authorizeTUN()
	if err != nil {
		return nil, err
	}
	request := func(msg macRequest, rights []byte) error {
		raw, err := json.Marshal(msg)
		if err != nil || len(raw) > maxMacRequest {
			return errMacTUN
		}
		_ = c.SetDeadline(time.Now().Add(12 * time.Second))
		// Send one byte with SCM_RIGHTS so the stream cannot coalesce FDs
		// with another message. Both endpoints have one request in flight.
		if _, _, err = c.WriteMsgUnix([]byte{1}, rights, nil); err != nil {
			return errMacTUN
		}
		if err = binary.Write(c, binary.BigEndian, uint32(len(raw))); err != nil {
			return errMacTUN
		}
		if _, err = c.Write(raw); err != nil {
			return errMacTUN
		}
		var ack [1]byte
		if _, err = io.ReadFull(c, ack[:]); err != nil || ack[0] != 1 {
			return errMacTUN
		}
		return nil
	}
	// Check both peer credentials and the protocol before stopping a running core.
	if err := request(macRequest{}, nil); err != nil {
		c.Close()
		return nil, err
	}
	stop := func() {
		if request(macRequest{}, nil) != nil {
			c.Close()
		}
	}
	return &PreparedCore{
		Start: func(data []byte) (io.ReadCloser, error) {
			opts, err := networkOptions(data)
			if err != nil {
				return nil, err
			}
			in, send, err := os.Pipe()
			if err != nil {
				return nil, err
			}
			defer send.Close()
			output, logs, err := os.Pipe()
			if err != nil {
				in.Close()
				return nil, err
			}
			err = request(macRequest{Exe: exe, Work: work, Network: opts}, unix.UnixRights(int(in.Fd()), int(logs.Fd())))
			in.Close()
			logs.Close()
			if err != nil {
				output.Close()
				return nil, err
			}
			if _, err = send.Write(data); err != nil {
				output.Close()
				stop()
				return nil, err
			}
			return output, nil
		},
		Stop: stop,
		// DNS is scoped to the lifetime of the utun, created before exec.
		SyncDNS: func(bool) error { return nil },
		Close:   func() { c.Close() },
	}, nil
}

const maxMacRequest = 64 << 10

type macRequest struct {
	Exe, Work string
	Network   macNetwork
}

func ServeTUN(path string) error {
	if os.Geteuid() != 0 || filepath.Base(path) != "tun.sock" || filepath.Dir(filepath.Dir(path)) != "/private/tmp" {
		return errMacTUN
	}
	if err := os.Setenv("PATH", macPath); err != nil {
		return err
	}
	c, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return err
	}
	defer c.Close()
	peer, err := macPeer(c)
	if err != nil || peer.Uid == 0 || peer.Ngroups < 1 {
		return errMacTUN
	}
	cred := &syscall.Credential{Uid: peer.Uid, Gid: peer.Groups[0]}
	var stop func()
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	for {
		var tag [1]byte
		control := make([]byte, unix.CmsgSpace(8))
		_ = c.SetReadDeadline(time.Time{})
		_, m, flags, _, err := c.ReadMsgUnix(tag[:], control)
		if err == io.EOF {
			return nil
		}
		if err != nil || tag[0] != 1 || flags&unix.MSG_CTRUNC != 0 {
			return errMacTUN
		}
		_ = c.SetDeadline(time.Now().Add(10 * time.Second))
		var size uint32
		if binary.Read(c, binary.BigEndian, &size) != nil || size > maxMacRequest {
			return errMacTUN
		}
		var msg macRequest
		data := make([]byte, size)
		if _, err = io.ReadFull(c, data); err != nil || json.Unmarshal(data, &msg) != nil {
			return errMacTUN
		}
		if m == 0 && msg.Exe == "" {
			if stop != nil {
				stop()
				stop = nil
			}
		} else {
			if stop != nil || !filepath.IsAbs(msg.Work) || !filepath.IsAbs(msg.Exe) || filepath.Base(msg.Exe) != "mihomo" {
				return errMacTUN
			}
			stop, err = startMacCore(cred, msg, control[:m])
		}
		ack := byte(1)
		if err != nil {
			ack = 0
		}
		if _, err = c.Write([]byte{ack}); err != nil {
			return err
		}
	}
}

func startMacCore(cred *syscall.Credential, msg macRequest, control []byte) (func(), error) {
	messages, err := unix.ParseSocketControlMessage(control)
	if err != nil || len(messages) != 1 {
		return nil, errMacTUN
	}
	fds, err := unix.ParseUnixRights(&messages[0])
	if err != nil || len(fds) != 2 {
		return nil, errMacTUN
	}
	for _, fd := range fds {
		unix.CloseOnExec(fd)
	}
	in, logs := os.NewFile(uintptr(fds[0]), "stdin"), os.NewFile(uintptr(fds[1]), "logs")
	defer in.Close()
	defer logs.Close()
	device, file, err := openUTUN(msg.Network)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	// Never execute user-controlled code or parse profiles as root. Go
	// sets groups, gid and uid before chdir and execve in the child.
	cmd := exec.Command(msg.Exe, "-d", msg.Work, "-f", "-")
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: cred}
	cmd.Env = []string{"PATH=" + macPath, "HOME=" + msg.Work}
	cmd.Dir = msg.Work
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, logs, logs
	cmd.ExtraFiles = []*os.File{file}
	if err = cmd.Start(); err != nil {
		device.Close()
		return nil, err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); device.Close(); close(done) }()
	return func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}, nil
}

func openUTUN(n macNetwork) (tun.Tun, *os.File, error) {
	if n.MTU < 576 || n.MTU > 65535 || !n.Address.Addr().Is4() || n.Address.Bits() != 30 || !n.Address.Addr().IsGlobalUnicast() {
		return nil, nil, errMacTUN
	}
	name := n.Device
	if name == "utun" || name == "Mihomo" {
		for i := 0; i < 256; i++ {
			name = "utun" + strconv.Itoa(i)
			if _, err := net.InterfaceByName(name); err != nil {
				break
			}
		}
	}
	idx, err := strconv.ParseUint(strings.TrimPrefix(name, "utun"), 10, 16)
	if err != nil || name != fmt.Sprintf("utun%d", idx) {
		return nil, nil, errMacTUN
	}
	opts := tun.Options{Name: name, MTU: n.MTU, AutoRoute: n.AutoRoute, StrictRoute: n.Strict, Inet4Address: []netip.Prefix{n.Address}}
	if n.IPv6 {
		opts.Inet6Address = []netip.Prefix{netip.MustParsePrefix("fdfe:dcba:9876::1/126")}
	}
	if n.DNS {
		opts.DNSMode = tun.DNSModeNative
	}
	for _, p := range n.Exclude {
		if !p.IsValid() {
			return nil, nil, errMacTUN
		}
		if p.Addr().Is4() {
			opts.Inet4RouteExcludeAddress = append(opts.Inet4RouteExcludeAddress, p)
		} else {
			opts.Inet6RouteExcludeAddress = append(opts.Inet6RouteExcludeAddress, p)
		}
	}
	device, err := tun.New(opts)
	if err != nil {
		return nil, nil, err
	}
	// sing-tun owns the original socket and its temporary DNS registration.
	// Identify the duplicate by UTUN_OPT_IFNAME, never by descriptor order.
	const sysProtoControl, utunOptIfName = 2, 2
	found := -1
	// The helper owns no other children. Keep its control and wake-up
	// descriptors out of the child, including the pipes created by sing-tun.
	for fd := 3; fd < 1024; fd++ {
		if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
			continue
		}
		unix.CloseOnExec(fd)
		if actual, e := unix.GetsockoptString(fd, sysProtoControl, utunOptIfName); e == nil && actual == name {
			found = fd
		}
	}
	if found >= 0 {
		dup, err := unix.FcntlInt(uintptr(found), unix.F_DUPFD_CLOEXEC, 3)
		if err == nil {
			return device, os.NewFile(uintptr(dup), name), nil
		}
	}
	device.Close()
	return nil, nil, errMacTUN
}
