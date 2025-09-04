package game

import "github.com/jupiterrider/purego-sdl3/sdl"

type InputHandler interface {
	HandleEvent(sdl.Event) error
}

type InputManager struct {
	handlers []InputHandler
}

func NewInputManager() *InputManager {
	return &InputManager{}
}

func (i *InputManager) AddHandler(handler InputHandler) {
	i.handlers = append(i.handlers, handler)
}

func (i *InputManager) HandleEvent(event sdl.Event) error {
	var err error
	for _, h := range i.handlers {
		err = h.HandleEvent(event)
		if err != nil {
			return err
		}
	}
	return nil
}
