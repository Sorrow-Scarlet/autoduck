package gui

import (
	"autoduck/internal/platform"
	"log/slog"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var isDarkMode = false

// will modify isDarkMode, pure effect
func MonitorDarkModeState() {
	result, err := platform.GetThemeState()
	if err != nil {
		slog.Error("gui: getting theme state", "err", err)
		return
	}
	isDarkMode = result
}

func init() {
	r, g, b, err := platform.GetAccentColor()
	if err != nil {
		slog.Error("gui: getting accent color", "err", err)
		return
	}
	c := translateColor(r, g, b)
	DarkTheme.Accent = c
	LightTheme.Accent = c
}
func translateColor(r, g, b uint8) rl.Color {
	return rl.NewColor(r, g, b, 255)
}

type Theme struct {
	Foreground       rl.Color
	Background       rl.Color
	Button           rl.Color
	Box              rl.Color
	Accent           rl.Color
	AccentForeground rl.Color
}

func getCurrentTheme() *Theme {
	if isDarkMode {
		return &DarkTheme
	}
	return &LightTheme
}

var LightTheme = Theme{
	Foreground:       rl.Color{R: 46, G: 46, B: 46, A: 255},    // 墨韵黑 #2E2E2E
	Background:       rl.Color{R: 242, G: 243, B: 244, A: 255}, // 霜白   #F2F3F4
	Button:           rl.Color{R: 205, G: 209, B: 211, A: 255}, // 银鱼白 #CDD1D3
	Box:              rl.Color{R: 226, G: 225, B: 228, A: 255}, // 芡食白 #E2E1E4
	Accent:           rl.Color{R: 94, G: 121, B: 135, A: 255},  // 淡蓝灰 #5E7987 备选
	AccentForeground: rl.Color{R: 242, G: 243, B: 244, A: 255},
}

var DarkTheme = Theme{
	Foreground:       rl.Color{R: 241, G: 240, B: 237, A: 255}, // 银白   #F1F0ED
	Background:       rl.Color{R: 29, G: 27, B: 28, A: 255},    // 墨色   #1D1B1C
	Button:           rl.Color{R: 71, G: 75, B: 76, A: 255},    // 黄昏灰 #474B4C
	Box:              rl.Color{R: 46, G: 46, B: 46, A: 255},    // 墨韵黑 #2E2E2E
	Accent:           rl.Color{R: 112, G: 128, B: 144, A: 255}, // 烟青   #708090 备选
	AccentForeground: rl.Color{R: 242, G: 243, B: 244, A: 255},
}
