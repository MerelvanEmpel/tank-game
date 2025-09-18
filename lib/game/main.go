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
	"tank-game/lib/common"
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
	GameMode GameModeState

	// Intro screen state
	IntroState       IntroState
	IntroTimer       float64
	IntroTexture     *sdl.Texture
	IntroAudioStream *sdl.AudioStream
	IntroAudioBuf    []byte
	IntroAudioDev    sdl.AudioDeviceID
	AudioPlayed      bool

	// Main menu state
	MainMenu *MainMenu

	// Hit sound state
	HitAudioStream  *sdl.AudioStream
	HitAudioBuf     []byte
	HitAudioDev     sdl.AudioDeviceID
	HitSoundEnabled bool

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
		GameMode: GameModeIntro,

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

	// Add debug mode and game reset keybind handlers
	m.InputManager.AddHandler(NewDebugModeKeybindHandler(m))
	m.InputManager.AddHandler(NewGameResetKeybindHandler(m))

	// Load the game map
	err := m.GameMap.Load(m.Renderer, "assets/image/map.png")
	if err != nil {
		return fmt.Errorf("failed to load map: %w", err)
	}

	// Call the new function to place all objects
	m.placeMapObjects()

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

	// Load intro screen resources
	err = m.loadIntroResources()
	if err != nil {
		return fmt.Errorf("failed to load intro resources: %w", err)
	}

	// Initialize and load main menu
	m.MainMenu = NewMainMenu(m.Renderer)
	m.MainMenu.UpdateWindowSize(float64(windowW), float64(windowH))
	err = m.MainMenu.Load()
	if err != nil {
		return fmt.Errorf("failed to load main menu: %w", err)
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

// placeMapObjects is a new function to define and place all map objects.
func (m *Main) placeMapObjects() {
	// Defines a helper function to place objects and handle errors.
	place := func(id int, pos common.Vector2) {
		if err := m.GameMap.PlaceObject(id, pos); err != nil {
			fmt.Printf("failed to place object %d at (%f, %f): %v\n", id, pos.X, pos.Y, err)
		}
	}

	// A small village near the main river
	place(9, common.Vector2{X: 32, Y: 144})
	place(11, common.Vector2{X: 16, Y: 192})
	place(9, common.Vector2{X: 64, Y: 240})
	place(1, common.Vector2{X: 80, Y: 208})
	place(1, common.Vector2{X: 112, Y: 240})
	place(2, common.Vector2{X: 48, Y: 224})

	// A isolated house with a pool and trees in a clearing
	place(4, common.Vector2{X: 528, Y: 400})
	place(5, common.Vector2{X: 576, Y: 432})
	place(1, common.Vector2{X: 608, Y: 400})
	place(1, common.Vector2{X: 624, Y: 368})
	place(1, common.Vector2{X: 592, Y: 368})
	place(5, common.Vector2{X: 560, Y: 384})

	// A dense cluster of trees and rocks
	place(1, common.Vector2{X: 800, Y: 48})
	place(1, common.Vector2{X: 816, Y: 64})
	place(1, common.Vector2{X: 832, Y: 48})
	place(2, common.Vector2{X: 800, Y: 80})
	place(2, common.Vector2{X: 816, Y: 96})
	place(5, common.Vector2{X: 832, Y: 80})

	// A long line of poles
	place(5, common.Vector2{X: 960, Y: 16})
	place(5, common.Vector2{X: 960, Y: 48})
	place(5, common.Vector2{X: 960, Y: 80})
	place(5, common.Vector2{X: 960, Y: 112})

	// An industrial area with more poles and a house
	place(3, common.Vector2{X: 864, Y: 432})
	place(5, common.Vector2{X: 896, Y: 448})
	place(5, common.Vector2{X: 912, Y: 464})
	place(2, common.Vector2{X: 928, Y: 480})
	place(2, common.Vector2{X: 944, Y: 496})

	// A small forest area
	place(1, common.Vector2{X: 192, Y: 400})
	place(1, common.Vector2{X: 208, Y: 416})
	place(1, common.Vector2{X: 224, Y: 432})
	place(1, common.Vector2{X: 240, Y: 448})
	place(2, common.Vector2{X: 208, Y: 448})

	// Another clearing with a house and trees
	place(3, common.Vector2{X: 400, Y: 48})
	place(1, common.Vector2{X: 432, Y: 64})
	place(1, common.Vector2{X: 448, Y: 80})
	place(5, common.Vector2{X: 416, Y: 96})
	place(2, common.Vector2{X: 400, Y: 112})
}

func (m *Main) loadIntroResources() error {
	// Load intro texture using dedicated function
	err := m.loadIntroPNG()
	if err != nil {
		return fmt.Errorf("failed to load intro PNG: %w", err)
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

func (m *Main) loadIntroPNG() error {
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

	// Create SDL texture with standard RGBA format
	m.IntroTexture = sdl.CreateTexture(m.Renderer, sdl.PixelFormatRGBA8888, sdl.TextureAccessStatic, int32(width), int32(height))
	if m.IntroTexture == nil {
		return fmt.Errorf("failed to create texture: %s", sdl.GetError())
	}

	// Set proper blend mode for transparency
	sdl.SetTextureBlendMode(m.IntroTexture, sdl.BlendModeBlend)

	// Upload fixed image data
	return m.uploadFixedImageToTexture(img, m.IntroTexture)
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

func (m *Main) renderIntroPNG(dstRect *sdl.FRect) error {
	// Completely reset renderer state
	sdl.SetRenderDrawColor(m.Renderer, 255, 255, 255, 255)
	sdl.SetRenderDrawBlendMode(m.Renderer, sdl.BlendModeBlend)

	// Completely reset texture state
	sdl.SetTextureColorMod(m.IntroTexture, 255, 255, 255)
	sdl.SetTextureAlphaMod(m.IntroTexture, 255)
	sdl.SetTextureBlendMode(m.IntroTexture, sdl.BlendModeBlend)

	// Render texture
	success := sdl.RenderTexture(m.Renderer, m.IntroTexture, nil, dstRect)
	if !success {
		return fmt.Errorf("failed to render intro PNG: %s", sdl.GetError())
	}

	return nil
}

func (m *Main) updateMenu(deltaSeconds float64) error {
	// Get mouse state
	var mouseX, mouseY float32
	mouseButtons := sdl.GetMouseState(&mouseX, &mouseY)
	mousePressed := mouseButtons&sdl.ButtonLMask != 0

	// Update menu
	m.MainMenu.Update(deltaSeconds, int(mouseX), int(mouseY), mousePressed)

	// Check menu state
	if m.MainMenu.ShouldStartGame() {
		m.GameMode = GameModeGame
		m.MainMenu.Reset()
	} else if m.MainMenu.ShouldQuit() {
		m.Running = false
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
			m.GameMode = GameModeMenu // Transition to menu after intro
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

		// Render PNG with dedicated function
		err := m.renderIntroPNG(dstRect)
		if err != nil {
			return err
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

		// Handle different game modes
		switch m.GameMode {
		case GameModeIntro:
			m.updateIntroScreen(deltaSeconds)
		case GameModeMenu:
			err = m.updateMenu(deltaSeconds)
			if err != nil {
				return fmt.Errorf("error while updating menu: %w", err)
			}
		case GameModeGame:
			m.GameState.Update(deltaSeconds)
		}

		m.clear()

		// Render different game modes
		switch m.GameMode {
		case GameModeIntro:
			err = m.renderIntroScreen()
			if err != nil {
				return fmt.Errorf("error while rendering intro screen: %w", err)
			}
		case GameModeMenu:
			err = m.MainMenu.Render()
			if err != nil {
				return fmt.Errorf("error while rendering menu: %w", err)
			}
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

func (m *Main) cleanup() {
	// Clean up intro resources
	if m.IntroTexture != nil {
		sdl.DestroyTexture(m.IntroTexture)
		m.IntroTexture = nil
	}

	// Clean up menu resources
	if m.MainMenu != nil {
		m.MainMenu.Cleanup()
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

	fmt.Println("Resetting game...")

	// Store current window dimensions to preserve scaling
	currentWindowWidth := m.GameState.WindowWidth
	currentWindowHeight := m.GameState.WindowHeight

	// Create a new game state with the original arena dimensions
	m.GameState = NewGameState(windowW, windowH)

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

	// Update MainMenu with new window dimensions
	if m.MainMenu != nil {
		m.MainMenu.UpdateWindowSize(float64(newWidth), float64(newHeight))
	}

	return nil
}
