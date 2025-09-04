package game

import (
	"tank-game/lib/common"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type TankRenderer struct {
	x, y  int32
	color common.Color
}

func NewTankRenderer(x, y int32, color common.Color) *TankRenderer {
	return &TankRenderer{
		x:     x,
		y:     y,
		color: color,
	}
}

func (t *TankRenderer) Render(renderer *sdl.Renderer) error {
	c := t.color.ToSDL()
	sdl.SetRenderDrawColor(renderer, c.R, c.G, c.B, c.A)
	sdl.RenderFillRect(renderer, &sdl.FRect{X: float32(t.x), Y: float32(t.y), W: 25, H: 25})

	sdl.RenderDebugText(renderer, float32(t.x)+30, float32(t.y), "Hallo")

	return nil
}

func (t *TankRenderer) RenderLayer() float64 {
	return 0
}
