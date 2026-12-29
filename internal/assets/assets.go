package assets

import (
	_ "embed"
	"encoding/json"
	"log"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/resources"
)

//go:embed mountains.svg
var art []byte

//go:embed symbols.json
var symbols []byte

var (
	Cat, _      = ui.DecodeImage(resources.IconPNG)
	TrayIcon, _ = ui.DecodeImage(resources.TrayPNG)
	Peaks       = ui.MustParseSVG(art)
	Glyphs      = map[string]*ui.SVG{}
)

func init() {
	var data map[string]string
	if err := json.Unmarshal(symbols, &data); err != nil {
		panic(err)
	}
	for name, path := range data {
		Glyphs[name] = ui.MustParseSVG([]byte(path))
	}
}

// Subsets of Noto Sans SC and TC covering the application catalog. User data
// outside the subsets continues through the platform's normal font fallback.
//
//go:embed fonts/sc.ttf
var fontSC []byte

//go:embed fonts/tc.ttf
var fontTC []byte

// Minimal Linux desktops in particular may have no CJK fonts for profile
// names or the editor. Keep the full set of Han glyphs in one regular face.
//
//go:embed fonts/fallback.ttf
var fallbackFont []byte

var ScFamily, TcFamily string

func hasCJKFont() bool {
	for _, family := range ui.FontFamilies() {
		switch family.Name {
		case "Microsoft YaHei", "Microsoft YaHei UI", "Microsoft JhengHei", "PingFang SC", "PingFang TC",
			"Noto Sans CJK SC", "Noto Sans CJK TC", "Noto Sans SC", "Noto Sans TC", "Source Han Sans SC":
			return true
		}
	}
	return false
}

func init() {
	register := func(data []byte, name string) string {
		if err := ui.RegisterFont(data, name); err != nil {
			log.Printf("Cannot register %s: %v", name, err)
			return ""
		}
		return name
	}
	if !hasCJKFont() {
		register(fallbackFont, "")
	}
	ScFamily = register(fontSC, "Moon UI SC")
	TcFamily = register(fontTC, "Moon UI TC")
}

func Family() string {
	c := ui.Current()
	if c.Locale() == "zh-Hant" && TcFamily != "" {
		return TcFamily
	}
	return ScFamily
}

func CodeFamily() string {
	switch runtime.GOOS {
	case "windows":
		return "Consolas"
	case "darwin":
		return "Menlo"
	default:
		return "monospace"
	}
}

// Measure with the same family and weight as the final wordmark, including
// when the OS has to substitute a font. Leave room for fractional scaling.
func BrandSize(available float32) float32 {
	c := ui.Current()
	for size := float32(20); size > 12; size-- {
		if c.ShapeText("Clash Moon", s.Of(s.FontWeight(650), s.Font(Family()), s.FontSize(size)), 0).Width+2 <= available {
			return size
		}
	}
	return 12
}
