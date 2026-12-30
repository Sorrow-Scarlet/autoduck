package gui

import (
	"autoduck/internal/gui/components"
	"autoduck/internal/persistence/config"
	"autoduck/internal/themechanger"
	"fmt"
	"strconv"
	"strings"

	rg "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var options = []struct {
	mode  config.AutoMode
	label string
}{
	// TODO: impl other mode in far far far far future...
	{config.BasedOnTime, "Target Time"},
	// {config.BasedOnSystem, "Follow System"},
	// {config.BasedOnPosition, "By Location"},
	{config.Off, "Turn off"},
}
var currentMode config.AutoMode

// without this state, it is ungraceful and inconvenient
// to manipulate time input box display
// learnt from AI
type TimeInputState struct {
	hourText string
	minText  string
	editHour bool
	editMin  bool
	dirty    bool
}

var sunriseState, sunsetState TimeInputState

func SyncValue() {
	themechanger.RefreshAutostartCache()
	currentMode = themechanger.GetAutoMode()
	sr := themechanger.GetSunrise()
	ss := themechanger.GetSunset()
	sunriseState = TimeInputState{
		hourText: strconv.Itoa(sr.Hour),
		minText:  strconv.Itoa(sr.Minute),
	}
	sunsetState = TimeInputState{
		hourText: strconv.Itoa(ss.Hour),
		minText:  strconv.Itoa(ss.Minute),
	}
}

func DrawPageTimeContent(container components.Box, theme *Theme) {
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

	// 1. Sunrise 时间输入框
	sunriseRow := inner.Top(34, 10)
	if t, ok := drawTimeInput(sunriseRow, "Sunrise Time:", &sunriseState, theme); ok {
		themechanger.SetSunrise(t)
	}

	// 2. Sunset 时间输入框
	sunsetRow := inner.Top(34, 10)
	if t, ok := drawTimeInput(sunsetRow, "Sunset Time:", &sunsetState, theme); ok {
		themechanger.SetSunset(t)
	}

}
func drawTimeInput(row components.Box, labelText string, state *TimeInputState, theme *Theme) (config.TimeOfDay, bool) {
	label := row.Left(105, 8)
	rl.DrawTextEx(font, labelText, rl.NewVector2(label.X, label.Y), 16, 0, theme.Foreground)

	prevEditing := state.editHour || state.editMin
	prevHourText := state.hourText
	prevMinText := state.minText

	hourBox := row.Left(56, 3)
	if rg.TextBox(hourBox.Rectangle, &state.hourText, 3, state.editHour) != 0 {
		state.editHour = !state.editHour
		if state.editHour {
			state.editMin = false
		}
	}
	colon := row.Left(12, 6)
	rl.DrawTextEx(font, ":", rl.NewVector2(colon.X+2, colon.Y+6), 20, 0, theme.Foreground)

	minBox := row.Left(56, 14)
	if rg.TextBox(minBox.Rectangle, &state.minText, 3, state.editMin) != 0 {
		state.editMin = !state.editMin
		if state.editMin {
			state.editHour = false
		}
	}
	state.hourText = keepDigits(state.hourText, 2)
	state.minText = keepDigits(state.minText, 2)

	if state.hourText != prevHourText || state.minText != prevMinText {
		state.dirty = true
	}
	editing := state.editHour || state.editMin

	t, hourOK, minOK := parseTime(state.hourText, state.minText)

	if !hourOK {
		rl.DrawRectangleLinesEx(hourBox.Rectangle, 2, rl.Red)
	}
	if !minOK {
		rl.DrawRectangleLinesEx(minBox.Rectangle, 2, rl.Red)
	}
	if !hourOK || !minOK {
		return config.TimeOfDay{}, false
	}

	committed := false
	if prevEditing && !editing && state.dirty {
		state.dirty = false
		committed = true
	}
	var hint string
	if editing || state.dirty {
		hint = fmt.Sprintf("Unsaved (%02d:%02d)", t.Hour, t.Minute)
	} else {
		hint = fmt.Sprintf("Valid (%02d:%02d), saved!", t.Hour, t.Minute)
	}
	rl.DrawTextEx(font, hint, rl.NewVector2(row.X, row.Y), 16, 0, theme.Foreground)
	return t, committed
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
			if currentMode == config.Off {
				return
			}
			themechanger.SetAutoMode(currentMode)
		}
	}
}

func drawRow(row components.Box, label string, selected bool, theme *Theme) bool {
	clicked := components.IsClicked(row.Rectangle)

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

func parseTime(hourText, minText string) (t config.TimeOfDay, hourOK, minOK bool) {
	h, errH := strconv.Atoi(hourText)
	m, errM := strconv.Atoi(minText)

	t = config.TimeOfDay{Hour: h, Minute: m}
	return t, errH == nil && config.ValidHour(h), errM == nil && config.ValidMinute(m)
}
