package game

import (
	"tank-game/lib/common"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type Renderer interface {
	Render(renderer *sdl.Renderer) error
	RenderLayer() float64
}

type RenderManager struct {
	renderers []Renderer
}

func NewRenderManager() *RenderManager {
	return &RenderManager{}
}

func (m *RenderManager) AddRenderer(renderer Renderer) {
	m.renderers = append(m.renderers, renderer)
}

func (m *RenderManager) Render(renderer *sdl.Renderer) error {
	pq := common.NewPriorityQueue()
	for _, r := range m.renderers {
		pq.Insert(r, r.RenderLayer())
	}
	for r, err := pq.Pop(); err == nil; r, err = pq.Pop() {
		err = r.(Renderer).Render(renderer)
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *RenderManager) RenderLayer() float64 {
	return 0
}
