package game

import (
	"github.com/veandco/go-sdl2/sdl"
	"tank-game/lib/common"
)

type Tank struct {
	Position       common.Vector2
	Rotation       float64
	BarrelRotation float64

	Color       common.Color
	BarrelColor common.Color

	Velocity common.Vector2
}

func NewTank(
	position common.Vector2,
	rotation float64,
	barrelRotation float64,

	color common.Color,
	barrelColor common.Color,

	velocity common.Vector2,
) *Tank {
	return &Tank{
		Position:       position,
		Rotation:       rotation,
		BarrelRotation: barrelRotation,

		Color:       color,
		BarrelColor: barrelColor,

		Velocity: velocity,
	}
}

func (t *Tank) Render(surface *sdl.Surface) {

}
