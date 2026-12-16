package components

import rl "github.com/gen2brain/raylib-go/raylib"

type Box struct {
	rl.Rectangle
}

func (b Box) Pad(all float32) Box {
	return b.PadXY(all, all)
}

func (b Box) PadXY(x, y float32) Box {
	b.X += x
	b.Y += y
	b.Width -= x * 2
	b.Height -= y * 2
	return b
}

func (b *Box) Top(h, gap float32) Box {
	out := Box{rl.NewRectangle(b.X, b.Y, b.Width, h)}
	b.Y += h + gap
	b.Height -= h + gap
	return out
}

func (b *Box) Bottom(h, gap float32) Box {
	out := Box{rl.NewRectangle(b.X, b.Y+b.Height-h, b.Width, h)}
	b.Height -= h + gap
	return out
}

func (b *Box) Left(w, gap float32) Box {
	out := Box{rl.NewRectangle(b.X, b.Y, w, b.Height)}
	b.X += w + gap
	b.Width -= w + gap
	return out
}

func (b *Box) Right(w, gap float32) Box {
	out := Box{rl.NewRectangle(b.X+b.Width-w, b.Y, w, b.Height)}
	b.Width -= w + gap
	return out
}

func (b Box) Cols(n int, gap float32) []Box {
	w := (b.Width - gap*float32(n-1)) / float32(n)
	cols := make([]Box, n)
	for i := range n {
		cols[i] = Box{rl.NewRectangle(b.X+float32(i)*(w+gap), b.Y, w, b.Height)}
	}
	return cols
}
