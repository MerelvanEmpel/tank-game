package game

import "github.com/veandco/go-sdl2/sdl"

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
	e, ok := event.(*sdl.KeyboardEvent)
	if !ok || e.Type != sdl.KEYDOWN || e.Keysym.Sym != h.keycode {
		return nil
	}
	return h.f()
}
