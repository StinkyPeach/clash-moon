//go:build !darwin

package resources

import _ "embed"

//go:embed tray.png
var TrayPNG []byte

const TrayIsTemplate = false
