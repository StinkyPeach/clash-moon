package resources

import _ "embed"

//go:embed darwin/tray-macos.png
var TrayPNG []byte

const TrayIsTemplate = true
