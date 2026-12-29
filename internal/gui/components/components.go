package components

import rl "github.com/gen2brain/raylib-go/raylib"

func IsClicked(r rl.Rectangle) bool {
	return IsHover(r) && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func IsHover(r rl.Rectangle) bool {
	return rl.CheckCollisionPointRec(rl.GetMousePosition(), r)
}
