package game

import (
	"math"
	"tank-game/lib/common"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type Projectile struct {
	Position common.Vector2
	Velocity common.Vector2
	Damage   int
	Speed    float64

	// Owner reference (to prevent self-damage)
	OwnerTank *Tank

	// State
	IsActive    bool
	Lifetime    float64
	MaxLifetime float64
}

func NewProjectile(startPos common.Vector2, direction float64, damage int, owner *Tank) *Projectile {
	speed := 400.0

	return &Projectile{
		Position: startPos,
		Velocity: common.Vector2{
			X: math.Cos(direction) * speed,
			Y: math.Sin(direction) * speed,
		},
		Damage:      damage,
		Speed:       speed,
		OwnerTank:   owner,
		IsActive:    true,
		Lifetime:    0,
		MaxLifetime: 5.0, // 5 seconds max lifetime
	}
}

func (p *Projectile) Update(deltaTime float64) {
	if !p.IsActive {
		return
	}

	// Update position
	p.Position.X += p.Velocity.X * deltaTime
	p.Position.Y += p.Velocity.Y * deltaTime

	// Update lifetime
	p.Lifetime += deltaTime
	if p.Lifetime >= p.MaxLifetime {
		p.IsActive = false
	}
}

func (p *Projectile) CheckCollisionWithTank(tank *Tank) bool {
	if !p.IsActive || !tank.IsAlive || tank == p.OwnerTank {
		return false
	}

	// Simple circle collision detection
	tankRadius := 15.0
	projectileRadius := 2.0

	tankPos := tank.GetPosition()
	dx := p.Position.X - tankPos.X
	dy := p.Position.Y - tankPos.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	return distance <= (tankRadius + projectileRadius)
}

func (p *Projectile) CheckBounds(width, height float64) {
	if p.Position.X < 0 || p.Position.X > width ||
		p.Position.Y < 0 || p.Position.Y > height {
		p.IsActive = false
	}
}

func (p *Projectile) Render(surface *sdl.Surface) {
	// Render projectile as a small circle/dot
}
