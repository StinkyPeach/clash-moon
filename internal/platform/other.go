//go:build !windows

package platform

import (
	"errors"
	"os/exec"
	"runtime"

	"github.com/egoist/mygo"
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

func Startup(on bool) error {
	if runtime.GOOS == "darwin" {
		return mygo.App.SetOpenAtLogin(on)
	}
	return needsWindows
}
func Starts() bool { return runtime.GOOS == "darwin" && mygo.App.OpenAtLogin() }

func LaunchAdmin(uintptr, string, string) error {
	return errors.New("当前平台不支持 Windows 管理员重启")
}
func AwaitRestart([]string, string, string) (bool, error) { return false, nil }
