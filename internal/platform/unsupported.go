//go:build !windows && !linux && !darwin

package platform

import (
	"errors"
	"os"
)

type Proxy struct{}

func (*Proxy) Init(string) error { return nil }
func (*Proxy) Release() error    { return nil }
func (*Proxy) Apply(opts ProxyOptions) error {
	if opts.Enabled {
		return needsWindows
	}
	return nil
}
func (*Proxy) Matches() bool                           { return false }
func PrepareTUN(string, string) (*PreparedCore, error) { return nil, TunPermission() }
func ServeTUN(string) error                            { return errors.ErrUnsupported }

func TunPermission() error {
	if os.Geteuid() != 0 {
		return errors.New("需要网络管理权限")
	}
	return nil
}
