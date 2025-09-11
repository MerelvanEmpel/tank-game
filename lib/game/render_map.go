package game

import (
	"github.com/jupiterrider/purego-sdl3/sdl"
)

type MapRenderer struct {
	gameMap *GameMap
}

func NewMapRenderer(gameMap *GameMap) *MapRenderer {
	return &MapRenderer{
		gameMap: gameMap,
	}
}

func (mr *MapRenderer) Render(renderer *sdl.Renderer) error {
	return mr.gameMap.Render(renderer)
}

func (mr *MapRenderer) RenderLayer() float64 {
	return -1 // Render behind everything else
}
