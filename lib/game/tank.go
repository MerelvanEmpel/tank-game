package game

import (
	"math"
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

	// Game properties
	Health           int
	MaxHealth        int
	Speed            float64
	ViewRange        float64
	ProjectileDamage int

	// Physics
	MaxSpeed      float64
	Acceleration  float64
	RotationSpeed float64

	// State
	IsAlive bool

	// Firing system
	FireCooldown    float64
	MaxFireCooldown float64
}

func NewTank(position common.Vector2, color common.Color) *Tank {
	return &Tank{
		Position:       position,
		Rotation:       0,
		BarrelRotation: 0,

		Color:       color,
		BarrelColor: color,

		Velocity: common.Vector2{X: 0, Y: 0},

		// Default game properties
		Health:           100,
		MaxHealth:        100,
		Speed:            100,
		ViewRange:        200,
		ProjectileDamage: 5,

		// Default physics
		MaxSpeed:      150,
		Acceleration:  300,
		RotationSpeed: 3.14159, // 180 degrees per second

		IsAlive: true,

		// Firing system
		FireCooldown:    0,
		MaxFireCooldown: 0.5, // 0.5 seconds between shots
	}
}

func (t *Tank) Update(deltaTime float64) {
	if !t.IsAlive {
		return
	}

	// Update position based on velocity
	t.Position.X += t.Velocity.X * deltaTime
	t.Position.Y += t.Velocity.Y * deltaTime

	// Apply friction
	friction := 0.9
	t.Velocity.X *= friction
	t.Velocity.Y *= friction

	// Update fire cooldown
	if t.FireCooldown > 0 {
		t.FireCooldown -= deltaTime
		if t.FireCooldown < 0 {
			t.FireCooldown = 0
		}
	}
}

func (t *Tank) MoveForward(deltaTime float64) {
	if !t.IsAlive {
		return
	}

	// Calculate forward direction
	dx := math.Cos(t.Rotation)
	dy := math.Sin(t.Rotation)

	// Apply acceleration in forward direction
	t.Velocity.X += dx * t.Acceleration * deltaTime
	t.Velocity.Y += dy * t.Acceleration * deltaTime

	// Limit to max speed
	speed := math.Sqrt(t.Velocity.X*t.Velocity.X + t.Velocity.Y*t.Velocity.Y)
	if speed > t.MaxSpeed {
		t.Velocity.X = (t.Velocity.X / speed) * t.MaxSpeed
		t.Velocity.Y = (t.Velocity.Y / speed) * t.MaxSpeed
	}
}

func (t *Tank) MoveBackward(deltaTime float64) {
	if !t.IsAlive {
		return
	}

	// Calculate backward direction
	dx := -math.Cos(t.Rotation)
	dy := -math.Sin(t.Rotation)

	// Apply acceleration in backward direction (slower)
	backwardMultiplier := 0.5
	t.Velocity.X += dx * t.Acceleration * backwardMultiplier * deltaTime
	t.Velocity.Y += dy * t.Acceleration * backwardMultiplier * deltaTime

	// Limit to max speed
	speed := math.Sqrt(t.Velocity.X*t.Velocity.X + t.Velocity.Y*t.Velocity.Y)
	if speed > t.MaxSpeed {
		t.Velocity.X = (t.Velocity.X / speed) * t.MaxSpeed
		t.Velocity.Y = (t.Velocity.Y / speed) * t.MaxSpeed
	}
}

func (t *Tank) TurnLeft(deltaTime float64) {
	if !t.IsAlive {
		return
	}
	t.Rotation -= t.RotationSpeed * deltaTime
}

func (t *Tank) TurnRight(deltaTime float64) {
	if !t.IsAlive {
		return
	}
	t.Rotation += t.RotationSpeed * deltaTime
}

func (t *Tank) TurnBarrelLeft(deltaTime float64) {
	if !t.IsAlive {
		return
	}
	t.BarrelRotation -= t.RotationSpeed * deltaTime
}

func (t *Tank) TurnBarrelRight(deltaTime float64) {
	if !t.IsAlive {
		return
	}
	t.BarrelRotation += t.RotationSpeed * deltaTime
}

func (t *Tank) TakeDamage(damage int) {
	if !t.IsAlive {
		return
	}

	t.Health -= damage
	if t.Health <= 0 {
		t.Health = 0
		t.IsAlive = false
	}
}

func (t *Tank) GetBarrelEnd() common.Vector2 {
	barrelLength := 25.0
	return common.Vector2{
		X: t.Position.X + math.Cos(t.Rotation+t.BarrelRotation)*barrelLength,
		Y: t.Position.Y + math.Sin(t.Rotation+t.BarrelRotation)*barrelLength,
	}
}

func (t *Tank) CanFire() bool {
	return t.IsAlive && t.FireCooldown <= 0
}

func (t *Tank) StartFireCooldown() {
	t.FireCooldown = t.MaxFireCooldown
}

func (t *Tank) Render(surface *sdl.Surface) {

}
