package resources

import _ "embed"

//go:embed darwin/tray-macos.png
var TrayPNG []byte

//go:embed darwin/tray-macos-proxy.png
var TrayProxyPNG []byte

//go:embed darwin/tray-macos-tun.png
var TrayTUNPNG []byte

const TrayIsTemplate = true
