package tui

import (
	"image/color"
	"math"
)

// theme is the interface palette for the terminal's background. The warm tones follow
// the web page and the emblem: maple orange, cream and brown. Nothing paints the
// terminal's own background; the command line and the selected row are a shade off
// whatever the terminal shows.
type theme struct {
	dark bool
	bg   color.RGBA // the terminal's background, as it reported it (or the usual one)

	ink, ink2, ink3, ink4 color.RGBA // text, strongest to faintest
	rule, field, select_  color.RGBA
	accent, accentHi      color.RGBA
	good, warn, bad, sky  color.RGBA
}

func rgb(hex uint32) color.RGBA {
	return color.RGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 0xff}
}

// mix blends a towards b by t (0 = a, 1 = b).
func mix(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{R: l(a.R, b.R), G: l(a.G, b.G), B: l(a.B, b.B), A: 0xff}
}

func luminance(c color.RGBA) float64 {
	lin := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// defaultBackground is what Windows Terminal and the console show when the terminal does not say.
var defaultBackground = rgb(0x0c0c0c)

func newTheme(bg color.Color) theme {
	b := defaultBackground
	if bg != nil {
		r, g, bl, _ := bg.RGBA()
		b = color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: 0xff}
	}
	if luminance(b) > 0.4 {
		t := theme{
			dark: false, bg: b,
			ink: rgb(0x45372b), ink2: rgb(0x6e5e4f), ink3: rgb(0x998877), ink4: rgb(0xc3b4a1),
			accent: rgb(0xc76e22), accentHi: rgb(0xa9581a),
			good: rgb(0x3f8f5f), warn: rgb(0xa86f0e), bad: rgb(0xc24a45), sky: rgb(0x3e6fc4),
		}
		t.rule = mix(b, t.ink, 0.14)
		t.field = mix(b, rgb(0xc76e22), 0.08)
		t.select_ = mix(b, rgb(0xc76e22), 0.16)
		return t
	}
	t := theme{
		dark: true, bg: b,
		ink: rgb(0xefe3d3), ink2: rgb(0xc2b3a2), ink3: rgb(0x8f7f70), ink4: rgb(0x5e5148),
		accent: rgb(0xe8a25b), accentHi: rgb(0xf5c07f),
		good: rgb(0x93d3a2), warn: rgb(0xedc16b), bad: rgb(0xf0948a), sky: rgb(0x9dbdf2),
	}
	t.rule = mix(b, t.ink, 0.15)
	t.field = mix(b, rgb(0xf5c07f), 0.08)
	t.select_ = mix(b, rgb(0xf5c07f), 0.16)
	return t
}

func (t theme) pen(c color.RGBA) pen { return pen{fg: c} }

// glyphs are the decorations that are not plain ASCII. Classic Windows consoles on
// Chinese, Japanese and Korean code pages draw such "ambiguous" characters two cells
// wide, which would break every column, so they get ASCII instead (see asciiOnly).
type glyphs struct {
	sep, dot, ring, prompt, rule string
	up, down, more, mark         string
	spinner                      []string
	bars                         []string // eighth blocks for the activity chart; nil draws whole cells
}

func newGlyphs(ascii bool) glyphs {
	if ascii {
		return glyphs{sep: " | ", dot: "*", ring: "o", prompt: ">", rule: "-", up: "Up", down: "Dn", more: "...", spinner: []string{"|", "/", "-", "\\"}}
	}
	return glyphs{
		sep: " · ", dot: "●", ring: "○", prompt: "›", rule: "─", up: "↑", down: "↓", more: "…", mark: "▔",
		spinner: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		bars:    []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"},
	}
}
