package game

import (
	"fmt"
	"image"
	_ "image/png"
	"math"
	"os"
	"sort"
	"strings"
	"unsafe"

	"github.com/jupiterrider/purego-sdl3/img"
	"github.com/jupiterrider/purego-sdl3/sdl"
	"tank-game/lib/common"
)

type LeaderboardEntry struct {
	Name      string
	HP        int
	MaxHP     int
	IsAlive   bool
	Color     common.Color
	Placement int // 0 = no placement yet, 1 = 1st place, 2 = 2nd place, etc.
}

type GameStateRenderer struct {
	gameState        *GameState
	tankTextures     *TankTextures
	heartTexture     *sdl.Texture
	explosionTexture *sdl.Texture
	renderer         *sdl.Renderer
}

func NewGameStateRenderer(gameState *GameState, tankTextures *TankTextures, renderer *sdl.Renderer) *GameStateRenderer {
	gsr := &GameStateRenderer{
		gameState:    gameState,
		tankTextures: tankTextures,
		renderer:     renderer,
	}

	// Load heart texture
	gsr.loadHeartTexture()

	// Load explosion texture
	gsr.loadExplosionTexture()

	return gsr
}

func (gsr *GameStateRenderer) loadHeartTexture() error {
	// Load the heart image file
	file, err := os.Open("assets/image/heart.png")
	if err != nil {
		return err
	}
	defer file.Close()

	// Decode the image
	decodedImg, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	bounds := decodedImg.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create SDL texture
	gsr.heartTexture = sdl.CreateTexture(gsr.renderer, sdl.PixelFormatRGBA8888, sdl.TextureAccessStatic, int32(width), int32(height))
	if gsr.heartTexture == nil {
		return fmt.Errorf("failed to create heart texture: %s", sdl.GetError())
	}

	// Convert image to RGBA format and upload to texture
	return gsr.uploadImageToTexture(decodedImg, gsr.heartTexture)
}

func (gsr *GameStateRenderer) loadExplosionTexture() error {
	// Use the same SDL3 Image functionality as map PNG loading
	gsr.explosionTexture = img.LoadTexture(gsr.renderer, "assets/image/explosion.png")
	if gsr.explosionTexture == nil {
		return fmt.Errorf("failed to load explosion texture from 'assets/image/explosion.png': %s", sdl.GetError())
	}

	// Good practice: Ensure color modulation is set to neutral to avoid any tinting.
	success := sdl.SetTextureColorMod(gsr.explosionTexture, 255, 255, 255)
	if !success {
		return fmt.Errorf("failed to set explosion texture color modulation: %s", sdl.GetError())
	}

	return nil
}

func (gsr *GameStateRenderer) uploadImageToTexture(img image.Image, texture *sdl.Texture) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create RGBA pixel data
	pixels := make([]uint8, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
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

// formatAIName formats an AI registry name for display
// Capitalizes the first letter and replaces underscores with spaces
func formatAIName(name string) string {
	if name == "" {
		return name
	}

	// Replace underscores with spaces
	formatted := strings.ReplaceAll(name, "_", " ")

	// Capitalize the first letter
	if len(formatted) > 0 {
		formatted = strings.ToUpper(string(formatted[0])) + formatted[1:]
	}

	return formatted
}

// formatPlacement formats a placement number with appropriate suffix (1st, 2nd, 3rd, etc.)
func formatPlacement(placement int) string {
	if placement <= 0 {
		return ""
	}

	suffix := "th"
	switch placement % 10 {
	case 1:
		if placement%100 != 11 {
			suffix = "st"
		}
	case 2:
		if placement%100 != 12 {
			suffix = "nd"
		}
	case 3:
		if placement%100 != 13 {
			suffix = "rd"
		}
	}

	return fmt.Sprintf("%d%s", placement, suffix)
}

// Simple bitmap font rendering using SDL rectangles
// Each character is represented as a 5x7 pixel grid
var BitmapFont = map[rune][][]bool{
	'A': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
	},
	'B': {
		{true, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, false},
	},
	'C': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'D': {
		{true, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, false},
	},
	'E': {
		{true, true, true, true, true},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, true, true, true, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, true, true, true, true},
	},
	'F': {
		{true, true, true, true, true},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, true, true, true, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
	},
	'G': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, false},
		{true, false, true, true, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'H': {
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
	},
	'I': {
		{true, true, true, true, true},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{true, true, true, true, true},
	},
	'J': {
		{true, true, true, true, true},
		{false, false, false, true, false},
		{false, false, false, true, false},
		{false, false, false, true, false},
		{false, false, false, true, false},
		{true, false, false, true, false},
		{false, true, true, false, false},
	},
	'K': {
		{true, false, false, false, true},
		{true, false, false, true, false},
		{true, false, true, false, false},
		{true, true, false, false, false},
		{true, false, true, false, false},
		{true, false, false, true, false},
		{true, false, false, false, true},
	},
	'L': {
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, true, true, true, true},
	},
	'M': {
		{true, false, false, false, true},
		{true, true, false, true, true},
		{true, false, true, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
	},
	'N': {
		{true, false, false, false, true},
		{true, true, false, false, true},
		{true, false, true, false, true},
		{true, false, false, true, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
	},
	'O': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'P': {
		{true, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
	},
	'Q': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, true, false, true},
		{true, false, false, true, false},
		{false, true, true, false, true},
	},
	'R': {
		{true, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, true, true, true, false},
		{true, false, true, false, false},
		{true, false, false, true, false},
		{true, false, false, false, true},
	},
	'S': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, false},
		{false, true, true, true, false},
		{false, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'T': {
		{true, true, true, true, true},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
	},
	'U': {
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'V': {
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, false, true, false},
		{false, true, false, true, false},
		{false, false, true, false, false},
	},
	'W': {
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{true, false, true, false, true},
		{true, false, true, false, true},
		{true, true, false, true, true},
		{true, false, false, false, true},
	},
	'X': {
		{true, false, false, false, true},
		{false, true, false, true, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, true, false, true, false},
		{true, false, false, false, true},
	},
	'Y': {
		{true, false, false, false, true},
		{false, true, false, true, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
	},
	'Z': {
		{true, true, true, true, true},
		{false, false, false, true, false},
		{false, false, true, false, false},
		{false, true, false, false, false},
		{true, false, false, false, false},
		{true, false, false, false, false},
		{true, true, true, true, true},
	},
	' ': {
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
	},
	'0': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, true, true},
		{true, false, true, false, true},
		{true, true, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'1': {
		{false, false, true, false, false},
		{false, true, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, false, true, false, false},
		{false, true, true, true, false},
	},
	'2': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{false, false, false, false, true},
		{false, false, false, true, false},
		{false, false, true, false, false},
		{false, true, false, false, false},
		{true, true, true, true, true},
	},
	'3': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{false, false, false, false, true},
		{false, false, true, true, false},
		{false, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'4': {
		{false, false, false, true, false},
		{false, false, true, true, false},
		{false, true, false, true, false},
		{true, false, false, true, false},
		{true, true, true, true, true},
		{false, false, false, true, false},
		{false, false, false, true, false},
	},
	'5': {
		{true, true, true, true, true},
		{true, false, false, false, false},
		{true, true, true, true, false},
		{false, false, false, false, true},
		{false, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'6': {
		{false, false, true, true, false},
		{false, true, false, false, false},
		{true, false, false, false, false},
		{true, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'7': {
		{true, true, true, true, true},
		{false, false, false, false, true},
		{false, false, false, true, false},
		{false, false, true, false, false},
		{false, true, false, false, false},
		{false, true, false, false, false},
		{false, true, false, false, false},
	},
	'8': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, false},
	},
	'9': {
		{false, true, true, true, false},
		{true, false, false, false, true},
		{true, false, false, false, true},
		{false, true, true, true, true},
		{false, false, false, false, true},
		{false, false, false, true, false},
		{false, true, true, false, false},
	},
	'-': {
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{true, true, true, true, true},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
	},
}

// renderBitmapText renders text using the bitmap font
func (gsr *GameStateRenderer) renderBitmapText(renderer *sdl.Renderer, text string, x, y float32, r, g, b, a uint8) {
	gsr.renderBitmapTextScaled(renderer, text, x, y, r, g, b, a, 1.0, 1.0)
}

// renderBitmapTextScaled renders text using the bitmap font with scaling
func (gsr *GameStateRenderer) renderBitmapTextScaled(renderer *sdl.Renderer, text string, x, y float32, r, g, b, a uint8, scaleX, scaleY float64) {
	sdl.SetRenderDrawColor(renderer, r, g, b, a)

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
					sdl.RenderFillRect(renderer, pixelRect)
				}
			}
		}

		currentX += float32(6.0 * scaleX) // Move to next character position (5 pixels + 1 space)
	}
}

// getLeaderboardData collects and sorts tank information for the leaderboard
func (gsr *GameStateRenderer) getLeaderboardData() []LeaderboardEntry {
	var entries []LeaderboardEntry

	// Collect data from all AI controllers
	for _, aiController := range gsr.gameState.AIControllers {
		if aiController == nil || aiController.Tank == nil {
			continue
		}

		tank := aiController.Tank
		name := formatAIName(aiController.RegistryName)

		entry := LeaderboardEntry{
			Name:      name,
			HP:        tank.Health,
			MaxHP:     tank.MaxHealth,
			IsAlive:   tank.IsAlive,
			Color:     tank.Color,
			Placement: aiController.Placement,
		}

		entries = append(entries, entry)
	}

	// Sort entries by placement (alive tanks first, then by placement for dead tanks)
	sort.Slice(entries, func(i, j int) bool {
		// Alive tanks come first
		if entries[i].IsAlive && !entries[j].IsAlive {
			return true
		}
		if !entries[i].IsAlive && entries[j].IsAlive {
			return false
		}

		// If both are alive, sort alphabetically
		if entries[i].IsAlive && entries[j].IsAlive {
			return entries[i].Name < entries[j].Name
		}

		// If both are dead, sort by placement (lower placement number = better rank)
		if entries[i].Placement != entries[j].Placement {
			return entries[i].Placement < entries[j].Placement
		}

		// If same placement (shouldn't happen), sort alphabetically
		return entries[i].Name < entries[j].Name
	})

	return entries
}

// renderLeaderboard renders the leaderboard as a full vertical strip on the right side of the screen
func (gsr *GameStateRenderer) renderLeaderboard(renderer *sdl.Renderer) error {
	entries := gsr.getLeaderboardData()
	if len(entries) == 0 {
		return nil
	}

	// Leaderboard strip dimensions - full height vertical strip on right side
	// Scale the leaderboard width proportionally with window scaling
	baseStripWidth := 200.0 // Base width in pixels
	stripWidth := float32(baseStripWidth * gsr.gameState.ScaleX)
	stripHeight := float32(gsr.gameState.ActualWindowHeight)

	// Position at actual window's right edge using stored actual dimensions
	stripX := float32(gsr.gameState.ActualWindowWidth) - stripWidth
	stripY := float32(0)

	// Set blend mode for transparency
	sdl.SetRenderDrawBlendMode(renderer, sdl.BlendModeBlend)

	// Draw dark gray background for the entire strip
	stripRect := &sdl.FRect{
		X: stripX,
		Y: stripY,
		W: stripWidth,
		H: stripHeight,
	}
	sdl.SetRenderDrawColor(renderer, 64, 64, 64, 255) // Dark gray, fully opaque
	sdl.RenderFillRect(renderer, stripRect)

	// Calculate dimensions for each player entry box - scale all dimensions
	baseEntryHeight := 40.0  // Base height of each player box
	baseEntryPadding := 5.0  // Base padding between entries
	baseEntryMargin := 10.0  // Base margin from edges
	baseColorBoxSize := 20.0 // Base size of the color indicator box

	entryHeight := float32(baseEntryHeight * gsr.gameState.ScaleY)
	entryPadding := float32(baseEntryPadding * gsr.gameState.ScaleY)
	entryMargin := float32(baseEntryMargin * gsr.gameState.ScaleX)
	colorBoxSize := float32(baseColorBoxSize * gsr.gameState.ScaleX)

	// Starting Y position for entries
	currentY := entryPadding

	// Render each player entry in a white box
	for _, entry := range entries {
		// White box for player entry
		entryRect := &sdl.FRect{
			X: stripX + entryMargin,
			Y: currentY,
			W: stripWidth - (entryMargin * 2),
			H: entryHeight,
		}

		// Draw white background for entry
		sdl.SetRenderDrawColor(renderer, 255, 255, 255, 255) // White
		sdl.RenderFillRect(renderer, entryRect)

		// Draw black border around entry box
		sdl.SetRenderDrawColor(renderer, 0, 0, 0, 255) // Black
		sdl.RenderRect(renderer, entryRect)

		// Color indicator box - small colored square before name
		colorBoxRect := &sdl.FRect{
			X: entryRect.X + 5,
			Y: entryRect.Y + (entryHeight-colorBoxSize)/2, // Center vertically
			W: colorBoxSize,
			H: colorBoxSize,
		}

		// Get tank color and render color box
		tankColorSDL := entry.Color.ToSDL()
		sdl.SetRenderDrawColor(renderer, tankColorSDL.R, tankColorSDL.G, tankColorSDL.B, tankColorSDL.A)
		sdl.RenderFillRect(renderer, colorBoxRect)

		// Black border around color box
		sdl.SetRenderDrawColor(renderer, 0, 0, 0, 255) // Black
		sdl.RenderRect(renderer, colorBoxRect)

		// Text positioning - scale the offsets
		baseTextOffset := 10.0 // Base offset after color box
		baseNameYOffset := 8.0 // Base Y offset for name
		baseHpYOffset := 22.0  // Base Y offset for HP

		textStartX := entryRect.X + colorBoxSize + float32(baseTextOffset*gsr.gameState.ScaleX)
		nameY := entryRect.Y + float32(baseNameYOffset*gsr.gameState.ScaleY)
		hpY := entryRect.Y + float32(baseHpYOffset*gsr.gameState.ScaleY)

		// Render player name - black text, grayed if dead
		nameColor := uint8(0) // Black for alive tanks
		if !entry.IsAlive {
			nameColor = 128 // Gray for dead tanks
		}

		// Create display name with placement for dead tanks
		displayName := entry.Name
		if !entry.IsAlive && entry.Placement > 0 {
			placementText := formatPlacement(entry.Placement)
			displayName = fmt.Sprintf("%s - %s", entry.Name, placementText)
		}

		gsr.renderBitmapTextScaled(renderer, displayName, textStartX, nameY, nameColor, nameColor, nameColor, 255, gsr.gameState.ScaleX, gsr.gameState.ScaleY)

		// Render HP text
		hpText := fmt.Sprintf("HP %d", entry.HP)

		// HP color based on health percentage
		healthPercent := float32(entry.HP) / float32(entry.MaxHP)
		var hpR, hpG, hpB uint8
		if healthPercent > 0.6 {
			hpR, hpG, hpB = 0, 150, 0 // Dark green for high health
		} else if healthPercent > 0.3 {
			hpR, hpG, hpB = 200, 150, 0 // Dark yellow for medium health
		} else {
			hpR, hpG, hpB = 180, 0, 0 // Dark red for low health
		}

		gsr.renderBitmapTextScaled(renderer, hpText, textStartX, hpY, hpR, hpG, hpB, 255, gsr.gameState.ScaleX, gsr.gameState.ScaleY)

		// Move to next entry position
		currentY += entryHeight + entryPadding
	}

	// Reset blend mode
	sdl.SetRenderDrawBlendMode(renderer, sdl.BlendModeNone)

	return nil
}

func (gsr *GameStateRenderer) Render(renderer *sdl.Renderer) error {
	// Render tanks
	for i, tank := range gsr.gameState.Tanks {
		if !tank.IsAlive {
			continue
		}

		err := gsr.renderTank(renderer, tank, i)
		if err != nil {
			return err
		}
	}

	// Render debug collision circles if debug mode is enabled
	if gsr.gameState.DebugMode {
		err := gsr.renderDebugCollisionCircles(renderer)
		if err != nil {
			return err
		}
	}

	// Render projectiles
	for _, projectile := range gsr.gameState.Projectiles {
		if !projectile.IsActive {
			continue
		}

		err := gsr.renderProjectile(renderer, projectile)
		if err != nil {
			return err
		}
	}

	// Render explosions
	err := gsr.renderExplosions(renderer)
	if err != nil {
		return err
	}

	// Render health popups
	err = gsr.renderHealthPopups(renderer)
	if err != nil {
		return err
	}

	// Render leaderboard
	err = gsr.renderLeaderboard(renderer)
	if err != nil {
		return err
	}

	// Render debug mode text if enabled
	if gsr.gameState.DebugMode {
		gsr.renderBitmapText(renderer, "DEBUG MODE", 10, 10, 255, 255, 255, 255)
	}

	// Render pause text if game is paused
	if gsr.gameState.IsPaused {
		// Calculate center position for "PAUSED" text with proper scaling
		// Each character is 6 pixels wide (5 + 1 space), "PAUSED" has 6 characters
		// Character height is 8 pixels
		baseTextWidth := 6 * 6.0 // 6 characters * 6 pixels per character
		baseTextHeight := 8.0    // 8 pixels height

		// Apply scaling factors
		scaledTextWidth := float32(baseTextWidth * gsr.gameState.ScaleX)
		scaledTextHeight := float32(baseTextHeight * gsr.gameState.ScaleY)

		// Calculate center position using actual window dimensions
		centerX := float32(gsr.gameState.ActualWindowWidth)/2 - scaledTextWidth/2
		centerY := float32(gsr.gameState.ActualWindowHeight)/2 - scaledTextHeight/2

		// Use scaled text rendering
		gsr.renderBitmapTextScaled(renderer, "PAUSED", centerX, centerY, 255, 255, 255, 255, gsr.gameState.ScaleX, gsr.gameState.ScaleY)
	}

	return nil
}

func (gsr *GameStateRenderer) renderTank(renderer *sdl.Renderer, tank *Tank, index int) error {
	// Transform tank position to screen coordinates
	tankPos := tank.Position
	screenX, screenY := gsr.gameState.GameToScreen(tankPos.X, tankPos.Y)

	// Use image-based rendering if we have tank textures loaded
	if gsr.tankTextures != nil {
		// Get the base textures (white with black borders)
		bottomTexture := gsr.tankTextures.GetBottomTexture()
		topTexture := gsr.tankTextures.GetTopTexture()

		if bottomTexture == nil || topTexture == nil {
			// Fall back to procedural rendering if textures failed to load
			return gsr.renderTankFallback(renderer, tank, index, screenX, screenY)
		}

		// Set color modulation for the tank color
		tankColorSDL := tank.Color.ToSDL()
		sdl.SetTextureColorMod(bottomTexture, tankColorSDL.R, tankColorSDL.G, tankColorSDL.B)
		sdl.SetTextureAlphaMod(bottomTexture, tankColorSDL.A)
		sdl.SetTextureColorMod(topTexture, tankColorSDL.R, tankColorSDL.G, tankColorSDL.B)
		sdl.SetTextureAlphaMod(topTexture, tankColorSDL.A)

		// Get original texture dimensions (80x112 as specified)
		baseWidth := 80.0
		baseHeight := 112.0

		// Scale tank size based on current scaling factors
		// The original tank was 25x25, so we scale the images to maintain similar size
		scaleFactor := 25.0 / baseWidth // Scale to match original tank size
		scaledWidth := float32(baseWidth * scaleFactor * gsr.gameState.ScaleX)
		scaledHeight := float32(baseHeight * scaleFactor * gsr.gameState.ScaleY)

		// Calculate destination rectangle centered on tank position
		dstRect := &sdl.FRect{
			X: float32(screenX) - scaledWidth/2,
			Y: float32(screenY) - scaledHeight/2,
			W: scaledWidth,
			H: scaledHeight,
		}

		// Adjust rotation so bottom of PNG faces forward (0 rotation = downward)
		// Add 90 degrees (π/2 radians) so that 0 rotation points down instead of right
		adjustedRotation := tank.Rotation + math.Pi/2
		rotationAngle := adjustedRotation * 180.0 / math.Pi // Convert radians to degrees
		center := &sdl.FPoint{X: scaledWidth / 2, Y: scaledHeight / 2}

		// Render tank bottom (body) with rotation
		success := sdl.RenderTextureRotated(renderer, bottomTexture, nil, dstRect, rotationAngle, center, sdl.FlipNone)
		if !success {
			return fmt.Errorf("failed to render tank bottom: %s", sdl.GetError())
		}

		// Render tank top (turret) with rotation
		success = sdl.RenderTextureRotated(renderer, topTexture, nil, dstRect, rotationAngle, center, sdl.FlipNone)
		if !success {
			return fmt.Errorf("failed to render tank top: %s", sdl.GetError())
		}

		// Reset color modulation to white for other textures
		sdl.SetTextureColorMod(bottomTexture, 255, 255, 255)
		sdl.SetTextureAlphaMod(bottomTexture, 255)
		sdl.SetTextureColorMod(topTexture, 255, 255, 255)
		sdl.SetTextureAlphaMod(topTexture, 255)
	} else {
		// Fallback to original rendering if textures aren't loaded
		return gsr.renderTankFallback(renderer, tank, index, screenX, screenY)
	}

	// Health bar
	gsr.renderHealthBar(renderer, tank, screenX, screenY)

	return nil
}

func (gsr *GameStateRenderer) renderTankFallback(renderer *sdl.Renderer, tank *Tank, index int, screenX, screenY float64) error {
	// Fallback to original rendering if textures aren't loaded
	c := tank.Color.ToSDL()
	sdl.SetRenderDrawColor(renderer, c.R, c.G, c.B, c.A)

	baseTankSize := 25.0
	scaledTankSize := float32(baseTankSize * gsr.gameState.ScaleX)
	tankRect := &sdl.FRect{
		X: float32(screenX) - scaledTankSize/2,
		Y: float32(screenY) - scaledTankSize/2,
		W: scaledTankSize,
		H: scaledTankSize,
	}
	sdl.RenderFillRect(renderer, tankRect)

	// Tank barrel (single line showing tank direction and barrel)
	// Adjust rotation so bottom faces forward (same as texture rendering)
	adjustedRotation := tank.Rotation + math.Pi/2
	baseBarrelLength := -5.0
	scaledBarrelLength := float32(baseBarrelLength * gsr.gameState.ScaleX)
	barrelEndX := float32(screenX) + float32(math.Cos(adjustedRotation))*scaledBarrelLength
	barrelEndY := float32(screenY) + float32(math.Sin(adjustedRotation))*scaledBarrelLength

	sdl.RenderLine(renderer, float32(screenX), float32(screenY), barrelEndX, barrelEndY)

	return nil
}

func (gsr *GameStateRenderer) renderHealthBar(renderer *sdl.Renderer, tank *Tank, screenX, screenY float64) {
	baseBarWidth := 30.0
	baseBarHeight := 4.0
	baseBarOffsetY := -20.0

	scaledBarWidth := float32(baseBarWidth * gsr.gameState.ScaleX)
	scaledBarHeight := float32(baseBarHeight * gsr.gameState.ScaleY)
	scaledBarOffsetY := float32(baseBarOffsetY * gsr.gameState.ScaleY)

	barX := float32(screenX) - scaledBarWidth/2
	barY := float32(screenY) + scaledBarOffsetY

	// Background (red)
	sdl.SetRenderDrawColor(renderer, 255, 0, 0, 255)
	bgRect := &sdl.FRect{X: barX, Y: barY, W: scaledBarWidth, H: scaledBarHeight}
	sdl.RenderFillRect(renderer, bgRect)

	// Health (green)
	healthPercent := float32(tank.Health) / float32(tank.MaxHealth)
	healthWidth := scaledBarWidth * healthPercent

	sdl.SetRenderDrawColor(renderer, 0, 255, 0, 255)
	healthRect := &sdl.FRect{X: barX, Y: barY, W: healthWidth, H: scaledBarHeight}
	sdl.RenderFillRect(renderer, healthRect)
}

func (gsr *GameStateRenderer) renderProjectile(renderer *sdl.Renderer, projectile *Projectile) error {
	// Transform projectile position to screen coordinates
	screenX, screenY := gsr.gameState.GameToScreen(projectile.Position.X, projectile.Position.Y)

	// Render projectile as small yellow circle
	sdl.SetRenderDrawColor(renderer, 255, 255, 0, 255) // Yellow

	// Scale projectile size based on current scaling factors
	baseSize := 3.0
	scaledSize := float32(baseSize * gsr.gameState.ScaleX)
	projectileRect := &sdl.FRect{
		X: float32(screenX) - scaledSize/2,
		Y: float32(screenY) - scaledSize/2,
		W: scaledSize,
		H: scaledSize,
	}
	sdl.RenderFillRect(renderer, projectileRect)

	return nil
}

// renderDebugCollisionCircles draws white circles around tanks to visualize collision boxes
func (gsr *GameStateRenderer) renderDebugCollisionCircles(renderer *sdl.Renderer) error {
	// Set color to white for collision circles
	sdl.SetRenderDrawColor(renderer, 255, 255, 255, 255)

	for _, tank := range gsr.gameState.Tanks {
		if !tank.IsAlive {
			continue
		}

		// Transform tank position to screen coordinates
		screenX, screenY := gsr.gameState.GameToScreen(tank.Position.X, tank.Position.Y)

		// Scale the collision radius based on current scaling factors
		scaledRadius := float32(TankRadius * gsr.gameState.ScaleX)

		// Draw circle using the helper function
		gsr.drawCircle(renderer, int32(screenX), int32(screenY), int32(scaledRadius))
	}

	return nil
}

// drawCircle draws a circle outline using SDL line drawing
func (gsr *GameStateRenderer) drawCircle(renderer *sdl.Renderer, centerX, centerY, radius int32) {
	// Use Bresenham's circle algorithm to draw circle outline
	x := radius
	y := int32(0)
	err := int32(0)

	for x >= y {
		// Draw 8 points for each octant (convert to float32 for SDL)
		sdl.RenderPoint(renderer, float32(centerX+x), float32(centerY+y))
		sdl.RenderPoint(renderer, float32(centerX+y), float32(centerY+x))
		sdl.RenderPoint(renderer, float32(centerX-y), float32(centerY+x))
		sdl.RenderPoint(renderer, float32(centerX-x), float32(centerY+y))
		sdl.RenderPoint(renderer, float32(centerX-x), float32(centerY-y))
		sdl.RenderPoint(renderer, float32(centerX-y), float32(centerY-x))
		sdl.RenderPoint(renderer, float32(centerX+y), float32(centerY-x))
		sdl.RenderPoint(renderer, float32(centerX+x), float32(centerY-y))

		if err <= 0 {
			y++
			err += 2*y + 1
		}

		if err > 0 {
			x--
			err -= 2*x + 1
		}
	}
}

func (gsr *GameStateRenderer) renderHealthPopups(renderer *sdl.Renderer) error {
	if gsr.heartTexture == nil {
		return nil // Skip if heart texture failed to load
	}

	for _, popup := range gsr.gameState.HealthPopups {
		// Calculate fade-out alpha based on lifetime
		fadeProgress := popup.Lifetime / popup.MaxLifetime
		alpha := uint8((1.0 - fadeProgress) * 255.0)

		if alpha == 0 {
			continue // Skip fully faded popups
		}

		// Transform popup position to screen coordinates
		screenX, screenY := gsr.gameState.GameToScreen(popup.Position.X, popup.Position.Y)

		// Offset popup above the tank
		popupOffsetY := -40.0 * gsr.gameState.ScaleY
		screenY += popupOffsetY

		// Heart texture size (16x16 as specified in the issue)
		heartSize := 16.0
		scaledHeartSize := float32(heartSize * gsr.gameState.ScaleX)

		// Render heart texture
		heartRect := &sdl.FRect{
			X: float32(screenX) - scaledHeartSize/2,
			Y: float32(screenY) - scaledHeartSize/2,
			W: scaledHeartSize,
			H: scaledHeartSize,
		}

		// Set alpha for fade-out
		sdl.SetTextureAlphaMod(gsr.heartTexture, alpha)
		success := sdl.RenderTexture(renderer, gsr.heartTexture, nil, heartRect)
		if !success {
			return fmt.Errorf("failed to render heart texture: %s", sdl.GetError())
		}

		// Reset alpha
		sdl.SetTextureAlphaMod(gsr.heartTexture, 255)

		// Render text behind the heart (as specified in the issue)
		textOffsetX := 20.0 * gsr.gameState.ScaleX
		textX := float32(screenX + textOffsetX)
		textY := float32(screenY)

		// Use debug text rendering with fade-out (we'll need to modify this for alpha)
		sdl.RenderDebugText(renderer, textX, textY, popup.Text)
	}

	return nil
}

func (gsr *GameStateRenderer) renderExplosions(renderer *sdl.Renderer) error {
	if gsr.explosionTexture == nil {
		return nil // Skip if explosion texture failed to load
	}

	for _, explosion := range gsr.gameState.Explosions {
		if !explosion.IsActive {
			continue
		}

		// Transform explosion position to screen coordinates
		screenX, screenY := gsr.gameState.GameToScreen(explosion.Position.X, explosion.Position.Y)

		// Get the source rectangle for the current frame
		srcX, srcY, srcWidth, srcHeight := explosion.GetFrameRect()
		srcRect := &sdl.FRect{
			X: float32(srcX),
			Y: float32(srcY),
			W: float32(srcWidth),
			H: float32(srcHeight),
		}

		// Calculate destination size (scale to match tank size approximately)
		explosionSize := 50.0 // Base size in game units
		scaledWidth := float32(explosionSize * gsr.gameState.ScaleX)
		scaledHeight := float32(explosionSize * gsr.gameState.ScaleY)

		// Calculate destination rectangle centered on explosion position
		dstRect := &sdl.FRect{
			X: float32(screenX) - scaledWidth/2,
			Y: float32(screenY) - scaledHeight/2,
			W: scaledWidth,
			H: scaledHeight,
		}

		// Render the explosion frame
		success := sdl.RenderTexture(renderer, gsr.explosionTexture, srcRect, dstRect)
		if !success {
			return fmt.Errorf("failed to render explosion: %s", sdl.GetError())
		}
	}

	return nil
}

func (gsr *GameStateRenderer) Cleanup() {
	if gsr.heartTexture != nil {
		sdl.DestroyTexture(gsr.heartTexture)
		gsr.heartTexture = nil
	}
	if gsr.explosionTexture != nil {
		sdl.DestroyTexture(gsr.explosionTexture)
		gsr.explosionTexture = nil
	}
}

func (gsr *GameStateRenderer) RenderLayer() float64 {
	return 1 // Render above background but below UI
}
