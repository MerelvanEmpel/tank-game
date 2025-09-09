package game

import (
	"fmt"
	"time"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

const (
	windowTitle = "Tank game"

	windowW = 1600
	windowH = 900

	frameMinSleep = time.Second / 100

	debug = true
)

type Main struct {
	Window   *sdl.Window
	Renderer *sdl.Renderer

	Running bool

	Frame      uint64
	FrameTimer *Timer

	InputManager  *InputManager
	RenderManager *RenderManager
	
	// Game state
	GameState     *GameState
}

func NewMain() *Main {
	return &Main{
		Running:    true,
		FrameTimer: NewTimer(),

		InputManager:  NewInputManager(),
		RenderManager: NewRenderManager(),
		GameState:     NewGameState(windowW, windowH),
	}
}

func (m *Main) Run() error {
	if !sdl.Init(sdl.InitVideo | sdl.InitAudio | sdl.InitEvents) {
		return fmt.Errorf("sdl init failed: %s", sdl.GetError())
	}
	defer sdl.Quit()

	if !sdl.CreateWindowAndRenderer(windowTitle, windowW, windowH, sdl.WindowResizable, &m.Window, &m.Renderer) {
		return fmt.Errorf("could not create window: %s", sdl.GetError())
	}
	defer sdl.DestroyRenderer(m.Renderer)
	defer sdl.DestroyWindow(m.Window)

	m.InputManager.AddHandler(NewQuitInputHandler(m.quit))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.KeycodeEscape, m.quit))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.KeycodeF11, m.toggleFullscreen))

	//if debug {
	//	m.RenderManager.AddRenderer(NewFPSRenderer(m.Font, common.NewColorWhite()))
	//}

	// Add GameState renderer to display tanks and projectiles
	m.RenderManager.AddRenderer(NewGameStateRenderer(m.GameState))

	return m.mainLoop()
}

func (m *Main) mainLoop() error {
	var err error

	m.FrameTimer.Reset()
	for m.Running {
		delta := m.FrameTimer.Duration()
		m.FrameTimer.Reset()

		err = m.handleEvents()
		if err != nil {
			return fmt.Errorf("error while handling events: %w", err)
		}

		// Update game state
		deltaSeconds := float64(delta.Nanoseconds()) / 1_000_000_000.0
		m.GameState.Update(deltaSeconds)

		m.clear()

		err = m.RenderManager.Render(m.Renderer)
		if err != nil {
			return fmt.Errorf("error while rendering: %w", err)
		}

		err = m.flip()
		if err != nil {
			return fmt.Errorf("flip failed: %w", err)
		}
	}

	return nil
}

func (m *Main) handleEvents() error {
	var event sdl.Event
	for ok := sdl.PollEvent(&event); ok; ok = sdl.PollEvent(&event) {
		err := m.InputManager.HandleEvent(event)
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *Main) clear() {
	sdl.SetRenderDrawColor(m.Renderer, 0, 0, 0, 255)
	sdl.RenderClear(m.Renderer)
}

func (m *Main) flip() error {
	sdl.RenderPresent(m.Renderer)
	m.Frame++

	duration := m.FrameTimer.Duration()
	if duration < frameMinSleep {
		sdl.DelayNS(uint64(frameMinSleep - duration))
	}

	return nil
}

func (m *Main) quit() error {
	m.Running = false
	return nil
}

func (m *Main) toggleFullscreen() error {
	sdl.SetWindowFullscreen(m.Window, sdl.GetWindowFlags(m.Window)&sdl.WindowFullscreen == sdl.WindowFullscreen)
	return nil
}
