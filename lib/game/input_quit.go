package game

import "github.com/jupiterrider/purego-sdl3/sdl"

type QuitInputHandler struct {
	f func() error
}

func NewQuitInputHandler(f func() error) *QuitInputHandler {
	return &QuitInputHandler{f: f}
}

func (h *QuitInputHandler) HandleEvent(event sdl.Event) error {
	if event.Type() != sdl.EventQuit {
		return nil
	}
	return h.f()
}
