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
}

func drawSidebar(area components.Box, activePage *PageID) {
	rl.DrawRectangleRec(area.Rectangle, rl.NewColor(232, 236, 242, 255))
	rl.DrawLineEx(
		rl.NewVector2(area.X+area.Width, area.Y),
		rl.NewVector2(area.X+area.Width, area.Y+area.Height),
		1,
		rl.NewColor(205, 210, 218, 255),
	)
	inner := area.Pad(14)
	brand := inner.Top(44, 14)
	_ = brand
	for _, v := range pageNames {
		_ = v

	}

}
