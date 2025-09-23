package game

import (
	"fmt"
	_ "image/png"
	"math"
	"strings"
	"time"
	"unsafe"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

const (
	windowTitle = "Tank game"

	windowW = 800
	windowH = 450

	// Arena width is reduced to account for leaderboard strip (200 pixels)
	ArenaW = 600 // windowW - 200 (leaderboard width)
	ArenaH = 450

	frameMinSleep = time.Second / 100
)

// Game states
type GameModeState int

const (
	GameModeGame GameModeState = iota
	GameModeFading
	GameModeWin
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

	// Win state
	WinningTank *Tank

	// Fade animation state
	FadeTimer    float64 // Current fade time
	FadeDuration float64 // Total fade duration (1 second)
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

		GameState: NewGameState(ArenaW, ArenaH),
		GameMap:   NewGameMap(),

		// Initialize fade animation
		FadeDuration: 1.0, // 1 second fade duration
	}
}

func (m *Main) Run() error {
	if !sdl.Init(sdl.InitVideo | sdl.InitAudio | sdl.InitEvents) {
		return fmt.Errorf("sdl init failed: %s", sdl.GetError())
	}
	defer sdl.Quit()

	if !sdl.CreateWindowAndRenderer(windowTitle, windowW, windowH, 0, &m.Window, &m.Renderer) {
		return fmt.Errorf("could not create window: %s", sdl.GetError())
	}
	defer sdl.DestroyRenderer(m.Renderer)
	defer sdl.DestroyWindow(m.Window)

	m.InputManager.AddHandler(NewQuitInputHandler(m.quit))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.KeycodeEscape, m.quit))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.KeycodeF11, m.toggleFullscreen))
	m.InputManager.AddHandler(NewKeyBindInputHandler(sdl.KeycodeMinus, m.toggleHitSound))
	m.InputManager.AddHandler(NewWindowResizeInputHandler(m.onWindowResize))

	// Debug mode and game reset keybind handlers
	m.InputManager.AddHandler(NewDebugModeKeybindHandler(m))
	m.InputManager.AddHandler(NewGameResetKeybindHandler(m))

	// Pause and time acceleration handlers
	m.InputManager.AddHandler(NewPauseInputHandler(sdl.KeycodeSpace, m.GameState))
	m.InputManager.AddHandler(NewTimeAccelerationInputHandler(sdl.KeycodeRight, m.GameState))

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

	// Set the win condition callback
	m.GameState.WinCallback = m.onWinCondition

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
		case GameModeFading:
			// Update fade timer
			m.FadeTimer += deltaSeconds
			if m.FadeTimer >= m.FadeDuration {
				// Fade complete, transition to win screen
				m.GameMode = GameModeWin
			}
		case GameModeWin:
			// Win screen doesn't need updates, just handle input
		}

		m.clear()

		// Render different game modes
		switch m.GameMode {
		case GameModeGame:
			err = m.RenderManager.Render(m.Renderer)
			if err != nil {
				return fmt.Errorf("error while rendering game: %w", err)
			}
		case GameModeFading:
			// Render the game normally first
			err = m.RenderManager.Render(m.Renderer)
			if err != nil {
				return fmt.Errorf("error while rendering game during fade: %w", err)
			}

			// Apply fade overlay
			err = m.renderFadeOverlay()
			if err != nil {
				return fmt.Errorf("error while rendering fade overlay: %w", err)
			}
		case GameModeWin:
			err = m.renderWinScreen()
			if err != nil {
				return fmt.Errorf("error while rendering win screen: %w", err)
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

func (m *Main) onWinCondition(winningTank *Tank) {
	// Store the winning tank and start fade animation
	m.WinningTank = winningTank
	m.GameMode = GameModeFading
	m.FadeTimer = 0.0 // Reset fade timer
}

func (m *Main) renderFadeOverlay() error {
	// Calculate fade alpha (0 to 255 over fade duration)
	fadeProgress := m.FadeTimer / m.FadeDuration
	if fadeProgress > 1.0 {
		fadeProgress = 1.0
	}

	alpha := uint8(fadeProgress * 255)

	// Render black overlay with calculated alpha
	sdl.SetRenderDrawBlendMode(m.Renderer, sdl.BlendModeBlend)
	sdl.SetRenderDrawColor(m.Renderer, 0, 0, 0, alpha)
	rect := sdl.FRect{X: 0, Y: 0, W: float32(m.GameState.ActualWindowWidth), H: float32(m.GameState.ActualWindowHeight)}
	sdl.RenderFillRect(m.Renderer, &rect)

	// Reset blend mode
	sdl.SetRenderDrawBlendMode(m.Renderer, sdl.BlendModeNone)

	return nil
}

func (m *Main) renderWinScreen() error {
	if m.WinningTank == nil {
		return nil
	}

	// Render the game normally first (to show the leaderboard)
	err := m.RenderManager.Render(m.Renderer)
	if err != nil {
		return err
	}

	// Render semi-transparent overlay
	sdl.SetRenderDrawBlendMode(m.Renderer, sdl.BlendModeBlend)
	sdl.SetRenderDrawColor(m.Renderer, 0, 0, 0, 180) // Darker overlay for better text visibility
	rect := sdl.FRect{X: 0, Y: 0, W: float32(m.GameState.ActualWindowWidth), H: float32(m.GameState.ActualWindowHeight)}
	sdl.RenderFillRect(m.Renderer, &rect)

	// Find the AIController for the winning tank to get its name
	var winnerName string = "WINNER"
	for _, aiController := range m.GameState.AIControllers {
		if aiController.Tank == m.WinningTank {
			winnerName = m.formatAIName(aiController.RegistryName)
			break
		}
	}

	// Calculate center position for winner display
	centerX := float32(m.GameState.ActualWindowWidth / 2)
	centerY := float32(m.GameState.ActualWindowHeight / 2)

	// Render "GAME OVER" text at the top
	baseGameOverScale := 4.0
	gameOverScaleX := baseGameOverScale * m.GameState.ScaleX
	gameOverScaleY := baseGameOverScale * m.GameState.ScaleY
	gameOverText := "GAME OVER"
	gameOverWidth := float32(len(gameOverText)*6) * float32(gameOverScaleX)
	gameOverX := centerX - gameOverWidth/2
	gameOverY := float32(50 * m.GameState.ScaleY)
	m.renderBitmapTextScaled(gameOverText, gameOverX, gameOverY, 255, 255, 255, 255, gameOverScaleX, gameOverScaleY)

	// Render winning tank at center
	err = m.renderWinningTank(centerX, centerY)
	if err != nil {
		return err
	}

	// Render winner name above the tank
	baseNameScale := 3.0
	nameScaleX := baseNameScale * m.GameState.ScaleX
	nameScaleY := baseNameScale * m.GameState.ScaleY
	winnerText := fmt.Sprintf("%s WINS!", winnerName)
	textWidth := float32(len(winnerText)*6) * float32(nameScaleX)
	textX := centerX - textWidth/2
	textY := centerY - float32(80*m.GameState.ScaleY)
	m.renderBitmapTextScaled(winnerText, textX, textY, 255, 255, 0, 255, nameScaleX, nameScaleY) // Yellow text

	return nil
}

func (m *Main) formatAIName(name string) string {
	// Format AI name similar to GameStateRenderer
	if len(name) > 10 {
		return name[:10]
	}
	return name
}

func (m *Main) renderWinningTank(centerX, centerY float32) error {
	if m.WinningTank == nil || m.TankTextures == nil {
		return nil
	}

	// Get tank textures
	bottomTexture := m.TankTextures.GetBottomTexture()
	topTexture := m.TankTextures.GetTopTexture()

	if bottomTexture == nil || topTexture == nil {
		return nil
	}

	// Set color modulation for the tank color
	tankColorSDL := m.WinningTank.Color.ToSDL()
	sdl.SetTextureColorMod(bottomTexture, tankColorSDL.R, tankColorSDL.G, tankColorSDL.B)
	sdl.SetTextureAlphaMod(bottomTexture, tankColorSDL.A)
	sdl.SetTextureColorMod(topTexture, tankColorSDL.R, tankColorSDL.G, tankColorSDL.B)
	sdl.SetTextureAlphaMod(topTexture, tankColorSDL.A)

	// Scale tank size (make it larger for win screen)
	baseWidth := 80.0
	baseHeight := 112.0
	scaleFactor := 50.0 / baseWidth // Make it twice as large as normal
	scaledWidth := float32(baseWidth * scaleFactor * m.GameState.ScaleX)
	scaledHeight := float32(baseHeight * scaleFactor * m.GameState.ScaleY)

	// Calculate destination rectangle centered on position
	dstRect := &sdl.FRect{
		X: centerX - scaledWidth/2,
		Y: centerY - scaledHeight/2,
		W: scaledWidth,
		H: scaledHeight,
	}

	// Render with rotation
	adjustedRotation := m.WinningTank.Rotation + math.Pi/2
	rotationAngle := adjustedRotation * 180.0 / math.Pi
	center := &sdl.FPoint{X: scaledWidth / 2, Y: scaledHeight / 2}

	// Render tank bottom and top
	sdl.RenderTextureRotated(m.Renderer, bottomTexture, nil, dstRect, rotationAngle, center, sdl.FlipNone)
	sdl.RenderTextureRotated(m.Renderer, topTexture, nil, dstRect, rotationAngle, center, sdl.FlipNone)

	// Reset color modulation
	sdl.SetTextureColorMod(bottomTexture, 255, 255, 255)
	sdl.SetTextureAlphaMod(bottomTexture, 255)
	sdl.SetTextureColorMod(topTexture, 255, 255, 255)
	sdl.SetTextureAlphaMod(topTexture, 255)

	return nil
}

func (m *Main) renderBitmapTextScaled(text string, x, y float32, r, g, b, a uint8, scaleX, scaleY float64) {
	// Use the same bitmap font system as GameStateRenderer
	sdl.SetRenderDrawColor(m.Renderer, r, g, b, a)

	currentX := x
	for _, char := range strings.ToUpper(text) {
		pattern, exists := BitmapFont[char]
		if !exists {
			// Skip unknown characters
			currentX += float32(6.0 * scaleX) // Move forward for spacing
			continue
		}

		// Render each pixel of the character
		for row := 0; row < len(pattern); row++ {
			for col := 0; col < len(pattern[row]); col++ {
				if pattern[row][col] {
					pixelRect := &sdl.FRect{
						X: currentX + float32(float64(col)*scaleX),
						Y: y + float32(float64(row)*scaleY),
						W: float32(scaleX),
						H: float32(scaleY),
					}
					sdl.RenderFillRect(m.Renderer, pixelRect)
				}
			}
		}

		currentX += float32(6.0 * scaleX) // Move to next character position (5 pixels + 1 space)
	}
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
	// Only reset if we're in game mode or win mode
	if m.GameMode != GameModeGame && m.GameMode != GameModeWin {
		return nil
	}

	// Store current actual window dimensions to preserve scaling
	currentWindowWidth := m.GameState.ActualWindowWidth
	currentWindowHeight := m.GameState.ActualWindowHeight

	// Create a new game state with the original arena dimensions
	m.GameState = NewGameState(ArenaW, ArenaH)

	// Restore the current window dimensions to preserve scaling
	m.GameState.UpdateWindowSize(currentWindowWidth, currentWindowHeight)

	// Re-set the map reference
	m.GameState.SetGameMap(m.GameMap)

	// Re-set the hit sound callback
	m.GameState.HitSoundCallback = m.playHitSound

	// Re-set the win condition callback
	m.GameState.WinCallback = m.onWinCondition

	// Reset game mode and winning tank
	m.GameMode = GameModeGame
	m.WinningTank = nil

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
