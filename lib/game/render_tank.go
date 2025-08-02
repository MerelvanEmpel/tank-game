package game

import (
	"fmt"
	"github.com/veandco/go-sdl2/sdl"
	"tank-game/lib/common"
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
	var err error
	c := t.color.ToSDL()
	err = renderer.SetDrawColor(c.R, c.G, c.B, c.A)
	if err != nil {
		return fmt.Errorf("failed to set draw color: %w", err)
	}

	err = renderer.FillRect(&sdl.Rect{t.x, t.y, 25, 25})
	if err != nil {
		return fmt.Errorf("failed to fill rect: %w", err)
	}

	return nil
}

func (t *TankRenderer) RenderLayer() float64 {
	return 0
}
