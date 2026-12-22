package platform

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

var (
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
	digest := map[string]string{
		"amd64": "817f50b3ac6a8b1c4360c5cf2961906057f3a883d970ebbcb0028a01632b620f",
		"arm64": "8c73570d9a5f388bc2f58eee0b347ccfab84fb3cf1a0f8f2cf5eac7005fbcdc0",
	}[runtime.GOARCH]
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
	h := sha256.New()
	if err == nil {
		_, err = io.Copy(h, io.NewSectionReader(f, 0, 160<<20))
	}
	if err != nil || fmt.Sprintf("%x", h.Sum(nil)) != digest || f.Chmod(0500) != nil {
		f.Close()
		return nil, errTunCore
	}
	return f, nil
}

func PrepareTUN(exe, work string) (*PreparedCore, error) {
	if err := TunPermission(); err != nil || os.Geteuid() == 0 {
		return nil, err
	}
	core, err := verifiedCore(exe)
	if err != nil {
		return nil, err
	}
	defer core.Close()
	uid, gid := os.Getuid(), os.Getgid()
	// pkexec starts only the system privilege dropper. It switches back to
	// the desktop user before executing Mihomo, with only CAP_NET_ADMIN.
	cmd := exec.Command("/usr/bin/pkexec", "--disable-internal-agent", "/usr/bin/setpriv",
		"--reuid="+strconv.Itoa(uid), "--regid="+strconv.Itoa(gid), "--clear-groups",
		"--inh-caps=-all,+net_admin", "--ambient-caps=-all,+net_admin", "--bounding-set=-all,+net_admin",
		"--no-new-privs", "--pdeathsig=TERM", "--reset-env",
		fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), core.Fd()), "-d", work, "-f", "-")
	return waitForTUN(cmd, uid, strconv.Itoa(int(core.Fd())))
}

func waitForTUN(cmd *exec.Cmd, uid int, name string) (*PreparedCore, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	cmd.Stderr = cmd.Stdout
	if err = cmd.Start(); err != nil {
		return nil, errTunAuth
	}
	status := fmt.Sprintf("/proc/%d/status", cmd.Process.Pid)
	expected := fmt.Sprintf("Uid:\t%d\t%d\t%d\t%d\n", uid, uid, uid, uid)
	// Do not count time spent in the system password dialog against
	// Mihomo's startup timeout. A denied request closes the output pipe.
	poll := []unix.PollFd{{Fd: int32(out.(*os.File).Fd())}}
	// The final exec sets the task name to the fd number. setpriv also
	// briefly has the requested capabilities before opening that fd.
	for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); {
		data, err := os.ReadFile(status)
		s := string(data)
		if err == nil && strings.HasPrefix(s, "Name:\t"+name+"\n") && strings.Contains(s, expected) && strings.Contains(s, "CapEff:\t0000000000001000\n") && strings.Contains(s, "CapAmb:\t0000000000001000\n") {
			return &PreparedCore{Cmd: cmd, Input: in, Output: out}, nil
		}
		if n, _ := unix.Poll(poll, 80); n > 0 || os.IsNotExist(err) || strings.Contains(s, "State:\tZ") {
			in.Close()
			out.Close()
			cmd.Wait()
			if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 126 {
				return nil, ErrAdminCanceled
			}
			return nil, errTunAuth
		}
	}
	(&PreparedCore{Cmd: cmd, Input: in, Output: out}).Discard()
	return nil, errTunAuth
}
