package components

import rl "github.com/gen2brain/raylib-go/raylib"

type Switch struct {
	Body      rl.Rectangle
	Indicator rl.Rectangle
	State     bool
}
