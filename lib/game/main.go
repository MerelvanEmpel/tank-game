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

	frameMinSleep = 10 * time.Millisecond

	debug = true
)

type Main struct {
	Window   *sdl.Window
	Renderer *sdl.Renderer

	Running bool

	Viewport common.Rect

	Frame      uint64
	FrameTimer *Timer

	Font *render.Font
}

func NewMain() *Main {
	return &Main{
		Running:    true,
		FrameTimer: NewTimer(),

		Viewport: common.NewRect(0, 0, windowW, windowH),
	}
}

func (m *Main) Run() error {
	var err error

	err = sdl.Init(sdl.INIT_EVERYTHING)
	if err != nil {
		return err
	}
	defer sdl.Quit()

	err = ttf.Init()
	if err != nil {
		return fmt.Errorf("error while initializing sdl2_ttf: %s", err)
	}
	defer ttf.Quit()

	_ = sdl.GLSetAttribute(sdl.GL_CONTEXT_MAJOR_VERSION, 3)
	_ = sdl.GLSetAttribute(sdl.GL_CONTEXT_MINOR_VERSION, 3)
	_ = sdl.GLSetAttribute(sdl.GL_CONTEXT_PROFILE_MASK, sdl.GL_CONTEXT_PROFILE_CORE)

	_ = sdl.GLSetAttribute(sdl.GL_MULTISAMPLESAMPLES, 4)
	_ = sdl.GLSetAttribute(sdl.GL_DOUBLEBUFFER, 1)

	m.Window, m.Renderer, err = sdl.CreateWindowAndRenderer(windowW, windowH, sdl.WINDOW_OPENGL|sdl.WINDOW_RESIZABLE)
	//m.Window, err = sdl.CreateWindow(windowTitle, 0, 0, windowW, windowH, sdl.WINDOW_OPENGL|sdl.WINDOW_RESIZABLE)
	if err != nil {
		return fmt.Errorf("could not create window: %w", err)
	}
	defer m.Window.Destroy()

	//m.Renderer, err = sdl.CreateRenderer(m.Window, 0, sdl.RENDERER_ACCELERATED)
	//if err != nil {
	//	return fmt.Errorf("could not create renderer: %w", err)
	//}

	//_, err = m.Window.GetSurface()
	//if err != nil {
	//	return fmt.Errorf("could not get surface: %w", err)
	//}

	//m.Renderer, err = sdl.CreateSoftwareRenderer(windowSurface)
	//if err != nil {
	//	return err
	//}
	defer m.Renderer.Destroy()

	//m.Window.SetTitle(windowTitle)

	m.Font, err = render.NewFont("res/font/Hack-Regular.ttf", 14)
	if err != nil {
		return fmt.Errorf("unable to load font")
	}
	defer m.Font.Close()

	return m.mainLoop()
}

func (m *Main) mainLoop() error {
	var err error

	colorWhite := common.NewColorWhite()
	hallo, err := m.Font.RenderTexture("defer hallo.Free()", &colorWhite)
	if err != nil {
		return err
	}
	defer hallo.Free()

	halloTexture, err := m.Renderer.CreateTextureFromSurface(hallo)
	if err != nil {
		return err
	}

	err = m.Renderer.Copy(halloTexture, nil, &sdl.Rect{0, 0, hallo.W, hallo.H})
	if err != nil {
		return err
	}

	//err = hallo.Blit(&hallo.ClipRect, surface, &hallo.ClipRect)

	m.FrameTimer.Reset()
	for m.Running {
		//delta := m.FrameTimer.Duration()
		m.FrameTimer.Reset()

		m.handleEvents()

		//m.RenderManager.Render(m.Viewport)
		if err != nil {
			return err
		}

		err = m.flip()
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *Main) handleEvents() {
	for e := sdl.PollEvent(); e != nil; e = sdl.PollEvent() {
		switch e.(type) {
		case *sdl.QuitEvent:
			m.Running = false
			break
		case *sdl.KeyboardEvent:
			k := e.(*sdl.KeyboardEvent)
			if k.Type == sdl.KEYDOWN {
				switch k.Keysym.Sym {
				case sdl.K_ESCAPE:
					m.Running = false
				}
			}
		}

		//m.InputManager.Handle(e)
	}
}

func (m *Main) flip() error {
	err := m.Window.UpdateSurface()
	if err != nil {
		return err
	}
	m.Frame++

	duration := m.FrameTimer.Duration()
	if duration < frameMinSleep {
		sdl.Delay(uint32((frameMinSleep - duration).Milliseconds()))
	}

	return nil
}
