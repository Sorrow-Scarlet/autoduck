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

var pageNames = [...]string{"Time", "Settings"}

func DrawRoot() {
	root := components.Box{X: 0, Y: 0, Width: float32(rl.GetScreenWidth()), Height: float32(rl.GetScreenHeight())}
	activePage := pageTimer
	sidebar := root.Left(190, 0)
	drawSidebar(sidebar, &activePage)
	content := root.Pad(20)
	_ = content
	switch activePage {
	case pageTimer:

	case pageSettings:

	}

}

func drawSidebar(area components.Box, activePage *PageID) {
	rl.DrawRectangleRec(area.Rectangle, getCurrentTheme().Box)
	rl.DrawLineEx(
		rl.NewVector2(area.X+area.Width, area.Y),
		rl.NewVector2(area.X+area.Width, area.Y+area.Height),
		1,
		rl.NewColor(205, 210, 218, 255),
	)
	inner := area.Pad(4)

	for idx, name := range pageNames {
		btnBox := components.Box{X: inner.X, Y: inner.Y + float32(idx*50), Width: inner.Width, Height: 28}
		drawBtn(btnBox, name)
	}

}

func drawBtn(area components.Box, name string) {
	rl.DrawRectangleRec(area.Rectangle, getCurrentTheme().Button)
	paded := area.Pad(4)
	const fontSize = 18
	const spacing = 0
	textSize := rl.MeasureTextEx(font, name, fontSize, spacing)
	pos := rl.NewVector2(
		paded.X+(paded.Width-textSize.X)/2,
		paded.Y+(paded.Height-textSize.Y)/2,
	)
	rl.DrawTextEx(font, name, pos, fontSize, spacing, getCurrentTheme().Foreground)
}
