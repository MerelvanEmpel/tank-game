package game

import (
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"time"
	"unsafe"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

const (
	windowTitle = "Tank game"

	windowW = 1024
	windowH = 512

	frameMinSleep = time.Second / 100

	debug = true
)

// Intro screen states
type IntroState int

const (
	IntroStateBlackScreen IntroState = iota
	IntroStateShowImage
	IntroStateComplete
)

const (
	introBlackScreenDuration = 2.0 // seconds
	introImageDuration       = 2.0 // seconds
)

type Main struct {
	Window   *sdl.Window
	Renderer *sdl.Renderer

	Running bool

	Frame      uint64
	FrameTimer *Timer

	InputManager  *InputManager
	RenderManager *RenderManager

	// Intro screen state
	IntroState       IntroState
	IntroTimer       float64
	IntroTexture     *sdl.Texture
	IntroAudioStream *sdl.AudioStream
	IntroAudioBuf    []byte
	IntroAudioDev    sdl.AudioDeviceID
	AudioPlayed      bool

	// Hit sound state
	HitAudioStream  *sdl.AudioStream
	HitAudioBuf     []byte
	HitAudioDev     sdl.AudioDeviceID
	HitSoundEnabled bool

	// Game state
	GameState    *GameState
	GameMap      *GameMap
	TankTextures *TankTextures
}

func NewMain() *Main {
	return &Main{
		Running:    true,
		FrameTimer: NewTimer(),

		InputManager:  NewInputManager(),
		RenderManager: NewRenderManager(),

		// Initialize intro screen state
		IntroState: IntroStateBlackScreen,
		IntroTimer: 0.0,

		// Hit sound is disabled by default
		HitSoundEnabled: false,

		GameState: NewGameState(windowW, windowH),
		GameMap:   NewGameMap(),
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
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.KeycodeMinus, m.toggleHitSound))
	m.InputManager.AddHandler(NewWindowResizeInputHandler(m.onWindowResize))

	// Load the game map
	err := m.GameMap.Load(m.Renderer, "assets/image/map.png")
	if err != nil {
		return fmt.Errorf("failed to load map: %w", err)
	}

	// Load tank textures
	m.TankTextures = NewTankTextures(m.Renderer)
	err = m.TankTextures.Load()
	if err != nil {
		return fmt.Errorf("failed to load tank textures: %w", err)
	}

	// Set the map reference in GameState
	m.GameState.SetGameMap(m.GameMap)

	// Set the hit sound callback
	m.GameState.HitSoundCallback = m.playHitSound

	//if debug {
	//	m.RenderManager.AddRenderer(NewFPSRenderer(m.Font, common.NewColorWhite()))
	//}

	// Add renderers in order (map first, then game objects)
	m.RenderManager.AddRenderer(NewMapRenderer(m.GameMap, m.GameState))
	m.RenderManager.AddRenderer(NewGameStateRenderer(m.GameState, m.TankTextures))

	// Load intro screen resources
	err = m.loadIntroResources()
	if err != nil {
		return fmt.Errorf("failed to load intro resources: %w", err)
	}

	// Load hit sound
	err = m.loadHitSound()
	if err != nil {
		return fmt.Errorf("failed to load hit sound: %w", err)
	}

	// Run the main loop
	err = m.mainLoop()

	// Clean up resources
	m.cleanup()

	return err
}

func (m *Main) loadIntroResources() error {
	// Load intro texture (trep.png) using the same approach as TankTextures
	file, err := os.Open("assets/image/trep.png")
	if err != nil {
		return fmt.Errorf("failed to open trep.png: %w", err)
	}
	defer file.Close()

	// Decode the image
	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("failed to decode trep.png: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create SDL texture
	m.IntroTexture = sdl.CreateTexture(m.Renderer, sdl.PixelFormatRGBA8888, sdl.TextureAccessStatic, int32(width), int32(height))
	if m.IntroTexture == nil {
		return fmt.Errorf("failed to create texture: %s", sdl.GetError())
	}

	// Convert image to RGBA format and upload to texture
	err = m.uploadImageToTexture(img, m.IntroTexture)
	if err != nil {
		return fmt.Errorf("failed to upload image to texture: %w", err)
	}

	var audioBuf *uint8
	var audioLen uint32
	spec := sdl.AudioSpec{}
	if !sdlLoadWAV("assets/sound/intro.wav", &spec, &audioBuf, &audioLen) {
		return fmt.Errorf("failed to load WAV: %s", sdl.GetError())
	}

	// Create audio stream using SDL 3 API
	stream := sdlOpenAudioDeviceStream(sdl.AudioDeviceDefaultPlayback, &spec, 0, nil)
	if stream == nil {
		return fmt.Errorf("failed to open audio device stream: %s", sdl.GetError())
	}

	// Get the device ID from the stream
	dev := sdlGetAudioStreamDevice(stream)

	m.IntroAudioStream = stream
	m.IntroAudioBuf = unsafe.Slice(audioBuf, audioLen)
	m.IntroAudioDev = dev

	return nil
}

func (m *Main) loadHitSound() error {
	var audioBuf *uint8
	var audioLen uint32
	spec := sdl.AudioSpec{}
	if !sdlLoadWAV("assets/sound/hit.wav", &spec, &audioBuf, &audioLen) {
		return fmt.Errorf("failed to load hit.wav: %s", sdl.GetError())
	}

	// Create audio stream using SDL 3 API
	stream := sdlOpenAudioDeviceStream(sdl.AudioDeviceDefaultPlayback, &spec, 0, nil)
	if stream == nil {
		return fmt.Errorf("failed to open hit audio device stream: %s", sdl.GetError())
	}

	// Get the device ID from the stream
	dev := sdlGetAudioStreamDevice(stream)

	m.HitAudioStream = stream
	m.HitAudioBuf = unsafe.Slice(audioBuf, audioLen)
	m.HitAudioDev = dev

	return nil
}

func (m *Main) playHitSound() {
	if m.HitSoundEnabled && m.HitAudioStream != nil {
		// Put audio data into the stream
		sdlPutAudioStreamData(m.HitAudioStream, unsafe.Pointer(&m.HitAudioBuf[0]), len(m.HitAudioBuf))
		// Resume the audio device to start playback
		sdlResumeAudioDevice(m.HitAudioDev)
	}
}

func (m *Main) uploadImageToTexture(img image.Image, texture *sdl.Texture) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create RGBA pixel data
	pixels := make([]uint8, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			idx := (y*width + x) * 4
			pixels[idx] = c.R   // Red
			pixels[idx+1] = c.G // Green
			pixels[idx+2] = c.B // Blue
			pixels[idx+3] = c.A // Alpha
		}
	}

	// Upload pixels to texture
	success := sdl.UpdateTexture(texture, nil, unsafe.Pointer(&pixels[0]), int32(width*4))
	if !success {
		return fmt.Errorf("failed to update texture: %s", sdl.GetError())
	}

	return nil
}

func (m *Main) updateIntroScreen(deltaSeconds float64) {
	m.IntroTimer += deltaSeconds

	switch m.IntroState {
	case IntroStateBlackScreen:
		if m.IntroTimer >= introBlackScreenDuration {
			m.IntroState = IntroStateShowImage
			m.IntroTimer = 0.0
			// Play intro sound using SDL 3 audio stream API
			if m.IntroAudioStream != nil && !m.AudioPlayed {
				// Put audio data into the stream
				sdlPutAudioStreamData(m.IntroAudioStream, unsafe.Pointer(&m.IntroAudioBuf[0]), len(m.IntroAudioBuf))
				// Resume the audio device to start playback
				sdlResumeAudioDevice(m.IntroAudioDev)
				m.AudioPlayed = true
			}
		}
	case IntroStateShowImage:
		if m.IntroTimer >= introImageDuration {
			m.IntroState = IntroStateComplete
		}
	}
}

func (m *Main) renderIntroScreen() error {
	// The screen is already cleared to black in clear()

	// Only render the image if we're in the show image state
	if m.IntroState == IntroStateShowImage && m.IntroTexture != nil {
		// Get current window dimensions from GameState
		currentWidth := float32(m.GameState.WindowWidth)
		currentHeight := float32(m.GameState.WindowHeight)

		// Calculate scaled image size based on window size
		// Scale the image to be approximately 1/8 of the smaller window dimension
		// This ensures it scales proportionally with window size
		minDimension := currentWidth
		if currentHeight < currentWidth {
			minDimension = currentHeight
		}
		imageSize := minDimension / 8.0

		// Ensure minimum size of 32 pixels and maximum of 256 pixels
		if imageSize < 32.0 {
			imageSize = 32.0
		} else if imageSize > 256.0 {
			imageSize = 256.0
		}

		// Center the scaled image on the screen
		x := (currentWidth - imageSize) / 2
		y := (currentHeight - imageSize) / 2

		dstRect := &sdl.FRect{
			X: x,
			Y: y,
			W: imageSize,
			H: imageSize,
		}

		success := sdl.RenderTexture(m.Renderer, m.IntroTexture, nil, dstRect)
		if !success {
			return fmt.Errorf("failed to render intro texture: %s", sdl.GetError())
		}
	}

	return nil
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

		deltaSeconds := float64(delta.Nanoseconds()) / 1_000_000_000.0

		// Handle intro screen logic
		if m.IntroState != IntroStateComplete {
			m.updateIntroScreen(deltaSeconds)
		} else {
			// Update game state only after intro is complete
			m.GameState.Update(deltaSeconds)
		}

		m.clear()

		// Render intro screen or game
		if m.IntroState != IntroStateComplete {
			err = m.renderIntroScreen()
			if err != nil {
				return fmt.Errorf("error while rendering intro screen: %w", err)
			}
		} else {
			err = m.RenderManager.Render(m.Renderer)
			if err != nil {
				return fmt.Errorf("error while rendering: %w", err)
			}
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

func (m *Main) cleanup() {
	// Clean up intro resources
	if m.IntroTexture != nil {
		sdl.DestroyTexture(m.IntroTexture)
		m.IntroTexture = nil
	}

	// Clean up audio resources
	if m.IntroAudioDev != 0 {
		sdlCloseAudioDevice(m.IntroAudioDev)
		m.IntroAudioDev = 0
	}
	if len(m.IntroAudioBuf) > 0 {
		// Free the audio buffer that was allocated by SDL_LoadWAV
		sdlFree(unsafe.Pointer(&m.IntroAudioBuf[0]))
		m.IntroAudioBuf = nil
	}
	m.IntroAudioStream = nil
}

func (m *Main) toggleFullscreen() error {
	sdl.SetWindowFullscreen(m.Window, sdl.GetWindowFlags(m.Window)&sdl.WindowFullscreen == sdl.WindowFullscreen)
	return nil
}

func (m *Main) toggleHitSound() error {
	m.HitSoundEnabled = !m.HitSoundEnabled
	if m.HitSoundEnabled {
		fmt.Println("Hit sound enabled")
	} else {
		fmt.Println("Hit sound disabled")
	}
	return nil
}

func (m *Main) onWindowResize(newWidth, newHeight int) error {
	// Update GameState with new window dimensions
	m.GameState.UpdateWindowSize(float64(newWidth), float64(newHeight))
	return nil
}
