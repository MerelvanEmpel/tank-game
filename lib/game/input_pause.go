package game

import "github.com/jupiterrider/purego-sdl3/sdl"

type PauseInputHandler struct {
	gameState *GameState
	keycode   sdl.Keycode
}

func NewPauseInputHandler(keycode sdl.Keycode, gameState *GameState) *PauseInputHandler {
	return &PauseInputHandler{
		gameState: gameState,
		keycode:   keycode,
	}
}

func (h *PauseInputHandler) HandleEvent(event sdl.Event) error {
	if event.Type() != sdl.EventKeyDown || event.Key().Key != h.keycode {
		return nil
	}
	h.gameState.TogglePause()
	return nil
}
