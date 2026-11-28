package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func (a *State) renderDNS() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	f := a.Forms[config.DNS]
	a.Block("", func() {
		a.Master(tr.EnableDns())
		a.Segment("mode", tr.DnsMode(), "虚假 IP", "真实 IP", "取消映射")
		if f["mode"] == "虚假 IP" {
			a.Scalar("range", tr.AddressRange(), "198.18.0.1/16", 460)
			a.Segment("filter", tr.FilterMode(), "黑名单", "白名单", "规则")
			if f["filter"] == "规则" {
				a.ListEdit("rules", tr.FilterRules(), "DOMAIN-SUFFIX,lan,real-ip")
			} else {
				a.ListEdit("domains", tr.RealIpResponses(), "+.lan")
			}
		}
		a.Check("ipv6", "IPv6")
		a.Check("respect", tr.RespectRules())
	})
	a.Block("", func() {
		a.ListEdit("bootstrap", tr.DnsServerResolution(), "223.5.5.5")
		a.ListEdit("proxy", tr.ProxyServerResolution(), "tls://dns.alidns.com")
		a.ListEdit("servers", tr.DefaultResolvers(), "https://doh.pub/dns-query")
		a.ListEdit("direct", tr.DirectResolvers(), "tls://dns.alidns.com")
		a.Check("policy", tr.OverrideDnsPolicy())
		if f.On("policy") {
			a.ListEdit("policies", tr.DnsPolicy(), "+.example.com = https://doh.pub/dns-query")
		}
		a.Check("systemHosts", tr.UseSystemHosts())
		a.Check("hosts", tr.CustomHosts())
		if f.On("hosts") {
			a.ListEdit("entries", tr.HostMappings(), "example.com = 127.0.0.1")
		}
		a.ListEdit("fallback", tr.FallbackServers(), "https://dns.alidns.com/dns-query")
	})
	a.Block("", func() {
		widgets.Clickable(tr.FallbackFilters(), func() { a.Settings.FoldFallback = !a.Settings.FoldFallback }).Style(s.Height(48)).Children(func() {
			widgets.Title(tr.FallbackFilters())
			widgets.Space()
			widgets.Icon("chevron", 16, widgets.Muted)
		})
		if !a.Settings.FoldFallback {
			a.Check("geo", tr.GeoipFilter())
			if f.On("geo") {
				a.Scalar("country", tr.GeoipCountryCode(), "CN", 144)
			}
			a.ListEdit("cidrs", tr.FallbackIpCidrs(), "240.0.0.0/4")
			a.ListEdit("fallbackDomains", tr.FallbackDomains(), "+.google.com")
		}
	})
}

func (a *State) renderSniffer() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	a.Block("", func() {
		a.Master(tr.EnableDomainSniffing())
		a.Check("replace", tr.OverrideDestination())
		a.Check("mapped", tr.SniffRealIpMappings())
		a.Check("unmapped", tr.SniffUnmappedIps())
		a.Scalar("http", tr.HttpPorts(), "80,443", 460)
		a.Scalar("tls", tr.TlsPorts(), "443", 460)
		a.Scalar("quic", tr.QuicPorts(), "443,8443", 460)
	})
	a.Block("", func() {
		a.ListEdit("skip", tr.SkipDomains(), "+.push.apple.com")
		a.ListEdit("force", tr.ForceDomains(), "v2ex.com")
	})
	a.Block("", func() {
		a.ListEdit("skipDest", tr.SkipDestinationAddresses(), "1.1.1.1/32")
		a.ListEdit("skipSource", tr.SkipSourceAddresses(), "192.168.1.1/24")
	})
}
