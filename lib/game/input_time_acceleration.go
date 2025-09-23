package game

import "github.com/jupiterrider/purego-sdl3/sdl"

type TimeAccelerationInputHandler struct {
	gameState      *GameState
	isAccelerating bool
	keycode        sdl.Keycode
}

func NewTimeAccelerationInputHandler(keycode sdl.Keycode, gameState *GameState) *TimeAccelerationInputHandler {
	return &TimeAccelerationInputHandler{
		gameState:      gameState,
		isAccelerating: false,
		keycode:        keycode,
	}
}

func (h *TimeAccelerationInputHandler) HandleEvent(event sdl.Event) error {
	if event.Key().Key != h.keycode {
		return nil
	}

	switch event.Type() {
	case sdl.EventKeyDown:
		if !h.isAccelerating {
			h.isAccelerating = true
			h.gameState.SetTimeScale(2.0)
		}
	case sdl.EventKeyUp:
		if h.isAccelerating {
			h.isAccelerating = false
			h.gameState.SetTimeScale(1.0)
		}
	}

	return nil
}
