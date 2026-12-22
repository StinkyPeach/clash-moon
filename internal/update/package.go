// Package update describes the Linux packages attached to a MyGo release.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

type Package struct {
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Signature string `json:"signature"`
}

// Keep release filenames independent of GitHub's normalization of '~'.
// The package manager still sees the original version, e.g. 1.0.0~rc.1.
func Filename(version, target, kind string) string {
	arch := strings.TrimPrefix(target, "linux-")
	v := strings.ReplaceAll(version, "-", ".")
	switch kind {
	case "deb":
		return "clash-moon_" + v + "_" + arch + ".deb"
	case "rpm":
		machine := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch]
		return "clash-moon-" + v + "-1." + machine + ".rpm"
	}
	return ""
}

func (p Package) Statement(app, target, version, kind string) []byte {
	return fmt.Appendf(nil, "clash-moon-package-v1\napp %s\ntarget %s\nversion %s\nkind %s\nsize %d\nsha256 %s\n",
		app, target, version, kind, p.Size, p.SHA256)
}

func (p Package) Valid(key ed25519.PublicKey, app, target, version, kind string) bool {
	digest, err := hex.DecodeString(p.SHA256)
	if err != nil || len(digest) != sha256.Size || p.Size <= 0 || p.Size > 1<<30 || len(key) != ed25519.PublicKeySize {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(p.Signature)
	return err == nil && ed25519.Verify(key, p.Statement(app, target, version, kind), sig)
}
