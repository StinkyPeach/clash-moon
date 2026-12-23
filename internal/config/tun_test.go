package config

import (
	"reflect"
	"runtime"
	"testing"
)

func TestTUNDNS(t *testing.T) {
	for _, tc := range []struct {
		name, dns, intercept   string
		enabled, auto, managed bool
	}{
		{"off", "", "any:53", false, true, false},
		{"manual routes", "", "any:53", true, false, false},
		{"no interception", "", "", true, true, false},
		{"custom DNS destination", "", "1.1.1.1:53", true, true, false},
		{"without subscription DNS", "", "any:53", true, true, true},
		{"disabled subscription DNS", "dns: {enable: false, nameserver: []}", "any:53", true, true, true},
		{"with policy", "dns: {enable: true, enhanced-mode: redir-host, nameserver: [9.9.9.9], nameserver-policy: {example.org: 1.1.1.1}}", "any:53, tcp://any:53", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := Defaults()
			w.Active = "test"
			w.Sources = []Source{{ID: w.Active, Body: "rules: [MATCH]\n" + tc.dns}}
			w.Enabled[TUN] = tc.enabled
			w.Forms[TUN].Flag("autoRoute", tc.auto)
			w.Forms[TUN]["dns"] = tc.intercept
			cfg, err := Configuration(w, "127.0.0.1:1234", "test")
			if err != nil {
				t.Fatal(err)
			}
			original, err := Base(w)
			if err != nil {
				t.Fatal(err)
			}
			tun, _ := cfg["tun"].(Doc)
			managedOS := runtime.GOOS == "linux" || runtime.GOOS == "darwin"
			if (tun["dns-mode"] == "disabled") != (managedOS && tc.enabled) {
				t.Fatalf("unexpected tun: %v", tun)
			}
			if (tun["file-descriptor"] == 3) != (runtime.GOOS == "darwin" && tc.enabled) {
				t.Fatalf("unexpected inherited TUN descriptor: %v", tun)
			}
			if !managedOS || !tc.managed || tc.name == "with policy" {
				if !reflect.DeepEqual(cfg["dns"], original["dns"]) {
					t.Fatalf("subscription DNS was changed: %v", cfg["dns"])
				}
				return
			}
			dns, _ := cfg["dns"].(Doc)
			if dns["enable"] != true || !reflect.DeepEqual(dns["nameserver"], w.Forms[DNS].List("servers")) {
				t.Fatalf("missing DNS defaults: %v", dns)
			}
		})
	}
}
