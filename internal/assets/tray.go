package assets

import (
	"bytes"
	"encoding/base64"
	"image/png"

	"github.com/egoist/mygo/ui"

	"clash-moon/resources"
)

// These names are also the persisted icon.* keys and the settings options.
const (
	TrayDefault = "默认图标"
	TrayProxy   = "系统代理"
	TrayTUN     = "虚拟网卡"
	TrayBoth    = "同时开启"
)

// TrayIcon is comparable so desktop sync can skip decoding unchanged images.
type TrayIcon struct {
	state  string
	custom string
}

func TrayFor(state string, fields map[string]string) TrayIcon {
	custom := fields["icon."+state]
	if state == TrayBoth {
		// Keep an explicit override, otherwise follow TUN, including its custom icon.
		state = TrayTUN
		if custom == "" {
			custom = fields["icon."+state]
		}
	}
	return TrayIcon{state: state, custom: custom}
}

func (i TrayIcon) BuiltinPNG() []byte {
	switch i.state {
	case TrayProxy:
		return resources.TrayProxyPNG
	case TrayTUN:
		return resources.TrayTUNPNG
	default:
		return resources.TrayPNG
	}
}

func (i TrayIcon) PNG() (data []byte, template bool) {
	// Settings normalizes imported images to PNG. Custom icons keep their colors.
	if i.custom != "" {
		if b, err := base64.StdEncoding.DecodeString(i.custom); err == nil {
			if _, err := png.DecodeConfig(bytes.NewReader(b)); err == nil {
				return b, false
			}
		}
	}
	return i.BuiltinPNG(), resources.TrayIsTemplate
}

// TrayImage caches just the current decoded icon for one UI surface.
type TrayImage struct {
	icon TrayIcon
	img  ui.ImageSource
}

func (c *TrayImage) Get(icon TrayIcon) ui.ImageSource {
	if c.img == nil || c.icon != icon {
		data, _ := icon.PNG()
		img, err := ui.DecodeImage(data)
		if err != nil {
			img, _ = ui.DecodeImage(icon.BuiltinPNG())
		}
		c.icon, c.img = icon, img
	}
	return c.img
}
