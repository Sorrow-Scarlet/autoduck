package gui

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

var IsGuiAlive = false

func Init() {
	// TODO: resize effect is not ideal, comment for future optimization (probably never)
	// rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(720, 480, "Autoduck")
	rl.SetWindowMinSize(680, 450)
	rl.SetTargetFPS(60)

}

func Draw() {

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)
		DrawRoot()
		rl.EndDrawing()
	}
}

func Dispose() {
	rl.CloseWindow()

}
