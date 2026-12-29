// Package resources embeds the small window and tray icons used at runtime.
package resources

import _ "embed"

//go:embed runtime-icon.png
var IconPNG []byte
