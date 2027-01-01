package app

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"runtime"
	"testing"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/pages"
	"clash-moon/resources"
)

func TestTrayIcon(t *testing.T) {
	template := runtime.GOOS == "darwin"
	custom := base64.StdEncoding.EncodeToString(resources.IconPNG)
	override := base64.StdEncoding.EncodeToString(resources.TrayProxyPNG)
	for _, tc := range []struct {
		name       string
		proxy, tun bool
		fields     config.Fields
		want       []byte
		template   bool
	}{
		{"default", false, false, nil, resources.TrayPNG, template},
		{"proxy", true, false, nil, resources.TrayProxyPNG, template},
		{"tun", false, true, nil, resources.TrayTUNPNG, template},
		{"both", true, true, nil, resources.TrayTUNPNG, template},
		{"custom default", false, false, config.Fields{"icon.默认图标": custom}, resources.IconPNG, false},
		{"custom proxy", true, false, config.Fields{"icon.系统代理": custom}, resources.IconPNG, false},
		{"custom tun", false, true, config.Fields{"icon.虚拟网卡": custom}, resources.IconPNG, false},
		{"inherit tun", true, true, config.Fields{"icon.系统代理": override, "icon.虚拟网卡": custom}, resources.IconPNG, false},
		{"override both", true, true, config.Fields{"icon.虚拟网卡": custom, "icon.同时开启": override}, resources.TrayProxyPNG, false},
		{"invalid encoding", true, false, config.Fields{"icon.系统代理": "!"}, resources.TrayProxyPNG, template},
		{"invalid image", false, true, config.Fields{"icon.虚拟网卡": "YWJj"}, resources.TrayTUNPNG, template},
	} {
		t.Run(tc.name, func(t *testing.T) {
			icon, template := assets.TrayFor(trayName(tc.proxy, tc.tun), tc.fields).PNG()
			if len(icon) == 0 || !bytes.Equal(icon, tc.want) || template != tc.template {
				t.Fatalf("unexpected tray icon (%d bytes, template=%t)", len(icon), template)
			}
		})
	}
}

func TestTrayIconChanges(t *testing.T) {
	f := config.Fields{}
	idle := assets.TrayFor(trayName(false, false), f)
	proxy := assets.TrayFor(trayName(true, false), f)
	tun := assets.TrayFor(trayName(false, true), f)
	both := func() assets.TrayIcon { return assets.TrayFor(trayName(true, true), f) }
	if idle == proxy || idle == tun || proxy == tun || tun != both() {
		t.Fatal("the tray cache must distinguish the three built-in modes")
	}
	f["icon.虚拟网卡"] = base64.StdEncoding.EncodeToString(resources.IconPNG)
	inherited := both()
	f["icon.同时开启"] = base64.StdEncoding.EncodeToString(resources.TrayProxyPNG)
	if both() == inherited {
		t.Fatal("a separate custom icon must override TUN")
	}
	delete(f, "icon.同时开启")
	if both() != inherited {
		t.Fatal("restoring both should reveal the custom TUN icon")
	}
	delete(f, "icon.虚拟网卡")
	if both() != tun || both() == inherited {
		t.Fatal("restoring TUN should also restore the built-in icon for both")
	}
}

func TestMeterTracksTrayIconWhenIdle(t *testing.T) {
	h := &Host{State: pages.New(config.Defaults())}
	f := config.Fields{}
	f.Flag("hideTray", true)
	h.Saved.Forms[config.App] = f
	h.Saved.Enabled = map[string]bool{}
	check := func(want []byte) {
		t.Helper()
		got, _ := h.reading().icon.PNG()
		if !bytes.Equal(got, want) {
			t.Fatalf("wrong floating icon for %s", h.trayState())
		}
	}
	check(resources.TrayPNG)
	h.Saved.Enabled[config.System] = true
	check(resources.TrayProxyPNG)
	h.Saved.Enabled[config.TUN] = true
	check(resources.TrayTUNPNG)
	f["icon.虚拟网卡"] = base64.StdEncoding.EncodeToString(resources.IconPNG)
	check(resources.IconPNG)
	f["icon.同时开启"] = base64.StdEncoding.EncodeToString(resources.TrayPNG)
	check(resources.TrayPNG)
	h.Saved.Enabled[config.System] = false
	check(resources.IconPNG)
	delete(f, "icon.虚拟网卡")
	check(resources.TrayTUNPNG)
}

func TestEmbeddedTrayIcons(t *testing.T) {
	w, h := 128, 128
	if runtime.GOOS == "darwin" {
		w, h = 38, 36
	}
	seen := map[string]bool{}
	for _, data := range [][]byte{resources.TrayPNG, resources.TrayProxyPNG, resources.TrayTUNPNG} {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != w || img.Bounds().Dy() != h || seen[string(data)] {
			t.Fatalf("expected three distinct %dx%d tray icons", w, h)
		}
		seen[string(data)] = true
		// The cat extends through the bottom edge, including the rounded corners.
		if runtime.GOOS != "darwin" {
			for x := 0; x < w; x++ {
				r, g, b, a := img.At(x, h-1).RGBA()
				if max(r, g, b) > a/10 || (x == w/2 && a < 0xd000) {
					t.Fatalf("unexpected rim or gap at bottom edge x=%d: %v", x, img.At(x, h-1))
				}
			}
		}
	}
}

func TestTrayIconsShareProxyTemplate(t *testing.T) {
	eyes := image.Rect(24, 72, 100, 116)
	if resources.TrayIsTemplate {
		eyes = image.Rect(7, 17, 32, 31)
	}
	decode := func(data []byte) image.Image {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	master := decode(resources.TrayProxyPNG)
	for name, data := range map[string][]byte{"default": resources.TrayPNG, "tun": resources.TrayTUNPNG} {
		img := decode(data)
		for y := range master.Bounds().Dy() {
			for x := range master.Bounds().Dx() {
				r, g, b, a := master.At(x, y).RGBA()
				rr, gg, bb, aa := img.At(x, y).RGBA()
				eye := image.Pt(x, y).In(eyes)
				if a != aa && !(resources.TrayIsTemplate && eye) {
					t.Fatalf("%s changed the template opacity at (%d,%d)", name, x, y)
				}
				// Only the sky changes color. Mixed edge pixels take on the new sky.
				fur := max(r, g, b) <= 8*a/255
				moon := r >= 248*a/255 && g >= 240*a/255 && b >= 220*a/255
				if !eye && a > 0xf000 && (fur || moon) && (r != rr || g != gg || b != bb) {
					t.Fatalf("%s changed the cat or moon at (%d,%d)", name, x, y)
				}
			}
		}
	}
}
