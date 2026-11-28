//go:build !windows

package platform

import (
	"errors"
	"os"
	"os/exec"

	"golang.org/x/sys/unix"
)

func CheckSpace(dir string, need int64) error {
	var stat unix.Statfs_t
	if err := unix.Statfs(dir, &stat); err != nil {
		return err
	}
	if uint64(stat.Bavail)*uint64(stat.Bsize) < uint64(need) {
		return ErrUpdateSpace
	}
	return nil
}

func Secure(b []byte, _ bool) ([]byte, error) { return b, nil }
func Hidden(*exec.Cmd)                        {}
func BindProcess(int) (func(), error)         { return func() {}, nil }

var needsWindows = errors.New("此系统集成功能仅支持 Windows")

func Startup(bool) error { return needsWindows }
func Starts() bool       { return false }

type Proxy struct{}

func (*Proxy) Init(string) error { return nil }
func (*Proxy) Release() error    { return nil }
func (*Proxy) Apply(opts ProxyOptions) error {
	if opts.Enabled {
		return needsWindows
	}
	return nil
}
func (*Proxy) Matches() bool { return false }
func TunPermission() error {
	if os.Geteuid() != 0 {
		return errors.New("需要网络管理权限")
	}
	return nil
}

func LaunchAdmin(uintptr, string, string) error {
	return errors.New("当前平台不支持 Windows 管理员重启")
}
func AwaitRestart([]string, string, string) (bool, error) { return false, nil }
