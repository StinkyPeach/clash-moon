package platform

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"time"

	"golang.org/x/sys/unix"
)

var (
	errTunDNS    = errors.New("虚拟网卡 DNS 接管失败，请检查 systemd-resolved")
	errTunDevice = errors.New("无法访问 /dev/net/tun，请检查 TUN 设备")
	errTunAuth   = errors.New("虚拟网卡授权失败，请检查 Polkit 和 setpriv")
	errTunCore   = errors.New("无法验证随包 Mihomo 内核，请重新安装后再开启虚拟网卡")
)

func TunPermission() error {
	if err := unix.Access("/dev/net/tun", unix.R_OK|unix.W_OK); err != nil {
		return errTunDevice
	}
	if os.Geteuid() != 0 {
		for _, path := range []string{"/usr/bin/pkexec", "/usr/bin/setpriv"} {
			if unix.Access(path, unix.X_OK) != nil {
				return errTunAuth
			}
		}
	}
	return nil
}

// The portable archive can be extracted in a writable directory. Pin the
// uncompressed v1.19.33 executable and seal it before displaying any prompt.
// No capabilities are written to the installation or to a user-owned file.
func verifiedCore(path string) (*os.File, error) {
	src, err := os.Open(path)
	if err != nil {
		return nil, errTunCore
	}
	defer src.Close()
	fd, err := unix.MemfdCreate("mihomo", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	if err != nil {
		return nil, errTunCore
	}
	f := os.NewFile(uintptr(fd), "mihomo")
	if _, err = io.Copy(f, io.LimitReader(src, 160<<20)); err == nil {
		_, err = unix.FcntlInt(f.Fd(), unix.F_ADD_SEALS, unix.F_SEAL_WRITE|unix.F_SEAL_GROW|unix.F_SEAL_SHRINK|unix.F_SEAL_SEAL)
	}
	if err != nil || !validCore(f) || f.Chmod(0500) != nil {
		f.Close()
		return nil, errTunCore
	}
	return f, nil
}

func validCore(f *os.File) bool {
	want := map[string]string{
		"amd64": "817f50b3ac6a8b1c4360c5cf2961906057f3a883d970ebbcb0028a01632b620f",
		"arm64": "8c73570d9a5f388bc2f58eee0b347ccfab84fb3cf1a0f8f2cf5eac7005fbcdc0",
	}[runtime.GOARCH]
	const required = unix.F_SEAL_WRITE | unix.F_SEAL_GROW | unix.F_SEAL_SHRINK | unix.F_SEAL_SEAL
	seals, err := unix.FcntlInt(f.Fd(), unix.F_GET_SEALS, 0)
	if err != nil || seals&required != required {
		return false
	}
	h := sha256.New()
	_, err = io.Copy(h, io.NewSectionReader(f, 0, 160<<20))
	return err == nil && fmt.Sprintf("%x", h.Sum(nil)) == want
}

func PrepareTUN(exe, work string) (*PreparedCore, error) {
	if err := TunPermission(); err != nil {
		return nil, err
	}
	core, err := verifiedCore(exe)
	if err != nil {
		return nil, err
	}
	p, err := openSession(work)
	if err != nil {
		core.Close()
		return nil, err
	}

	stop := func() { _ = p.request("stop") }
	return &PreparedCore{
		Start: func(data []byte) (io.ReadCloser, error) {
			in, send, err := os.Pipe()
			if err != nil {
				return nil, err
			}
			defer send.Close()
			out, logs, err := os.Pipe()
			if err != nil {
				in.Close()
				return nil, err
			}
			err = p.request("start", int(core.Fd()), int(in.Fd()), int(logs.Fd()))
			in.Close()
			logs.Close()
			if err != nil {
				out.Close()
				return nil, err
			}
			if _, err = send.Write(data); err != nil {
				stop()
				out.Close()
				return nil, err
			}
			return out, nil
		},
		Stop: stop,
		SyncDNS: func(enable bool) error {
			op := "revert"
			if enable {
				op = "dns"
			}
			if p.request(op) != nil {
				return errTunDNS
			}
			return nil
		},
		Close: func() {
			core.Close()
			p.close()
		},
	}, nil
}

// A private socketpair carries fixed commands and already-open files. No
// listening socket, persistent capability, password cache or shell commands.
type tunSession struct {
	fd  int
	cmd *exec.Cmd
}

func openSession(work string) (*tunSession, error) {
	// Use the running image even if a portable installation is moved or
	// replaced while the user is answering the authorization prompt.
	self := fmt.Sprintf("/proc/%d/exe", os.Getpid())
	sv, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	child := os.NewFile(uintptr(sv[1]), "tun-control")
	cmd := exec.Command(self, TUNSessionFlag, work)
	if os.Geteuid() != 0 {
		cmd = exec.Command("/usr/bin/pkexec", "--disable-internal-agent", self, TUNSessionFlag, work)
	}
	cmd.Stdin = child
	err = cmd.Start()
	child.Close()
	if err != nil {
		unix.Close(sv[0])
		return nil, errTunAuth
	}
	p := &tunSession{fd: sv[0], cmd: cmd}
	// The first reply includes the time spent in the Polkit dialog.
	p.timeout(120)
	if p.request("ready") != nil {
		// Cancel a stalled authorization prompt before waiting for pkexec.
		_ = cmd.Process.Kill()
		p.close()
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 126 {
			return nil, ErrAdminCanceled
		}
		return nil, errTunAuth
	}
	p.timeout(12)
	return p, nil
}

func (p *tunSession) timeout(seconds int64) {
	tv := unix.NsecToTimeval(seconds * int64(time.Second))
	_ = unix.SetsockoptTimeval(p.fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)
}

func (p *tunSession) close() {
	unix.Close(p.fd)
	_ = p.cmd.Wait()
}

func (p *tunSession) request(op string, fds ...int) error {
	var control []byte
	if len(fds) > 0 {
		control = unix.UnixRights(fds...)
	}
	if err := unix.Sendmsg(p.fd, []byte(op), control, nil, unix.MSG_NOSIGNAL); err != nil {
		return errTunAuth
	}
	var ack [1]byte
	for {
		n, err := unix.Read(p.fd, ack[:])
		if err == unix.EINTR {
			continue
		}
		if err != nil || n != 1 {
			unix.Shutdown(p.fd, unix.SHUT_RDWR)
			return errTunAuth
		}
		if ack[0] != 1 {
			return errTunAuth
		}
		return nil
	}
}

// ServeTUN runs before GUI initialization. Only the session coordinates
// resolved as root. The core reads its config after dropping to PKEXEC_UID.
func ServeTUN(work string) error {
	if os.Geteuid() != 0 || !filepath.IsAbs(work) {
		return errTunAuth
	}
	peer, err := unix.GetsockoptUcred(0, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil || int(peer.Pid) != os.Getppid() {
		return errTunAuth
	}
	uid := fmt.Sprint(peer.Uid)
	if peer.Uid != 0 && uid != os.Getenv("PKEXEC_UID") {
		return errTunAuth
	}
	account, err := user.LookupId(uid)
	if err != nil {
		return errTunAuth
	}
	var child *exec.Cmd
	var done chan struct{}
	var dns linkDNS
	stop := func() {
		if child != nil {
			_ = child.Process.Signal(unix.SIGTERM)
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				_ = child.Process.Kill()
				<-done
			}
			child = nil
			// resolved drops per-link configuration when the TUN disappears.
			dns = linkDNS{}
		}
	}
	defer stop()
	for {
		var msg [16]byte
		control := make([]byte, unix.CmsgSpace(3*4))
		n, m, flags, _, err := unix.Recvmsg(0, msg[:], control, unix.MSG_CMSG_CLOEXEC)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n == 0 {
			return err
		}
		if flags&(unix.MSG_TRUNC|unix.MSG_CTRUNC) != 0 {
			return errTunAuth
		}
		op := string(msg[:n])
		if (op == "start") != (m != 0) {
			return errTunAuth
		}
		switch op {
		case "ready":
			// The socket is exclusive to the process that requested Polkit.
		case "start":
			if child != nil {
				return errTunAuth
			}
			child, err = startTUN(account, work, control[:m])
			if err == nil {
				done = make(chan struct{})
				go func(cmd *exec.Cmd, stopped chan struct{}) {
					_ = cmd.Wait()
					close(stopped)
				}(child, done)
			}
		case "stop":
			stop()
		case "dns", "revert":
			if child == nil {
				return errTunAuth
			}
			err = dns.apply(child.Process.Pid, op == "dns")
		default:
			return errTunAuth
		}
		reply := byte(1)
		if err != nil {
			reply = 0
		}
		if _, err := unix.Write(0, []byte{reply}); err != nil {
			return err
		}
	}
}

func startTUN(account *user.User, work string, control []byte) (*exec.Cmd, error) {
	msgs, err := unix.ParseSocketControlMessage(control)
	if err != nil || len(msgs) != 1 {
		return nil, errTunAuth
	}
	fds, err := unix.ParseUnixRights(&msgs[0])
	if err != nil || len(fds) != 3 {
		return nil, errTunAuth
	}
	core := os.NewFile(uintptr(fds[0]), "mihomo")
	in := os.NewFile(uintptr(fds[1]), "config")
	logs := os.NewFile(uintptr(fds[2]), "logs")
	defer core.Close()
	defer in.Close()
	defer logs.Close()
	if !validCore(core) {
		return nil, errTunCore
	}
	cmd := exec.Command("/usr/bin/setpriv",
		"--reuid="+account.Uid, "--regid="+account.Gid, "--clear-groups",
		"--inh-caps=-all,+net_admin", "--ambient-caps=-all,+net_admin", "--bounding-set=-all,+net_admin",
		"--no-new-privs", "--pdeathsig=TERM", "--reset-env",
		"/proc/self/fd/3", "-d", work, "-f", "-")
	cmd.ExtraFiles = []*os.File{core}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, logs, logs
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}
