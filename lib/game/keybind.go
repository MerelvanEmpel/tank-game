package game

import "github.com/jupiterrider/purego-sdl3/sdl"

// DebugModeToggler defines the interface for toggling debug mode
type DebugModeToggler interface {
	ToggleDebugMode() error
}

// GameResetter defines the interface for resetting the game
type GameResetter interface {
	ResetGame() error
}

// DebugModeKeybindHandler handles the debug mode toggle keybind (f key)
type DebugModeKeybindHandler struct {
	toggler DebugModeToggler
}

// NewDebugModeKeybindHandler creates a new debug mode keybind handler
func NewDebugModeKeybindHandler(toggler DebugModeToggler) *DebugModeKeybindHandler {
	return &DebugModeKeybindHandler{
		toggler: toggler,
	}
}

// HandleEvent implements the InputHandler interface for debug mode toggle
func (h *DebugModeKeybindHandler) HandleEvent(event sdl.Event) error {
	if event.Type() != sdl.EventKeyDown || event.Key().Key != sdl.KeycodeF {
		return nil
	}
	return h.toggler.ToggleDebugMode()
}

// GameResetKeybindHandler handles the game reset keybind (r key)
type GameResetKeybindHandler struct {
	resetter GameResetter
}

// NewGameResetKeybindHandler creates a new game reset keybind handler
func NewGameResetKeybindHandler(resetter GameResetter) *GameResetKeybindHandler {
	return &GameResetKeybindHandler{
		resetter: resetter,
	}
}

// HandleEvent implements the InputHandler interface for game reset
func (h *GameResetKeybindHandler) HandleEvent(event sdl.Event) error {
	if event.Type() != sdl.EventKeyDown || event.Key().Key != sdl.KeycodeR {
		return nil
	}
	return h.resetter.ResetGame()
}
