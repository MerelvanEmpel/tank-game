package game

import (
	"github.com/jupiterrider/purego-sdl3/sdl"
)

type MapRenderer struct {
	gameMap   *GameMap
	gameState *GameState
}

func NewMapRenderer(gameMap *GameMap, gameState *GameState) *MapRenderer {
	return &MapRenderer{
		gameMap:   gameMap,
		gameState: gameState,
	}
}

func (mr *MapRenderer) Render(renderer *sdl.Renderer) error {
	// The arena width has already been adjusted to account for the leaderboard
	// So we can render the map at full arena width
	return mr.gameMap.RenderScaled(renderer, mr.gameState.ScaleX, mr.gameState.ScaleY, mr.gameState.WindowWidth, mr.gameState.WindowHeight)
}

func (mr *MapRenderer) RenderLayer() float64 {
	return -1 // Render behind everything else
}
