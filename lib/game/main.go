package game

import (
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"time"
	"unsafe"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

const (
	windowTitle = "Tank game"

	windowW = 1024
	windowH = 512
	// Arena width is reduced to account for leaderboard strip (200 pixels)
	arenaW = 824 // 1024 - 200 (leaderboard width)
	arenaH = 512

	frameMinSleep = time.Second / 100

	debug = true
)

// Game states
type GameModeState int

const (
	GameModeIntro GameModeState = iota
	GameModeMenu
	GameModeGame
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

	// Overall game mode state
	GameMode    GameModeState
	AudioPlayed bool

	// Hit sound state
	HitAudioStream  *sdl.AudioStream
	HitAudioBuf     []byte
	HitAudioDev     sdl.AudioDeviceID
	HitSoundEnabled bool

	// Soundtrack state
	SoundtrackAudioStream *sdl.AudioStream
	SoundtrackAudioBuf    []byte
	SoundtrackAudioDev    sdl.AudioDeviceID
	SoundtrackEnabled     bool

	// Game state
	GameState    *GameState
	GameMap      *GameMap
	TankTextures *TankTextures

	// Tank spawning callback
	SpawnTanksCallback func(*GameState) error
}

func NewMain() *Main {
	return &Main{
		Running:    true,
		FrameTimer: NewTimer(),

		InputManager:  NewInputManager(),
		RenderManager: NewRenderManager(),

		// Initialize game mode to intro
		GameMode: GameModeGame,

		// Hit sound is disabled by default
		HitSoundEnabled: false,

		// Soundtrack is enabled by default
		SoundtrackEnabled: true,

		GameState: NewGameState(arenaW, arenaH),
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

	// Add debug mode and game reset keybind handlers
	m.InputManager.AddHandler(NewDebugModeKeybindHandler(m))
	m.InputManager.AddHandler(NewGameResetKeybindHandler(m))

	// Load the game map
	err := m.GameMap.Load(m.Renderer, "assets/image/map.png")
	if err != nil {
		return fmt.Errorf("failed to load map: %w", err)
	}

	// Call the new function to place all objects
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
	// m.RenderManager.AddRenderer(NewFPSRenderer(m.Font, common.NewColorWhite()))
	//}

	// Add renderers in order (map first, then game objects)
	m.RenderManager.AddRenderer(NewMapRenderer(m.GameMap, m.GameState))
	m.RenderManager.AddRenderer(NewGameStateRenderer(m.GameState, m.TankTextures, m.Renderer))

	// Load hit sound
	err = m.loadHitSound()
	if err != nil {
		return fmt.Errorf("failed to load hit sound: %w", err)
	}

	// Load soundtrack
	err = m.loadSoundtrack()
	if err != nil {
		return fmt.Errorf("failed to load soundtrack: %w", err)
	}

	// Start playing soundtrack
	m.playSoundtrack()

	// Run the main loop
	err = m.mainLoop()

	return err
}

func (m *Main) uploadRawImageToTexture(img image.Image, texture *sdl.Texture) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create raw RGBA pixel data
	pixels := make([]uint8, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Get the original color without any conversion
			c := img.At(x, y)
			r, g, b, a := c.RGBA()

			idx := (y*width + x) * 4
			pixels[idx] = uint8(b >> 8)   // Blue
			pixels[idx+1] = uint8(g >> 8) // Green
			pixels[idx+2] = uint8(r >> 8) // Red
			pixels[idx+3] = uint8(a >> 8) // Alpha
		}
	}

	// Upload pixels to texture
	success := sdl.UpdateTexture(texture, nil, unsafe.Pointer(&pixels[0]), int32(width*4))
	if !success {
		return fmt.Errorf("failed to update texture: %s", sdl.GetError())
	}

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

func (m *Main) loadSoundtrack() error {
	var audioBuf *uint8
	var audioLen uint32
	spec := sdl.AudioSpec{}
	if !sdlLoadWAV("assets/sound/soundtrack.wav", &spec, &audioBuf, &audioLen) {
		return fmt.Errorf("failed to load soundtrack.wav: %s", sdl.GetError())
	}

	// Create audio stream using SDL 3 API
	stream := sdlOpenAudioDeviceStream(sdl.AudioDeviceDefaultPlayback, &spec, 0, nil)
	if stream == nil {
		return fmt.Errorf("failed to open soundtrack audio device stream: %s", sdl.GetError())
	}

	// Get the device ID from the stream
	dev := sdlGetAudioStreamDevice(stream)

	m.SoundtrackAudioStream = stream
	m.SoundtrackAudioBuf = unsafe.Slice(audioBuf, audioLen)
	m.SoundtrackAudioDev = dev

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

func (m *Main) playSoundtrack() {
	if m.SoundtrackEnabled && m.SoundtrackAudioStream != nil {
		// Put audio data into the stream
		sdlPutAudioStreamData(m.SoundtrackAudioStream, unsafe.Pointer(&m.SoundtrackAudioBuf[0]), len(m.SoundtrackAudioBuf))
		// Resume the audio device to start playback
		sdlResumeAudioDevice(m.SoundtrackAudioDev)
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
			pixels[idx] = c.B   // Blue
			pixels[idx+1] = c.G // Green
			pixels[idx+2] = c.R // Red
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

func (m *Main) uploadFixedImageToTexture(img image.Image, texture *sdl.Texture) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create ARGB pixel data (note: ARGB format for SDL)
	pixels := make([]uint8, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Get color as RGBA
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)

			idx := (y*width + x) * 4
			// BGRA format for SDL3 RGBA8888 (little-endian)
			pixels[idx] = c.B   // Blue
			pixels[idx+1] = c.G // Green
			pixels[idx+2] = c.R // Red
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

		// Handle different game modes
		switch m.GameMode {
		case GameModeGame:
			m.GameState.Update(deltaSeconds)
		}

		m.clear()

		// Render different game modes
		switch m.GameMode {
		case GameModeGame:
			err = m.RenderManager.Render(m.Renderer)
			if err != nil {
				return fmt.Errorf("error while rendering game: %w", err)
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

func (m *Main) toggleFullscreen() error {
	sdl.SetWindowFullscreen(m.Window, sdl.GetWindowFlags(m.Window)&sdl.WindowFullscreen != sdl.WindowFullscreen)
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

func (m *Main) ToggleDebugMode() error {
	m.GameState.DebugMode = !m.GameState.DebugMode
	if m.GameState.DebugMode {
		fmt.Println("Debug mode enabled")
	} else {
		fmt.Println("Debug mode disabled")
	}
	return nil
}

func (m *Main) ResetGame() error {
	// Only reset if we're in game mode
	if m.GameMode != GameModeGame {
		return nil
	}

	// Store current actual window dimensions to preserve scaling
	currentWindowWidth := m.GameState.ActualWindowWidth
	currentWindowHeight := m.GameState.ActualWindowHeight

	// Create a new game state with the original arena dimensions
	m.GameState = NewGameState(arenaW, arenaH)

	// Restore the current window dimensions to preserve scaling
	m.GameState.UpdateWindowSize(currentWindowWidth, currentWindowHeight)

	// Re-set the map reference
	m.GameState.SetGameMap(m.GameMap)

	// Re-set the hit sound callback
	m.GameState.HitSoundCallback = m.playHitSound

	// Spawn tanks using the callback if available
	if m.SpawnTanksCallback != nil {
		err := m.SpawnTanksCallback(m.GameState)
		if err != nil {
			return fmt.Errorf("failed to spawn tanks during reset: %w", err)
		}
	}

	// Clear and re-add renderers to ensure clean state
	m.RenderManager = NewRenderManager()
	m.RenderManager.AddRenderer(NewMapRenderer(m.GameMap, m.GameState))
	m.RenderManager.AddRenderer(NewGameStateRenderer(m.GameState, m.TankTextures, m.Renderer))

	return nil
}

func (m *Main) onWindowResize(newWidth, newHeight int) error {
	// Update GameState with new window dimensions
	m.GameState.UpdateWindowSize(float64(newWidth), float64(newHeight))

	return nil
}
