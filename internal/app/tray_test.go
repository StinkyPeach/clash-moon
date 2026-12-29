package app

import (
	"bytes"
	"encoding/base64"
	"runtime"
	"testing"

	"clash-moon/resources"
)

func TestTrayIcon(t *testing.T) {
	custom := base64.StdEncoding.EncodeToString(resources.IconPNG)
	for _, tc := range []struct {
		name, saved string
		want        []byte
		template    bool
	}{
		{"custom", custom, resources.IconPNG, false},
		{"restore default", "", resources.TrayPNG, runtime.GOOS == "darwin"},
		{"invalid encoding", "!", resources.TrayPNG, runtime.GOOS == "darwin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			icon, template := trayIcon(tc.saved)
			if len(icon) == 0 || !bytes.Equal(icon, tc.want) || template != tc.template {
				t.Fatalf("unexpected tray icon (%d bytes, template=%t)", len(icon), template)
			}
		})
	}
}
