// Package kernel shares pinned release metadata between bundle-core and the
// Linux TUN verifier. Runtime verification never reads a writable manifest.
package kernel

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const Mihomo = "mihomo"

type Manifest struct {
	Name       string           `json:"name"`
	Repository string           `json:"repository"`
	Platforms  map[string]Asset `json:"platforms"`
}

type Asset struct {
	Version      string `json:"version"`
	Archive      string `json:"archive"`
	SHA256       string `json:"sha256"`
	BinarySHA256 string `json:"binarySha256,omitempty"`
}

//go:embed manifests/*.json
var manifests embed.FS

var targetName = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+$`)

func Load(id string) (Manifest, error) {
	data, err := manifests.ReadFile("manifests/" + id + ".json")
	if err != nil {
		return Manifest{}, err
	}
	return Parse(data)
}

// Parse is shared by the repository tool and the embedded runtime copy.
func Parse(data []byte) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("kernel manifest: %w", err)
	}
	if m.Name == "" || m.Repository == "" || len(m.Platforms) == 0 {
		return Manifest{}, fmt.Errorf("kernel manifest is incomplete")
	}
	for target, asset := range m.Platforms {
		if !targetName.MatchString(target) || asset.Version == "" || asset.Archive == "" || asset.SHA256 == "" ||
			(strings.HasPrefix(target, "linux/") && asset.BinarySHA256 == "") {
			return Manifest{}, fmt.Errorf("incomplete kernel manifest entry for %s", target)
		}
	}
	return m, nil
}
