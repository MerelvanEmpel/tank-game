package game

import "github.com/jupiterrider/purego-sdl3/sdl"

type KeyBindInputHandler struct {
	keycode sdl.Keycode
	f       func() error
}

func NewKeyBindInputHandler(sym sdl.Keycode, f func() error) *KeyBindInputHandler {
	return &KeyBindInputHandler{
		keycode: sym,
		f:       f,
	}
}

func (h *KeyBindInputHandler) HandleEvent(event sdl.Event) error {
	if event.Type() != sdl.EventKeyDown || event.Key().Key != h.keycode {
		return nil
	}
	return h.f()
}
