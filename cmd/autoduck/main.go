// Package autoduck is entry of real program
package autoduck

import (
	"autoduck/internal/gui"
	"autoduck/internal/persistence"
	"autoduck/internal/themechanger"
)

var AppName = "autoduck"

func Run() {
	cfg := persistence.Init(AppName)
	themechanger.Init(cfg)
	gui.Init()
	defer gui.Dispose()
	gui.Draw()
}
