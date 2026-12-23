package config

import (
	"cmp"
	"errors"
	"fmt"
	"net/netip"
	"runtime"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Doc = map[string]any

func Parse(body string, limit int) (Doc, error) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(body), &root); err != nil {
		return nil, err
	}
	var walk func(*yaml.Node) error
	walk = func(n *yaml.Node) error {
		if n.Kind == yaml.AliasNode {
			limit--
			if limit < 0 {
				return errors.New("超过 YAML 别名解析上限")
			}
		}
		for _, child := range n.Content {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(&root); err != nil {
		return nil, err
	}
	var data Doc
	if err := root.Decode(&data); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("配置内容为空")
	}
	if data["proxies"] == nil && data["proxy-providers"] == nil && data["proxy-groups"] == nil && data["rules"] == nil {
		return nil, errors.New("未找到 Mihomo 节点、代理组或规则")
	}
	return data, nil
}

func Base(w Workspace) (Doc, error) {
	p := w.Current()
	if p == nil {
		return Doc{"rules": []any{"MATCH,DIRECT"}}, nil
	}
	if strings.TrimSpace(p.Body) == "" {
		return nil, fmt.Errorf("订阅文件 %s 缺失或为空，请恢复文件或重新更新订阅", ProfilePath(p.ID))
	}
	return Parse(p.Body, w.Forms[App].Int("aliases"))
}

func Compile(w Workspace, addr, secret string) ([]byte, error) {
	cfg, err := Configuration(w, addr, secret)
	if err != nil {
		return nil, err
	}
	return yaml.Marshal(cfg)
}

func Configuration(w Workspace, addr, secret string) (Doc, error) {
	raw, err := Base(w)
	if err != nil {
		return nil, err
	}
	// Import only routing data. The application owns listeners, scripts, files and the controller.
	cfg := Doc{}
	for _, k := range []string{"proxies", "proxy-groups", "proxy-providers", "rules", "rule-providers", "sub-rules", "hosts", "dns", "geodata-mode", "unified-delay", "ipv6", "sniffer", "global-client-fingerprint"} {
		if v, ok := raw[k]; ok {
			cfg[k] = v
		}
	}
	for _, k := range []string{"proxy-providers", "rule-providers"} {
		providers, _ := cfg[k].(Doc)
		for name, v := range providers {
			if item, ok := v.(Doc); ok {
				if item["type"] == "file" {
					return nil, fmt.Errorf("请改用内联或远程集合 %s", name)
				}
				delete(item, "path")
			}
		}
	}
	if nodes, _ := raw["proxies"].([]any); len(nodes) > 0 && raw["proxy-groups"] == nil {
		var names []any
		for _, n := range nodes {
			p, _ := n.(Doc)
			if name, _ := p["name"].(string); name != "" {
				names = append(names, name)
			}
		}
		if len(names) > 0 {
			cfg["proxy-groups"] = []any{Doc{"name": "代理", "type": "select", "proxies": names}}
			if cfg["rules"] == nil {
				cfg["rules"] = []string{"MATCH,代理"}
			}
		}
	}
	if src := w.Current(); src != nil && len(src.Disabled) > 0 {
		var rules []any
		list, _ := raw["rules"].([]any)
		for i, v := range list {
			if !src.Disabled[i] {
				rules = append(rules, v)
			}
		}
		cfg["rules"] = rules
	}
	k := w.Forms[Kernel]
	cfg["external-controller"] = addr
	cfg["secret"] = cmp.Or(k["secret"], secret)
	cfg["mode"] = Modes[w.Mode]
	for key, name := range map[string]string{"mixed": "mixed-port", "http": "port", "socks": "socks-port"} {
		if k.On(key + "On") {
			cfg[name] = k.Int(key)
		}
	}
	cfg["allow-lan"] = k.On("lan")
	cfg["bind-address"] = cmp.Or(k["listen"], "*")
	cfg["ipv6"] = k.On("ipv6")
	for field, key := range map[string]string{"allow": "lan-allowed-ips", "deny": "lan-disallowed-ips", "users": "authentication", "skip": "skip-auth-prefixes"} {
		if k[field] != "" {
			cfg[key] = k.List(field)
		}
	}
	cfg["unified-delay"] = k.On("rtt")
	cfg["tcp-concurrent"] = k.On("concurrent")
	cfg["find-process-mode"] = map[string]string{"自动": "off", "始终": "always", "从不": "off"}[k["process"]]
	if k["process"] == "自动" {
		cfg["find-process-mode"] = "strict"
	}
	cfg["log-level"] = map[string]string{"信息": "info", "调试": "debug", "警告": "warning", "错误": "error", "静默": "silent"}[k["level"]]
	cfg["profile"] = Doc{"store-selected": k.On("rememberNode"), "store-fake-ip": k.On("fakeIP")}
	if w.Enabled[TUN] {
		f := w.Forms[TUN]
		if f["stack"] == "Mips" {
			return nil, errors.New("此 Mihomo 版本不支持 Mips 堆栈，请选择 Mixed、gVisor 或 System")
		}
		tun := Doc{"enable": true, "device": f["name"], "stack": strings.ToLower(f["stack"]), "mtu": f.Int("mtu"), "auto-route": f.On("autoRoute"), "auto-detect-interface": f.On("autoInterface"), "strict-route": f.On("strict"), "dns-hijack": Split(f["dns"]), "route-exclude-address": Split(f["exclude"])}
		if runtime.GOOS == "linux" {
			// The authorized session configures resolved on this link only.
			// Mihomo's own resolvectl calls would request additional grants.
			tun["dns-mode"] = "disabled"
		}
		if runtime.GOOS == "darwin" {
			// The macOS helper configures routes and DNS. Only the open utun
			// socket is inherited by the unprivileged core, at descriptor 3.
			tun["file-descriptor"] = 3
			tun["dns-mode"] = "disabled"
		}
		cfg["tun"] = tun
	}
	if w.Enabled[DNS] {
		f := w.Forms[DNS]
		d := Doc{"enable": true, "ipv6": f.On("ipv6"), "respect-rules": f.On("respect"), "use-system-hosts": f.On("systemHosts"), "use-hosts": f.On("hosts")}
		d["enhanced-mode"] = map[string]string{"虚假 IP": "fake-ip", "真实 IP": "redir-host", "取消映射": "normal"}[f["mode"]]
		if f["mode"] == "虚假 IP" {
			d["fake-ip-range"] = f["range"]
			d["fake-ip-filter-mode"] = map[string]string{"黑名单": "blacklist", "白名单": "whitelist", "规则": "rule"}[f["filter"]]
			d["fake-ip-filter"] = f.List("domains")
			if f["filter"] == "规则" {
				d["fake-ip-filter"] = f.List("rules")
			}
		}
		for a, b := range map[string]string{"bootstrap": "default-nameserver", "proxy": "proxy-server-nameserver", "servers": "nameserver", "direct": "direct-nameserver", "fallback": "fallback"} {
			if f[a] != "" {
				d[b] = f.List(a)
			}
		}
		if f.On("policy") {
			d["nameserver-policy"] = pairs(f.List("policies"))
		} else if dns, _ := raw["dns"].(Doc); dns["nameserver-policy"] != nil {
			d["nameserver-policy"] = dns["nameserver-policy"]
		}
		if f.On("hosts") {
			cfg["hosts"] = pairs(f.List("entries"))
		}
		d["fallback-filter"] = Doc{"geoip": f.On("geo"), "geoip-code": f["country"], "ipcidr": f.List("cidrs"), "domain": f.List("fallbackDomains")}
		cfg["dns"] = d
	} else if d, ok := cfg["dns"].(Doc); ok {
		delete(d, "listen")
	}
	if (runtime.GOOS == "linux" || runtime.GOOS == "darwin") && w.Enabled[TUN] && RouteTUNDNS(w.Forms[TUN]) {
		// Supply working defaults for subscriptions without a DNS section.
		// Keep existing resolvers, split DNS policy and enhanced mode.
		d, _ := cfg["dns"].(Doc)
		if d == nil {
			d = Doc{"enhanced-mode": "fake-ip"}
			cfg["dns"] = d
		}
		d["enable"] = true
		servers, list := d["nameserver"].([]any)
		if d["nameserver"] == nil || (list && len(servers) == 0) {
			d["nameserver"] = Defaults().Forms[DNS].List("servers")
		}
	}
	if w.Enabled[Sniff] {
		f := w.Forms[Sniff]
		ports := Doc{}
		for _, p := range []string{"http", "tls", "quic"} {
			if f[p] != "" {
				ports[strings.ToUpper(p)] = Doc{"ports": Split(f[p])}
			}
		}
		cfg["sniffer"] = Doc{"enable": true, "override-destination": f.On("replace"), "force-dns-mapping": f.On("mapped"), "parse-pure-ip": f.On("unmapped"), "sniff": ports, "skip-domain": f.List("skip"), "force-domain": f.List("force"), "skip-src-address": f.List("skipSource"), "skip-dst-address": f.List("skipDest")}
	}
	return cfg, nil
}

// RouteTUNDNS respects manual routing and custom DNS interception rules.
func RouteTUNDNS(f Fields) bool {
	return f.On("autoRoute") && slices.Contains(Split(f["dns"]), "any:53")
}

// SplitMapping keeps any additional '=' characters in the resolver URL.
func SplitMapping(line string) (string, string) {
	key, value, _ := strings.Cut(line, "=")
	return strings.TrimSpace(key), strings.TrimSpace(value)
}

func pairs(lines []string) Doc {
	out := Doc{}
	for _, line := range lines {
		k, v := SplitMapping(line)
		out[k] = v
	}
	return out
}

func AddRule(w *Workspace, kind, value, target, pos string) error {
	p := w.Current()
	if p == nil {
		return errors.New("请先选择订阅")
	}
	value = strings.TrimSpace(value)
	if kind == "IP-CIDR" {
		prefix, e := netip.ParsePrefix(value)
		if e != nil || !prefix.Addr().Is4() {
			return errors.New("请输入有效的 IPv4 CIDR")
		}
	} else if value == "" || strings.ContainsAny(value, ", /\r\n") || (kind != "DOMAIN-KEYWORD" && !ValidHost(value)) {
		return errors.New("请检查规则内容")
	}
	data, e := Base(*w)
	if e != nil {
		return e
	}
	if target == "代理" {
		if gs, _ := data["proxy-groups"].([]any); len(gs) > 0 {
			for _, g := range gs {
				item, _ := g.(Doc)
				if name, _ := item["name"].(string); name != "" {
					target = name
					break
				}
			}
		}
	}
	rules, _ := data["rules"].([]any)
	idx := 0
	if pos == "默认匹配之前" {
		idx = len(rules)
		for i, v := range rules {
			if strings.HasPrefix(strings.ToUpper(fmt.Sprint(v)), "MATCH,") {
				idx = i
				break
			}
		}
	}
	data["rules"] = slices.Insert(rules, idx, any(strings.Join([]string{kind, value, target}, ",")))
	disabled := map[int]bool{}
	for i, on := range p.Disabled {
		if i >= idx {
			i++
		}
		disabled[i] = on
	}
	p.Disabled = disabled
	b, e := yaml.Marshal(data)
	if e == nil {
		p.Body = DisplayYAML(string(b))
	}
	return e
}

func RulesView(w Workspace) []Rule {
	d, e := Base(w)
	if e != nil {
		return nil
	}
	raw, _ := d["rules"].([]any)
	rows := make([]Rule, 0, len(raw))
	for i, x := range raw {
		parts := strings.Split(fmt.Sprint(x), ",")
		if len(parts) < 2 {
			continue
		}
		kind := strings.ToUpper(strings.TrimSpace(parts[0]))
		r := Rule{Index: i, Type: kind, Payload: "MATCH", Proxy: parts[1]}
		if len(parts) > 2 {
			r.Payload = parts[1]
			r.Proxy = parts[2]
		}
		if p := w.Current(); p != nil {
			r.Off = p.Disabled[i]
		}
		rows = append(rows, r)
	}
	return rows
}

func Evaluate(rows []Rule, live []Connection, mode string) []Rule {
	out := slices.Clone(rows)
	if mode != "规则" {
		return out
	}
	// A live connection contributes one check to each enabled rule up to
	// its first match. Count matches once, then walk the ordered list.
	type key struct{ kind, payload string }
	hits := make(map[key]int, len(live))
	for _, conn := range live {
		kind := strings.ToUpper(strings.ReplaceAll(conn.Rule, "-", ""))
		payload := conn.RulePayload
		if kind == "MATCH" {
			payload = "MATCH"
		}
		hits[key{kind, payload}]++
	}
	remaining := len(live)
	for i := range out {
		r := &out[i]
		r.Hits, r.Checks = 0, 0
		if r.Off || remaining == 0 {
			continue
		}
		id := key{strings.ReplaceAll(r.Type, "-", ""), r.Payload}
		r.Checks, r.Hits = remaining, hits[id]
		remaining -= r.Hits
		delete(hits, id)
	}
	return out
}

// A remembered choice is a preference, never a source of group members.
// Only restore choices that the replacement configuration still offers.
func ValidSelections(cfg Doc, previous, renamed map[string]string) map[string]string {
	next := make(map[string]string)
	choice := func(group string) string {
		node := previous[group]
		if clean := renamed[node]; clean != "" {
			return clean
		}
		return node
	}
	groups, _ := cfg["proxy-groups"].([]any)
	for _, item := range groups {
		group, _ := item.(Doc)
		name, _ := group["name"].(string)
		members, _ := group["proxies"].([]any)
		if node := choice(name); node != "" && slices.Contains(members, any(node)) {
			next[name] = node
		}
	}
	// Mihomo also supplies an implicit GLOBAL selector.
	if node := choice("GLOBAL"); node != "" {
		proxies, _ := cfg["proxies"].([]any)
		matches := func(item any) bool {
			entry, _ := item.(Doc)
			return entry["name"] == node
		}
		if node == "DIRECT" || node == "REJECT" || slices.ContainsFunc(groups, matches) || slices.ContainsFunc(proxies, matches) {
			next["GLOBAL"] = node
		}
	}
	return next
}
