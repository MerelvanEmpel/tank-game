package game

import (
	"math"
	"tank-game/lib/common"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type Tank struct {
	Position common.Vector2
	Rotation float64

	Color common.Color

	Velocity common.Vector2

	// Game properties (private to prevent AI tampering)
	health           int
	maxHealth        int
	Speed            float64
	ViewRange        float64
	projectileDamage int

	// Physics (private to prevent AI tampering)
	maxSpeed      float64
	Acceleration  float64
	RotationSpeed float64

	// State
	IsAlive bool

	// Firing system (private to prevent AI tampering)
	fireCooldown    float64
	maxFireCooldown float64
}

func NewTank(position common.Vector2, color common.Color) *Tank {
	return &Tank{
		Position: position,
		Rotation: 0,

		Color: color,

		Velocity: common.Vector2{X: 0, Y: 0},

		// Default game properties
		health:           100,
		maxHealth:        100,
		Speed:            100,
		ViewRange:        200,
		projectileDamage: 5,

		// Default physics
		maxSpeed:      150,
		Acceleration:  300,
		RotationSpeed: 3.14159, // 180 degrees per second

		IsAlive: true,

		// Firing system
		fireCooldown:    0,
		maxFireCooldown: 0.5, // 0.5 seconds between shots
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
	if t.fireCooldown > 0 {
		t.fireCooldown -= deltaTime
		if t.fireCooldown < 0 {
			t.fireCooldown = 0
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
	if speed > t.maxSpeed {
		t.Velocity.X = (t.Velocity.X / speed) * t.maxSpeed
		t.Velocity.Y = (t.Velocity.Y / speed) * t.maxSpeed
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
	if speed > t.maxSpeed {
		t.Velocity.X = (t.Velocity.X / speed) * t.maxSpeed
		t.Velocity.Y = (t.Velocity.Y / speed) * t.maxSpeed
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

func (t *Tank) TakeDamage(damage int) {
	if !t.IsAlive {
		return
	}

	t.health -= damage
	if t.health <= 0 {
		t.health = 0
		t.IsAlive = false
	}
}

func (t *Tank) GetBarrelEnd() common.Vector2 {
	barrelLength := 25.0
	return common.Vector2{
		X: t.Position.X + math.Cos(t.Rotation)*barrelLength,
		Y: t.Position.Y + math.Sin(t.Rotation)*barrelLength,
	}
}

func (t *Tank) CanFire() bool {
	return t.IsAlive && t.fireCooldown <= 0
}

func (t *Tank) StartFireCooldown() {
	t.fireCooldown = t.maxFireCooldown
}

// Getter methods for read-only access to private fields
func (t *Tank) GetHealth() int {
	return t.health
}

func (t *Tank) GetMaxHealth() int {
	return t.maxHealth
}

func (t *Tank) GetProjectileDamage() int {
	return t.projectileDamage
}

func (t *Tank) GetMaxSpeed() float64 {
	return t.maxSpeed
}

func (t *Tank) GetFireCooldown() float64 {
	return t.fireCooldown
}

func (t *Tank) GetMaxFireCooldown() float64 {
	return t.maxFireCooldown
}

func (t *Tank) Render(surface *sdl.Surface) {

}
