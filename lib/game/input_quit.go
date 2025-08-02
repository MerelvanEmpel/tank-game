package game

import "github.com/veandco/go-sdl2/sdl"

type QuitInputHandler struct {
	f func() error
}

func NewQuitInputHandler(f func() error) *QuitInputHandler {
	return &QuitInputHandler{f: f}
}

func (h *QuitInputHandler) HandleEvent(event sdl.Event) error {
	if _, ok := event.(*sdl.QuitEvent); !ok {
		return nil
	}
	return h.f()
}
