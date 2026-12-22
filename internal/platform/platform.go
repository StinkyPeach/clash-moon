package platform

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

var ErrTUNRequiresAdmin = errors.New("开启虚拟网卡需要管理员权限")
var ErrUpdateSpace = errors.New("insufficient space for the update")

func SaveEncrypted(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	data, err = Secure(data, true)
	if err != nil {
		return err
	}
	return AtomicWrite(path, data)
}

func AtomicWrite(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

var ErrAdminCanceled = errors.New("已取消管理员授权，虚拟网卡未开启")

// A Linux TUN core waits for its configuration on stdin. Keep the old
// instance serving requests until authorization has actually succeeded.
type PreparedCore struct {
	Cmd    *exec.Cmd
	Input  io.WriteCloser
	Output io.ReadCloser
}

func (p *PreparedCore) Discard() {
	if p == nil || p.Cmd == nil {
		return
	}
	_ = p.Cmd.Process.Kill()
	p.Input.Close()
	p.Output.Close()
	_ = p.Cmd.Wait()
}

type ProxyOptions struct {
	Enabled               bool
	Host, Port, Mode, PAC string
	Bypass                []string
}

func RandomID() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
