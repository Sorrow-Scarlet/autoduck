package gui

import (
	"autoduck/internal/platform"
	"log/slog"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var IsGuiAlive = false
var font rl.Font

func Init() {
	// TODO: resize effect is not ideal, comment for future optimization (probably never)
	// rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(720, 480, "Autoduck")
	rl.SetWindowMinSize(680, 450)
	rl.SetTargetFPS(60)
	// disalbe esc for exit program... that's why finish edit with esc will close program...
	rl.SetExitKey(0)
	SyncValue()

	fontPath, err := platform.FindSystemFont("arial.ttf")
	if err != nil {
		slog.Error("loading arial font", "err", err)
		font = rl.GetFontDefault()
		return
	} else {
		font = rl.LoadFontEx(fontPath, 32, nil)
	}

	rl.SetTextureFilter(font.Texture, rl.FilterBilinear)
}

func Draw() {

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(getCurrentTheme().Background)
		MonitorDarkModeState()
		DrawRoot()
		rl.EndDrawing()
	}
}

func Dispose() {
	rl.UnloadFont(font)
	rl.CloseWindow()
}
