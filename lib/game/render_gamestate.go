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
	// Transform tank position to screen coordinates
	screenX, screenY := gsr.gameState.GameToScreen(tank.Position.X, tank.Position.Y)

	// Tank body
	c := tank.Color.ToSDL()
	sdl.SetRenderDrawColor(renderer, c.R, c.G, c.B, c.A)

	// Scale tank size based on current scaling factors
	baseTankSize := 25.0
	scaledTankSize := float32(baseTankSize * gsr.gameState.ScaleX)
	tankRect := &sdl.FRect{
		X: float32(screenX) - scaledTankSize/2,
		Y: float32(screenY) - scaledTankSize/2,
		W: scaledTankSize,
		H: scaledTankSize,
	}
	sdl.RenderFillRect(renderer, tankRect)

	// Tank barrel (single line showing tank direction and barrel)
	baseBarrelLength := 20.0
	scaledBarrelLength := float32(baseBarrelLength * gsr.gameState.ScaleX)
	barrelEndX := float32(screenX) + float32(math.Cos(tank.Rotation))*scaledBarrelLength
	barrelEndY := float32(screenY) + float32(math.Sin(tank.Rotation))*scaledBarrelLength

	c = tank.Color.ToSDL()
	sdl.SetRenderDrawColor(renderer, c.R, c.G, c.B, c.A)
	sdl.RenderLine(renderer, float32(screenX), float32(screenY), barrelEndX, barrelEndY)

	// Health bar
	gsr.renderHealthBar(renderer, tank, screenX, screenY)

	// Debug info
	debugText := fmt.Sprintf("Tank %d - HP:%d", index+1, tank.Health)
	debugOffsetX := 30.0 * gsr.gameState.ScaleX
	debugOffsetY := -10.0 * gsr.gameState.ScaleY
	sdl.RenderDebugText(renderer, float32(screenX+debugOffsetX), float32(screenY+debugOffsetY), debugText)

	return nil
}

func (gsr *GameStateRenderer) renderHealthBar(renderer *sdl.Renderer, tank *Tank, screenX, screenY float64) {
	baseBarWidth := 30.0
	baseBarHeight := 4.0
	baseBarOffsetY := -20.0

	scaledBarWidth := float32(baseBarWidth * gsr.gameState.ScaleX)
	scaledBarHeight := float32(baseBarHeight * gsr.gameState.ScaleY)
	scaledBarOffsetY := float32(baseBarOffsetY * gsr.gameState.ScaleY)

	barX := float32(screenX) - scaledBarWidth/2
	barY := float32(screenY) + scaledBarOffsetY

	// Background (red)
	sdl.SetRenderDrawColor(renderer, 255, 0, 0, 255)
	bgRect := &sdl.FRect{X: barX, Y: barY, W: scaledBarWidth, H: scaledBarHeight}
	sdl.RenderFillRect(renderer, bgRect)

	// Health (green)
	healthPercent := float32(tank.Health) / float32(tank.MaxHealth)
	healthWidth := scaledBarWidth * healthPercent

	sdl.SetRenderDrawColor(renderer, 0, 255, 0, 255)
	healthRect := &sdl.FRect{X: barX, Y: barY, W: healthWidth, H: scaledBarHeight}
	sdl.RenderFillRect(renderer, healthRect)
}

func (gsr *GameStateRenderer) renderProjectile(renderer *sdl.Renderer, projectile *Projectile) error {
	// Transform projectile position to screen coordinates
	screenX, screenY := gsr.gameState.GameToScreen(projectile.Position.X, projectile.Position.Y)

	// Render projectile as small yellow circle
	sdl.SetRenderDrawColor(renderer, 255, 255, 0, 255) // Yellow

	// Scale projectile size based on current scaling factors
	baseSize := 3.0
	scaledSize := float32(baseSize * gsr.gameState.ScaleX)
	projectileRect := &sdl.FRect{
		X: float32(screenX) - scaledSize/2,
		Y: float32(screenY) - scaledSize/2,
		W: scaledSize,
		H: scaledSize,
	}
	sdl.RenderFillRect(renderer, projectileRect)

	return nil
}

func (gsr *GameStateRenderer) RenderLayer() float64 {
	return 1 // Render above background but below UI
}
