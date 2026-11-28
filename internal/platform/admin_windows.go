package platform

import (
	"crypto/sha256"
	hexenc "encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

const resumeFlag = "--resume-tun"

// Do not pass application paths or command lines for the elevated process
// to execute. Both sides must independently resolve the same installation,
// Windows account (DPAPI) and workspace before they can share this event.
func restartEvent(pid uint32, nonce, root, bin string) (*uint16, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256([]byte(user.User.Sid.String() + "\x00" + strings.ToLower(root) + "\x00" + strings.ToLower(bin)))
	return windows.UTF16PtrFromString(fmt.Sprintf("Local\\ClashMoon-TUN-%d-%s-%x", pid, nonce, digest))
}

func LaunchAdmin(owner uintptr, root, bin string) error {
	return requestHandoff(owner, root, bin, runAs)
}

func requestHandoff(owner uintptr, root, bin string, launch func(uintptr, string, string) error) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	pid := os.Getpid()
	nonce := RandomID()
	name, err := restartEvent(uint32(pid), nonce, root, bin)
	if err != nil {
		return err
	}
	ready, err := windows.CreateEvent(nil, 1, 0, name)
	if ready != 0 {
		defer windows.CloseHandle(ready)
	}
	if err != nil {
		return err
	}
	params := windows.ComposeCommandLine([]string{resumeFlag, strconv.Itoa(pid), nonce})
	if err = launch(owner, exe, params); err != nil {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return ErrAdminCanceled
		}
		return err
	}
	result, err := windows.WaitForSingleObject(ready, 15000)
	if err != nil {
		return err
	}
	if result != windows.WAIT_OBJECT_0 {
		return errors.New("新进程未就绪，请使用同一 Windows 账户授权。")
	}
	return nil
}

func runAs(owner uintptr, exe, params string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	// S_FALSE also requires CoUninitialize.
	if err != nil && !errors.Is(err, syscall.Errno(1)) {
		return err
	}
	defer windows.CoUninitialize()
	return windows.ShellExecute(windows.Handle(owner), windows.StringToUTF16Ptr("runas"),
		windows.StringToUTF16Ptr(exe), windows.StringToUTF16Ptr(params),
		windows.StringToUTF16Ptr(filepath.Dir(exe)), windows.SW_SHOWNORMAL)
}

func AwaitRestart(args []string, root, bin string) (bool, error) {
	if len(args) == 0 || args[0] != resumeFlag {
		return false, nil
	}
	invalid := errors.New("虚拟网卡重启请求已失效")
	if len(args) != 3 || !windows.GetCurrentProcessToken().IsElevated() {
		return false, invalid
	}
	pid, err := strconv.ParseUint(args[1], 10, 32)
	if err != nil || pid == 0 || pid == uint64(os.Getpid()) {
		return false, invalid
	}
	if len(args[2]) != 32 {
		return false, invalid
	}
	if _, err = hexenc.DecodeString(args[2]); err != nil {
		return false, invalid
	}
	if err = waitForParent(uint32(pid), args[2], root, bin); err != nil {
		return false, err
	}
	return true, nil
}

func waitForParent(pid uint32, nonce, root, bin string) error {
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(parent)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := make([]uint16, 32768)
	size := uint32(len(path))
	if err = windows.QueryFullProcessImageName(parent, 0, &path[0], &size); err != nil {
		return err
	}
	if !strings.EqualFold(windows.UTF16ToString(path[:size]), exe) {
		return errors.New("原窗口的应用路径不匹配")
	}
	name, err := restartEvent(pid, nonce, root, bin)
	if err != nil {
		return err
	}
	ready, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, name)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(ready)
	if err = windows.SetEvent(ready); err != nil {
		return err
	}
	// OnQuit restores the proxy and shuts down Mihomo. MyGo does not release
	// its single-instance lock until the process has completely exited.
	result, err := windows.WaitForSingleObject(parent, 60000)
	if err != nil {
		return err
	}
	if result != windows.WAIT_OBJECT_0 {
		return errors.New("等待原窗口退出超时")
	}
	return nil
}
