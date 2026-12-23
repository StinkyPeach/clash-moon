package platform

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"howett.net/plist"
)

var errMacProxy = errors.New("无法读写 macOS 系统代理，请检查网络服务和授权")

// Keep all services in one SystemConfiguration transaction. Using networksetup
// for every option would need separate authorizations and lose inactive settings.
type systemConfig struct {
	createAuth                                                             func(uintptr, uintptr, uint32, *uintptr) int32
	freeAuth                                                               func(uintptr, uint32) int32
	preferences                                                            func(uintptr, uintptr, uintptr, uintptr) uintptr
	readPreferences                                                        func(uintptr, uintptr, uintptr) uintptr
	lock                                                                   func(uintptr, bool) bool
	unlock, commit, apply                                                  func(uintptr) bool
	allServices                                                            func(uintptr) uintptr
	currentSet, services, serviceID, network, interfaceType, configuration func(uintptr) uintptr
	enabled, protocolEnabled                                               func(uintptr) bool
	protocol                                                               func(uintptr, uintptr) uintptr
	set                                                                    func(uintptr, uintptr) bool
	release                                                                func(uintptr)
	str                                                                    func(uintptr, string, uint32) uintptr
	toString                                                               func(uintptr, []byte, int, uint32) bool
	count                                                                  func(uintptr) int
	index                                                                  func(uintptr, int) uintptr
	encode                                                                 func(uintptr, uintptr, int, uintptr, uintptr) uintptr
	decode                                                                 func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr
	data                                                                   func(uintptr, []byte, int) uintptr
	size                                                                   func(uintptr) int
	pointer                                                                func(uintptr) *byte
}

var loadSystemConfig = sync.OnceValues(func() (*systemConfig, error) {
	sc := &systemConfig{}
	for framework, bindings := range map[string]map[string]any{
		"Security": {"AuthorizationCreate": &sc.createAuth, "AuthorizationFree": &sc.freeAuth},
		"SystemConfiguration": {
			"SCPreferencesCreateWithAuthorization": &sc.preferences, "SCPreferencesCreate": &sc.readPreferences,
			"SCPreferencesLock": &sc.lock, "SCPreferencesUnlock": &sc.unlock, "SCPreferencesCommitChanges": &sc.commit,
			"SCPreferencesApplyChanges": &sc.apply, "SCNetworkSetCopyCurrent": &sc.currentSet,
			"SCNetworkServiceCopyAll": &sc.allServices, "SCNetworkSetCopyServices": &sc.services, "SCNetworkServiceGetServiceID": &sc.serviceID,
			"SCNetworkServiceGetInterface": &sc.network, "SCNetworkInterfaceGetInterfaceType": &sc.interfaceType,
			"SCNetworkServiceGetEnabled": &sc.enabled, "SCNetworkProtocolGetEnabled": &sc.protocolEnabled,
			"SCNetworkServiceCopyProtocol": &sc.protocol, "SCNetworkProtocolGetConfiguration": &sc.configuration,
			"SCNetworkProtocolSetConfiguration": &sc.set,
		},
		"CoreFoundation": {
			"CFRelease": &sc.release, "CFStringCreateWithCString": &sc.str, "CFStringGetCString": &sc.toString,
			"CFArrayGetCount": &sc.count, "CFArrayGetValueAtIndex": &sc.index,
			"CFPropertyListCreateData": &sc.encode, "CFPropertyListCreateWithData": &sc.decode,
			"CFDataCreate": &sc.data, "CFDataGetLength": &sc.size, "CFDataGetBytePtr": &sc.pointer,
		},
	} {
		h, err := purego.Dlopen("/System/Library/Frameworks/"+framework+".framework/"+framework, purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return nil, errMacProxy
		}
		for name, target := range bindings {
			ptr, err := purego.Dlsym(h, name)
			if err != nil {
				return nil, errMacProxy
			}
			purego.RegisterFunc(target, ptr)
		}
	}
	return sc, nil
})

const cfUTF8 = 0x08000100

func (s *systemConfig) text(ref uintptr) string {
	buf := make([]byte, 256)
	if ref == 0 || !s.toString(ref, buf, len(buf), cfUTF8) {
		return ""
	}
	return strings.TrimRight(string(buf), "\x00")
}

type proxyDict = map[string]any

func (s *systemConfig) read(proto uintptr) (proxyDict, error) {
	result := proxyDict{}
	cfg := s.configuration(proto)
	if cfg == 0 {
		return result, nil
	}
	data := s.encode(0, cfg, 200, 0, 0) // kCFPropertyListBinaryFormat_v1_0
	if data == 0 {
		return nil, errMacProxy
	}
	defer s.release(data)
	_, err := plist.Unmarshal(unsafe.Slice(s.pointer(data), s.size(data)), &result)
	return result, err
}

func (s *systemConfig) write(proto uintptr, settings proxyDict) error {
	raw, err := plist.Marshal(settings, plist.BinaryFormat)
	if err != nil {
		return err
	}
	data := s.data(0, raw, len(raw))
	if data == 0 {
		return errMacProxy
	}
	defer s.release(data)
	cfg := s.decode(0, data, 0, 0, 0)
	if cfg == 0 {
		return errMacProxy
	}
	defer s.release(cfg)
	if !s.set(proto, cfg) {
		return errMacProxy
	}
	return nil
}

type macService struct {
	protocol uintptr
	settings proxyDict
}

// Only the current network location's enabled physical services participate.
// On cleanup, look up the original service IDs even if the user has since
// switched locations or disabled an interface.
func (s *systemConfig) visit(auth uintptr, restoring bool, fn func(map[string]macService) (bool, error)) error {
	name := s.str(0, "Clash Moon", cfUTF8)
	defer s.release(name)
	var pref uintptr
	if auth == 0 {
		pref = s.readPreferences(0, name, 0)
	} else {
		pref = s.preferences(0, name, 0, auth)
	}
	if pref == 0 {
		return errMacProxy
	}
	defer s.release(pref)
	if auth != 0 {
		if !s.lock(pref, false) {
			return errMacProxy
		}
		defer s.unlock(pref)
	}
	var list uintptr
	if restoring {
		list = s.allServices(pref)
	} else {
		set := s.currentSet(pref)
		if set == 0 {
			return errMacProxy
		}
		defer s.release(set)
		list = s.services(set)
	}
	if list == 0 {
		return errMacProxy
	}
	defer s.release(list)
	key := s.str(0, "Proxies", cfUTF8)
	defer s.release(key)
	services := map[string]macService{}
	for i := 0; i < s.count(list); i++ {
		svc := s.index(list, i)
		iface := s.network(svc)
		if iface == 0 || (!restoring && !s.enabled(svc)) {
			continue
		}
		switch s.text(s.interfaceType(iface)) {
		case "Ethernet", "IEEE80211", "Bridge", "Bond", "VLAN", "WWAN":
		default:
			continue
		}
		id := s.text(s.serviceID(svc))
		proto := s.protocol(svc, key)
		if proto == 0 {
			continue
		}
		defer s.release(proto)
		if id == "" || (!restoring && !s.protocolEnabled(proto)) {
			continue
		}
		dict, err := s.read(proto)
		if err != nil {
			return err
		}
		services[id] = macService{proto, dict}
	}
	changed, err := fn(services)
	if err != nil || !changed {
		return err
	}
	if auth == 0 || !s.commit(pref) || !s.apply(pref) {
		return errMacProxy
	}
	return nil
}

type macProxyState struct {
	Before map[string]proxyDict
	After  proxyDict
}

// Treat an endpoint as a unit. If another app changed the server, keep
// its port and enable flag too, even if those two values happen to match.
func (state macProxyState) restore(id string, current proxyDict) bool {
	old := state.Before[id]
	dirty := false
	for _, keys := range [][]string{
		{"HTTPEnable", "HTTPProxy", "HTTPPort"},
		{"HTTPSEnable", "HTTPSProxy", "HTTPSPort"},
		{"SOCKSEnable", "SOCKSProxy", "SOCKSPort"},
		{"ProxyAutoConfigEnable", "ProxyAutoConfigURLString"},
		{"ProxyAutoDiscoveryEnable"}, {"ExceptionsList"},
	} {
		owned := true
		for _, key := range keys {
			if v, ok := state.After[key]; ok && !reflect.DeepEqual(current[key], v) {
				owned = false
				break
			}
		}
		if !owned {
			continue
		}
		for _, key := range keys {
			if v, ok := state.After[key]; !ok || reflect.DeepEqual(old[key], v) {
				continue
			}
			if before, ok := old[key]; ok {
				current[key] = before
			} else {
				delete(current, key)
			}
			dirty = true
		}
	}
	return dirty
}

type Proxy struct {
	path    string
	pac     *http.Server
	active  *macProxyState
	auth    uintptr
	checked time.Time
	matches bool
}

func (h *Proxy) Init(dir string) error {
	h.path = filepath.Join(dir, "proxy.restore")
	return h.Release()
}

func (h *Proxy) edit(restoring bool, fn func(*systemConfig, map[string]macService) (bool, error)) error {
	sc, err := loadSystemConfig()
	if err != nil {
		return err
	}
	if h.auth == 0 && sc.createAuth(0, 0, 0, &h.auth) != 0 {
		return errMacProxy
	}
	return sc.visit(h.auth, restoring, func(services map[string]macService) (bool, error) { return fn(sc, services) })
}

func (h *Proxy) Apply(opts ProxyOptions) (err error) {
	if err = h.Release(); err != nil || !opts.Enabled {
		return err
	}
	port, err := strconv.ParseUint(opts.Port, 10, 16)
	if err != nil || port == 0 {
		return errors.New("系统代理需要启用混合端口")
	}
	next := proxyDict{"ProxyAutoDiscoveryEnable": uint64(0), "ProxyAutoConfigEnable": uint64(0)}
	for _, scheme := range []string{"HTTP", "HTTPS", "SOCKS"} {
		next[scheme+"Enable"] = uint64(0)
		if opts.Mode != "PAC" {
			next[scheme+"Enable"] = uint64(1)
			next[scheme+"Proxy"] = strings.Trim(opts.Host, "[]")
			next[scheme+"Port"] = port
		}
	}
	if opts.Mode == "PAC" {
		srv, url, e := servePAC(opts)
		if e != nil {
			return e
		}
		h.pac = srv
		next["ProxyAutoConfigEnable"] = uint64(1)
		next["ProxyAutoConfigURLString"] = url
	} else {
		bypass := make([]any, len(opts.Bypass))
		for i, s := range opts.Bypass {
			bypass[i] = s
		}
		next["ExceptionsList"] = bypass
	}
	state := &macProxyState{Before: map[string]proxyDict{}, After: next}
	err = h.edit(false, func(sc *systemConfig, services map[string]macService) (bool, error) {
		if len(services) == 0 {
			return false, errMacProxy
		}
		for id, service := range services {
			old := proxyDict{}
			for key, value := range next {
				if v, ok := service.settings[key]; ok {
					old[key] = v
				}
				service.settings[key] = value
			}
			state.Before[id] = old
			if err := sc.write(service.protocol, service.settings); err != nil {
				return false, err
			}
		}
		raw, err := plist.Marshal(state, plist.BinaryFormat)
		if err != nil {
			return false, err
		}
		return true, AtomicWrite(h.path, raw)
	})
	if err != nil {
		return errors.Join(err, h.Release())
	}
	h.active = state
	return nil
}

func (h *Proxy) Release() error {
	defer func() {
		if h.auth != 0 {
			sc, _ := loadSystemConfig()
			sc.freeAuth(h.auth, 0)
			h.auth = 0
		}
	}()
	raw, err := os.ReadFile(h.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil {
		var state macProxyState
		if _, err = plist.Unmarshal(raw, &state); err != nil {
			return err
		}
		err = h.edit(true, func(sc *systemConfig, services map[string]macService) (bool, error) {
			changed := false
			for id := range state.Before {
				service, ok := services[id]
				if !ok {
					continue
				}
				if state.restore(id, service.settings) {
					if err := sc.write(service.protocol, service.settings); err != nil {
						return false, err
					}
					changed = true
				}
			}
			return changed, nil
		})
		if err != nil {
			return err
		}
		if err = os.Remove(h.path); err != nil {
			return err
		}
	}
	if h.pac != nil {
		h.pac.Close()
		h.pac = nil
	}
	h.active = nil
	h.checked = time.Time{}
	return nil
}

func (h *Proxy) Matches() bool {
	if h.active == nil {
		return false
	}
	if time.Since(h.checked) < 5*time.Second {
		return h.matches
	}
	h.checked = time.Now()
	sc, err := loadSystemConfig()
	if err != nil {
		return false
	}
	h.matches = sc.visit(0, false, func(services map[string]macService) (bool, error) {
		for id := range h.active.Before {
			svc, ok := services[id]
			if !ok {
				return false, errMacProxy
			}
			for k, v := range h.active.After {
				if !reflect.DeepEqual(svc.settings[k], v) {
					return false, errMacProxy
				}
			}
		}
		return false, nil
	}) == nil
	return h.matches
}
