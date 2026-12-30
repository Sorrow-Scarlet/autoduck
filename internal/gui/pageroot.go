package gui

import (
	"autoduck/internal/gui/components"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type PageID int

const (
	pageTimer PageID = iota
	pageSettings
)

var pageNames = [...]string{"Timer", "Settings"}
var activePage = pageTimer

func DrawRoot() {
	width := rl.GetScreenWidth()
	height := rl.GetScreenHeight()
	root := components.Box{X: 0, Y: 0, Width: float32(width), Height: float32(height)}
	sidebar := root.Left(float32(width)/4, 0)
	drawSidebar(sidebar, &activePage)
	content := root.Pad(20)
	theme := getCurrentTheme()
	switch activePage {
	case pageTimer:
		DrawPageTimeContent(content, theme)
	case pageSettings:
		DrawPageSettingContent(content, theme)
	}

}

func drawSidebar(area components.Box, activePage *PageID) {
	rl.DrawRectangleRec(area.Rectangle, getCurrentTheme().Background)
	rl.DrawLineEx(
		rl.NewVector2(area.X+area.Width, area.Y),
		rl.NewVector2(area.X+area.Width, area.Y+area.Height),
		1,
		getCurrentTheme().Box,
	)
	inner := area.Pad(4)

	for idx, name := range pageNames {
		page := PageID(idx)
		btnBox := components.Box{X: inner.X, Y: inner.Y + float32(idx*50), Width: inner.Width, Height: 48}
		if components.IsClicked(btnBox.Rectangle) {
			*activePage = page
		}
		isActive := *activePage == page
		drawBtn(btnBox, name, isActive)
	}

}

func drawBtn(area components.Box, name string, active bool) {
	theme := getCurrentTheme()
	bg := theme.Button
	textC := theme.Foreground
	if active {
		bg = theme.Accent
		textC = theme.AccentForeground
	}
	rl.DrawRectangleRec(area.Rectangle, bg)
	paded := area.Pad(4)
	const fontSize = 18
	const spacing = 0
	textSize := rl.MeasureTextEx(font, name, fontSize, spacing)
	pos := rl.NewVector2(
		paded.X+(paded.Width-textSize.X)/2,
		paded.Y+(paded.Height-textSize.Y)/2,
	)
	rl.DrawTextEx(font, name, pos, fontSize, spacing, textC)
}
