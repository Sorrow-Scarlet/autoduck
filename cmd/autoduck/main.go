// Package autoduck is entry of real program
package autoduck

import "autoduck/internal/gui"

func Run() {
	gui.Init()
	defer gui.Dispose()
	gui.Draw()
}
