package game

import (
	"fmt"

	"github.com/jupiterrider/purego-sdl3/img"
	"github.com/jupiterrider/purego-sdl3/sdl"
)

// Menu states
type MenuState int

const (
	MenuStateActive MenuState = iota
	MenuStateStart
	MenuStateQuit
)

type MenuButton struct {
	Rect    sdl.FRect
	Text    string
	Hovered bool
	Pressed bool
	Action  MenuState
}

type MainMenu struct {
	State             MenuState
	BackgroundTexture *sdl.Texture
	ButtonTexture     *sdl.Texture
	Buttons           []*MenuButton
	renderer          *sdl.Renderer
	WindowWidth       float64
	WindowHeight      float64
}

func NewMainMenu(renderer *sdl.Renderer) *MainMenu {
	return &MainMenu{
		State:        MenuStateActive,
		renderer:     renderer,
		Buttons:      make([]*MenuButton, 0),
		WindowWidth:  1024, // Default size
		WindowHeight: 512,
	}
}

func (mm *MainMenu) UpdateWindowSize(width, height float64) {
	mm.WindowWidth = width
	mm.WindowHeight = height
	// Recreate buttons with new dimensions
	mm.createButtons()
}

func (mm *MainMenu) Load() error {
	// Load background texture
	err := mm.loadMenuBackground()
	if err != nil {
		return fmt.Errorf("failed to load menu background: %w", err)
	}

	// Load button texture
	err = mm.loadButtonTexture()
	if err != nil {
		return fmt.Errorf("failed to load button texture: %w", err)
	}

	// Create buttons
	mm.createButtons()

	return nil
}

func (mm *MainMenu) loadMenuBackground() error {
	// Use img.LoadTexture for direct loading like in map.go
	mm.BackgroundTexture = img.LoadTexture(mm.renderer, "assets/image/menu.png")
	if mm.BackgroundTexture == nil {
		return fmt.Errorf("failed to load menu background texture: %s", sdl.GetError())
	}

	// Set proper blend mode for transparency
	sdl.SetTextureBlendMode(mm.BackgroundTexture, sdl.BlendModeBlend)

	// Set color modulation to neutral like in map.go
	success := sdl.SetTextureColorMod(mm.BackgroundTexture, 255, 255, 255)
	if !success {
		return fmt.Errorf("failed to set texture color modulation: %s", sdl.GetError())
	}

	return nil
}

func (mm *MainMenu) loadButtonTexture() error {
	// Use img.LoadTexture for direct loading like in map.go
	mm.ButtonTexture = img.LoadTexture(mm.renderer, "assets/image/button.png")
	if mm.ButtonTexture == nil {
		return fmt.Errorf("failed to load button texture: %s", sdl.GetError())
	}

	// Set proper blend mode for transparency
	sdl.SetTextureBlendMode(mm.ButtonTexture, sdl.BlendModeBlend)

	// Set color modulation to neutral like in map.go
	success := sdl.SetTextureColorMod(mm.ButtonTexture, 255, 255, 255)
	if !success {
		return fmt.Errorf("failed to set texture color modulation: %s", sdl.GetError())
	}

	return nil
}

func (mm *MainMenu) createButtons() {
	// Use current window dimensions
	w := float32(mm.WindowWidth)
	h := float32(mm.WindowHeight)

	// Button dimensions (64x16 scaled up 3x for visibility)
	buttonWidth := float32(64 * 3)
	buttonHeight := float32(16 * 3)
	buttonSpacing := float32(30) // Space between buttons

	// Center buttons vertically and horizontally
	centerX := w / 2
	centerY := h / 2

	// Position buttons around center with spacing
	startY := centerY - buttonHeight/2 - buttonSpacing/2 - buttonHeight/2
	quitY := centerY + buttonSpacing/2

	// Create Start button
	startButton := &MenuButton{
		Rect: sdl.FRect{
			X: centerX - buttonWidth/2,
			Y: startY,
			W: buttonWidth,
			H: buttonHeight,
		},
		Text:   "Start",
		Action: MenuStateStart,
	}

	// Create Quit button
	quitButton := &MenuButton{
		Rect: sdl.FRect{
			X: centerX - buttonWidth/2,
			Y: quitY,
			W: buttonWidth,
			H: buttonHeight,
		},
		Text:   "Quit",
		Action: MenuStateQuit,
	}

	mm.Buttons = []*MenuButton{startButton, quitButton}
}

func (mm *MainMenu) Update(deltaSeconds float64, mouseX, mouseY int, mousePressed bool) {
	if mm.State != MenuStateActive {
		return
	}

	// Update button states based on mouse position
	for _, button := range mm.Buttons {
		// Check if mouse is over button
		mouseInButton := float32(mouseX) >= button.Rect.X &&
			float32(mouseX) <= button.Rect.X+button.Rect.W &&
			float32(mouseY) >= button.Rect.Y &&
			float32(mouseY) <= button.Rect.Y+button.Rect.H

		button.Hovered = mouseInButton

		// Check for button press
		if mouseInButton && mousePressed {
			button.Pressed = true
			mm.State = button.Action
		} else {
			button.Pressed = false
		}
	}
}

func (mm *MainMenu) Render() error {
	// Render background
	if mm.BackgroundTexture != nil {
		err := mm.renderBackground()
		if err != nil {
			return err
		}
	}

	// Render title
	err := mm.renderTitle()
	if err != nil {
		return err
	}

	// Render buttons
	err = mm.renderButtons()
	if err != nil {
		return err
	}

	return nil
}

func (mm *MainMenu) renderBackground() error {
	// Reset renderer state
	sdl.SetRenderDrawColor(mm.renderer, 255, 255, 255, 255)
	sdl.SetRenderDrawBlendMode(mm.renderer, sdl.BlendModeBlend)

	// Reset texture state
	sdl.SetTextureColorMod(mm.BackgroundTexture, 255, 255, 255)
	sdl.SetTextureAlphaMod(mm.BackgroundTexture, 255)
	sdl.SetTextureBlendMode(mm.BackgroundTexture, sdl.BlendModeBlend)

	// Render background to fill screen
	success := sdl.RenderTexture(mm.renderer, mm.BackgroundTexture, nil, nil)
	if !success {
		return fmt.Errorf("failed to render menu background: %s", sdl.GetError())
	}

	return nil
}

func (mm *MainMenu) renderTitle() error {
	// Use current window dimensions for centering
	w := float32(mm.WindowWidth)
	h := float32(mm.WindowHeight)

	// Render white "Tank Game" title at the top center
	titleText := "Tank Game"
	titleY := h * 0.2 // 20% from top

	// Calculate text width (rough approximation: 8 pixels per character)
	textWidth := float32(len(titleText) * 8)
	titleX := (w - textWidth) / 2 // Center horizontally

	sdl.RenderDebugText(mm.renderer, titleX, titleY, titleText)
	return nil
}

func (mm *MainMenu) renderButtons() error {
	if mm.ButtonTexture == nil {
		return nil
	}

	for _, button := range mm.Buttons {
		err := mm.renderButton(button)
		if err != nil {
			return err
		}
	}

	return nil
}

func (mm *MainMenu) renderButton(button *MenuButton) error {
	// Reset renderer state
	sdl.SetRenderDrawColor(mm.renderer, 255, 255, 255, 255)
	sdl.SetRenderDrawBlendMode(mm.renderer, sdl.BlendModeBlend)

	// Set button color based on state
	if button.Pressed {
		// Darker when pressed
		sdl.SetTextureColorMod(mm.ButtonTexture, 128, 128, 128)
	} else if button.Hovered {
		// Slightly darker when hovered
		sdl.SetTextureColorMod(mm.ButtonTexture, 200, 200, 200)
	} else {
		// Normal color
		sdl.SetTextureColorMod(mm.ButtonTexture, 255, 255, 255)
	}

	sdl.SetTextureAlphaMod(mm.ButtonTexture, 255)
	sdl.SetTextureBlendMode(mm.ButtonTexture, sdl.BlendModeBlend)

	// Render button texture
	success := sdl.RenderTexture(mm.renderer, mm.ButtonTexture, nil, &button.Rect)
	if !success {
		return fmt.Errorf("failed to render button: %s", sdl.GetError())
	}

	// Render button text centered
	textWidth := float32(len(button.Text) * 8) // Rough approximation: 8 pixels per character
	textHeight := float32(12)                  // Approximate text height

	textX := button.Rect.X + (button.Rect.W-textWidth)/2  // Center horizontally
	textY := button.Rect.Y + (button.Rect.H-textHeight)/2 // Center vertically
	sdl.RenderDebugText(mm.renderer, textX, textY, button.Text)

	return nil
}

func (mm *MainMenu) IsActive() bool {
	return mm.State == MenuStateActive
}

func (mm *MainMenu) ShouldStartGame() bool {
	return mm.State == MenuStateStart
}

func (mm *MainMenu) ShouldQuit() bool {
	return mm.State == MenuStateQuit
}

func (mm *MainMenu) Reset() {
	mm.State = MenuStateActive
}

func (mm *MainMenu) Cleanup() {
	if mm.BackgroundTexture != nil {
		sdl.DestroyTexture(mm.BackgroundTexture)
		mm.BackgroundTexture = nil
	}
	if mm.ButtonTexture != nil {
		sdl.DestroyTexture(mm.ButtonTexture)
		mm.ButtonTexture = nil
	}
}
