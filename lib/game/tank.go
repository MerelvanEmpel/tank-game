package game

import (
	"tank-game/lib/common"

	"github.com/jupiterrider/purego-sdl3/sdl"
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
