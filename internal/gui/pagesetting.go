package gui

import (
	"autoduck/internal/gui/components"
	"autoduck/internal/platform"
	"autoduck/internal/themechanger"
	"log/slog"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func DrawPageSettingContent(container components.Box, theme *Theme) {
	rl.DrawRectangleRec(container.Rectangle, theme.Background)

	page := container.Pad(16)

	title := page.Top(32, 14)
	rl.DrawTextEx(font, "Settings", rl.NewVector2(title.X, title.Y), 28, 0, theme.Foreground)

	box := page.Top(130, 14)
	rl.DrawRectangleRec(box.Rectangle, theme.Box)

	inner := box.Pad(14)
	sectionTitle := inner.Top(22, 10)
	rl.DrawTextEx(font, "Startup", rl.NewVector2(sectionTitle.X, sectionTitle.Y), 18, 0, theme.Foreground)

	silentRow := inner.Top(34, 10)
	silent := themechanger.GetSilentStart()
	if drawToggleRow(silentRow, "Start silently", silent, theme) {
		themechanger.SetSilentStart(!silent)
	}

	autoRow := inner.Top(34, 10)
	auto := themechanger.IsSilentStart()
	if drawToggleRow(autoRow, "Launch at login", auto, theme) {
		var err error
		if auto {
			err = platform.UninstallAutoStart()
		} else {
			err = platform.InstallAutoStart()
		}
		if err != nil {
			slog.Error("toggling autostart", "err", err)
		}
		themechanger.RefreshAutostartCache()
	}
}

func drawToggleRow(row components.Box, label string, on bool, theme *Theme) bool {
	clicked := components.IsClicked(row.Rectangle)

	rl.DrawTextEx(font, label, rl.NewVector2(row.X, row.Y+7), 16, 0, theme.Foreground)

	drawSwitch(row, on, theme)
	return clicked
}

const switchW = 44
const switchH = 24

func drawSwitch(row components.Box, on bool, theme *Theme) {
	track := rl.Rectangle{
		X:      row.X + row.Width - switchW - 8,
		Y:      row.Y + (row.Height-switchH)/2,
		Width:  switchW,
		Height: switchH,
	}

	trackColor := theme.Button
	knobColor := theme.Foreground
	knobX := track.X + 2
	if on {
		trackColor = theme.Accent
		knobColor = theme.AccentForeground
		knobX = track.X + track.Width - 22
	}

	rl.DrawRectangleRounded(track, 0.5, 8, trackColor)
	rl.DrawCircle(int32(knobX+10), int32(track.Y+track.Height/2), 9, knobColor)
}
