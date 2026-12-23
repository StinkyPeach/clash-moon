package platform

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func CheckSpace(dir string, need int64) error {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	var free uint64
	if err = windows.GetDiskFreeSpaceEx(path, &free, nil, nil); err != nil {
		return err
	}
	if free < uint64(need) {
		return ErrUpdateSpace
	}
	return nil
}

func Secure(data []byte, encode bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("空数据文件")
	}
	src := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var dst windows.DataBlob
	var err error
	if encode {
		err = windows.CryptProtectData(&src, nil, nil, 0, nil, 1, &dst)
	} else {
		err = windows.CryptUnprotectData(&src, nil, nil, 0, nil, 1, &dst)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(dst.Data)))
	return append([]byte(nil), unsafe.Slice(dst.Data, dst.Size)...), nil
}

func Hidden(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

func BindProcess(pid int) (func(), error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	cleanup := func() { windows.CloseHandle(job) }
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		cleanup()
		return nil, err
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		cleanup()
		return nil, err
	}
	defer windows.CloseHandle(proc)
	if err = windows.AssignProcessToJobObject(job, proc); err != nil {
		cleanup()
		return nil, err
	}
	return cleanup, nil
}

func PrepareTUN(string, string) (*PreparedCore, error) { return nil, TunPermission() }
func ServeTUN(string) error                            { return errors.ErrUnsupported }

func TunPermission() error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return ErrTUNRequiresAdmin
	}
	return nil
}

const runKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Run"

func Startup(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		return k.SetStringValue("Clash Moon", syscall.EscapeArg(exe))
	}
	err = k.DeleteValue("Clash Moon")
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

func Starts() bool {
	k, e := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer k.Close()
	v, _, _ := k.GetStringValue("Clash Moon")
	return v != ""
}
