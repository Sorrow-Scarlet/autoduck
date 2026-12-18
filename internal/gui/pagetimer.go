package gui

import (
	"autoduck/internal/gui/components"
	"autoduck/internal/themechanger"
	"fmt"
	"strconv"
	"strings"

	rg "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var options = []struct {
	mode  themechanger.AutoMode
	label string
}{
	{themechanger.BasedOnTime, "Target Time"},
	{themechanger.BasedOnSystem, "Follow System"},
	{themechanger.BasedOnPosition, "By Location"},
}
var currentMode = themechanger.GetAutoMode()

var (
	hourText = strconv.Itoa(themechanger.GetHour())
	minText  = strconv.Itoa(themechanger.GetMinute())
	editHour = false
	editMin  = false
)

func DrawPageTimeContent(container components.Box) {
	theme := getCurrentTheme()
	rl.DrawRectangleRec(container.Rectangle, theme.Background)

	page := container.Pad(16)

	title := page.Top(32, 14)
	rl.DrawTextEx(font, "Time", rl.NewVector2(title.X, title.Y), 28, 0, theme.Foreground)

	modeBox := page.Top(154, 14)
	drawModeSwitch(modeBox, theme)

	timerBox := page.Top(130, 0)
	drawTimer(timerBox, theme)
}

func drawTimer(container components.Box, theme *Theme) {
	rl.DrawRectangleRec(container.Rectangle, theme.Box)

	inner := container.Pad(14)
	title := inner.Top(22, 10)
	rl.DrawTextEx(font, "Target Time (24h)", rl.NewVector2(title.X, title.Y), 18, 0, theme.Foreground)

	row := inner.Top(34, 10)
	label := row.Left(55, 8)
	rl.DrawTextEx(font, "Time:", rl.NewVector2(label.X, label.Y), 16, 0, theme.Foreground)

	hourBox := row.Left(56, 3)

	if rg.TextBox(hourBox.Rectangle, &hourText, 3, editHour) != 0 {
		editHour = !editHour
	}

	colon := row.Left(12, 6)
	rl.DrawTextEx(font, ":", rl.NewVector2(colon.X+2, colon.Y+6), 20, 0, theme.Foreground)

	minBox := row.Left(56, 14)
	if rg.TextBox(minBox.Rectangle, &minText, 3, editMin) != 0 {
		editMin = !editMin
	}

	hourText = keepDigits(hourText, 2)
	minText = keepDigits(minText, 2)

	h, errH := strconv.Atoi(hourText)
	m, errM := strconv.Atoi(minText)
	hourValid := errH == nil && h >= 0 && h <= 24
	minValid := errM == nil && m >= 0 && m <= 59
	if h == 24 && m > 0 {
		minValid = false
	}

	if !hourValid {
		rl.DrawRectangleLinesEx(hourBox.Rectangle, 2, rl.Red)
	}
	if !minValid {
		rl.DrawRectangleLinesEx(minBox.Rectangle, 2, rl.Red)
	}

	// validate and set time, with hints
	if hourValid && minValid {
		if h != themechanger.GetHour() {
			themechanger.SetHour(h)
		}
		if m != themechanger.GetMinute() {
			themechanger.SetMinute(m)
		}
		hint := fmt.Sprintf("Valid (%02d:%02d), saved!", h, m)
		rl.DrawTextEx(font, hint, rl.NewVector2(row.X, row.Y), 16, 0, theme.Foreground)
	}
}

func drawModeSwitch(container components.Box, theme *Theme) {

	rl.DrawRectangleRec(container.Rectangle, theme.Box)

	inner := container.Pad(14)
	title := inner.Top(22, 10)
	rl.DrawTextEx(font, "Switch Mode", rl.NewVector2(title.X, title.Y), 18, 0, theme.Foreground)

	for _, option := range options {
		row := inner.Top(26, 6)
		if drawRow(row, option.label, currentMode == option.mode, theme) {
			currentMode = option.mode
			themechanger.SetAutoMode(currentMode)
		}
	}
}

func drawRow(row components.Box, label string, selected bool, theme *Theme) bool {
	clicked := rl.CheckCollisionPointRec(rl.GetMousePosition(), row.Rectangle) && rl.IsMouseButtonPressed(rl.MouseButtonLeft)

	circleArea := row.Left(22, 8)
	cx := int32(circleArea.X + 10)
	cy := int32(circleArea.Y + row.Height/2)

	rl.DrawCircleLines(cx, cy, 8, theme.Foreground)
	if selected {
		rl.DrawCircle(cx, cy, 4, theme.Accent)
	}
	rl.DrawTextEx(font, label, rl.NewVector2(row.X, row.Y+4), 16, 0, theme.Foreground)
	return clicked
}

func keepDigits(s string, maxLen int) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
			if b.Len() >= maxLen {
				break
			}
		}
	}
	return b.String()
}
