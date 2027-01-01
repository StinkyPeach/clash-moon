//go:build !darwin

package resources

import _ "embed"

//go:embed tray.png
var TrayPNG []byte

//go:embed tray-proxy.png
var TrayProxyPNG []byte

//go:embed tray-tun.png
var TrayTUNPNG []byte

const TrayIsTemplate = false
