package game

import (
	"fmt"
	"math"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type GameStateRenderer struct {
	gameState *GameState
}

func NewGameStateRenderer(gameState *GameState) *GameStateRenderer {
	return &GameStateRenderer{
		gameState: gameState,
	}
}

func (gsr *GameStateRenderer) Render(renderer *sdl.Renderer) error {
	// Render tanks
	for i, tank := range gsr.gameState.Tanks {
		if !tank.IsAlive {
			continue
		}
		
		err := gsr.renderTank(renderer, tank, i)
		if err != nil {
			return err
		}
	}
	
	// Render projectiles
	for _, projectile := range gsr.gameState.Projectiles {
		if !projectile.IsActive {
			continue
		}
		
		err := gsr.renderProjectile(renderer, projectile)
		if err != nil {
			return err
		}
	}
	
	return nil
}

func (gsr *GameStateRenderer) renderTank(renderer *sdl.Renderer, tank *Tank, index int) error {
	// Tank body
	c := tank.Color.ToSDL()
	sdl.SetRenderDrawColor(renderer, c.R, c.G, c.B, c.A)
	
	tankSize := float32(25)
	tankRect := &sdl.FRect{
		X: float32(tank.Position.X) - tankSize/2,
		Y: float32(tank.Position.Y) - tankSize/2,
		W: tankSize,
		H: tankSize,
	}
	sdl.RenderFillRect(renderer, tankRect)
	
	// Tank direction indicator (small line showing rotation)
	dirLength := float32(15)
	endX := float32(tank.Position.X) + float32(math.Cos(tank.Rotation))*dirLength
	endY := float32(tank.Position.Y) + float32(math.Sin(tank.Rotation))*dirLength
	
	sdl.SetRenderDrawColor(renderer, 255, 255, 255, 255) // White line
	sdl.RenderLine(renderer, float32(tank.Position.X), float32(tank.Position.Y), endX, endY)
	
	// Tank barrel (slightly longer line showing barrel direction)
	barrelLength := float32(20)
	barrelAngle := tank.Rotation + tank.BarrelRotation
	barrelEndX := float32(tank.Position.X) + float32(math.Cos(barrelAngle))*barrelLength
	barrelEndY := float32(tank.Position.Y) + float32(math.Sin(barrelAngle))*barrelLength
	
	bc := tank.BarrelColor.ToSDL()
	sdl.SetRenderDrawColor(renderer, bc.R, bc.G, bc.B, bc.A)
	sdl.RenderLine(renderer, float32(tank.Position.X), float32(tank.Position.Y), barrelEndX, barrelEndY)
	
	// Health bar
	gsr.renderHealthBar(renderer, tank)
	
	// Debug info
	debugText := fmt.Sprintf("Tank %d - HP:%d", index+1, tank.Health)
	sdl.RenderDebugText(renderer, float32(tank.Position.X)+30, float32(tank.Position.Y)-10, debugText)
	
	return nil
}

func (gsr *GameStateRenderer) renderHealthBar(renderer *sdl.Renderer, tank *Tank) {
	barWidth := float32(30)
	barHeight := float32(4)
	barX := float32(tank.Position.X) - barWidth/2
	barY := float32(tank.Position.Y) - 20
	
	// Background (red)
	sdl.SetRenderDrawColor(renderer, 255, 0, 0, 255)
	bgRect := &sdl.FRect{X: barX, Y: barY, W: barWidth, H: barHeight}
	sdl.RenderFillRect(renderer, bgRect)
	
	// Health (green)
	healthPercent := float32(tank.Health) / float32(tank.MaxHealth)
	healthWidth := barWidth * healthPercent
	
	sdl.SetRenderDrawColor(renderer, 0, 255, 0, 255)
	healthRect := &sdl.FRect{X: barX, Y: barY, W: healthWidth, H: barHeight}
	sdl.RenderFillRect(renderer, healthRect)
}

func (gsr *GameStateRenderer) renderProjectile(renderer *sdl.Renderer, projectile *Projectile) error {
	// Render projectile as small yellow circle
	sdl.SetRenderDrawColor(renderer, 255, 255, 0, 255) // Yellow
	
	// Simple circle approximation using filled rect
	size := float32(3)
	projectileRect := &sdl.FRect{
		X: float32(projectile.Position.X) - size/2,
		Y: float32(projectile.Position.Y) - size/2,
		W: size,
		H: size,
	}
	sdl.RenderFillRect(renderer, projectileRect)
	
	return nil
}

func (gsr *GameStateRenderer) RenderLayer() float64 {
	return 1 // Render above background but below UI
}
