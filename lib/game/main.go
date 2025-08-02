package game

import (
	"fmt"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
	"tank-game/lib/common"
	"tank-game/lib/render"
	"time"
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

	Font *render.Font
}

func NewMain() *Main {
	return &Main{
		Running:    true,
		FrameTimer: NewTimer(),

		InputManager:  NewInputManager(),
		RenderManager: NewRenderManager(),
	}
}

func (m *Main) Run() error {
	var err error

	err = sdl.Init(sdl.INIT_EVERYTHING)
	if err != nil {
		return fmt.Errorf("sdl init failed: %w", err)
	}
	defer sdl.Quit()

	err = ttf.Init()
	if err != nil {
		return fmt.Errorf("error while initializing sdl2_ttf: %w", err)
	}
	defer ttf.Quit()

	m.Window, m.Renderer, err = sdl.CreateWindowAndRenderer(windowW, windowH, sdl.WINDOW_RESIZABLE)
	if err != nil {
		return fmt.Errorf("could not create window: %w", err)
	}
	defer m.Window.Destroy()
	defer m.Renderer.Destroy()

	m.Window.SetTitle(windowTitle)

	m.Font, err = render.NewFont("res/font/Hack-Regular.ttf", 24)
	if err != nil {
		return fmt.Errorf("unable to load font: %w", err)
	}
	defer m.Font.Close()

	m.InputManager.AddHandler(NewQuitInputHandler(m.quit))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.K_ESCAPE, m.quit))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.K_F11, m.toggleFullscreen))

	if debug {
		m.RenderManager.AddRenderer(NewFPSRenderer(m.Font, common.NewColorWhite()))
	}

	m.RenderManager.AddRenderer(NewTankRenderer(100, 100, common.NewColor(1, 0, 0, 1)))
	m.RenderManager.AddRenderer(NewTankRenderer(200, 100, common.NewColor(0, 1, 0, 1)))
	m.RenderManager.AddRenderer(NewTankRenderer(300, 100, common.NewColor(0, 0, 1, 1)))

	return m.mainLoop()
}

func (m *Main) mainLoop() error {
	var err error

	m.FrameTimer.Reset()
	for m.Running {
		//delta := m.FrameTimer.Duration()
		m.FrameTimer.Reset()

		err = m.handleEvents()
		if err != nil {
			return fmt.Errorf("error while handling events: %w", err)
		}

		err = m.clear()
		if err != nil {
			return fmt.Errorf("could not clear: %w", err)
		}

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
	var err error
	for e := sdl.PollEvent(); e != nil; e = sdl.PollEvent() {
		err = m.InputManager.HandleEvent(e)
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *Main) clear() error {
	err := m.Renderer.SetDrawColor(0, 0, 0, 255)
	if err != nil {
		return fmt.Errorf("could not set draw color: %w", err)
	}
	return m.Renderer.Clear()
}

func (m *Main) flip() error {
	m.Renderer.Present()
	m.Frame++

	duration := m.FrameTimer.Duration()
	if duration < frameMinSleep {
		sdl.Delay(uint32((frameMinSleep - duration).Milliseconds()))
	}

	return nil
}

func (m *Main) quit() error {
	m.Running = false
	return nil
}

func (m *Main) toggleFullscreen() error {
	err := m.Window.SetFullscreen(m.Window.GetFlags()&sdl.WINDOW_FULLSCREEN ^ sdl.WINDOW_FULLSCREEN)
	if err != nil {
		return fmt.Errorf("could not set fullscreen: %s", err)
	}
	return nil
}
