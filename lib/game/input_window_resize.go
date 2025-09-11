package game

import "github.com/jupiterrider/purego-sdl3/sdl"

type WindowResizeInputHandler struct {
	f func(int, int) error
}

func NewWindowResizeInputHandler(f func(int, int) error) *WindowResizeInputHandler {
	return &WindowResizeInputHandler{
		f: f,
	}
}

func (h *WindowResizeInputHandler) HandleEvent(event sdl.Event) error {
	if event.Type() != sdl.EventWindowResized {
		return nil
	}

	windowEvent := event.Window()
	newWidth := int(windowEvent.Data1)
	newHeight := int(windowEvent.Data2)

	return h.f(newWidth, newHeight)
}
