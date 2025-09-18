package game

import (
	"fmt"
	"github.com/jupiterrider/purego-sdl3/img"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"tank-game/lib/common"
	"unsafe"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

const (
	TileSize  = 16
	TileGrass = 0
	TileWater = 1
)

type GameMap struct {
	image   image.Image
	texture *sdl.Texture
	width   int
	height  int

	// Tileset system
	tileGrid     [][]int // 2D grid of tile types
	gridWidth    int     // Number of tiles horizontally
	gridHeight   int     // Number of tiles vertically
	grassTexture *sdl.Texture
	waterTexture *sdl.Texture

	// Object system
	objectManager *ObjectManager

	// Water color detection (kept for compatibility)
	waterColor     color.RGBA
	colorTolerance uint32
}

func NewGameMap() *GameMap {
	return &GameMap{
		waterColor:     color.RGBA{R: 0x4d, G: 0x6a, B: 0x78, A: 0xff}, // #4d6a78
		colorTolerance: 20,                                             // Allow variation in water color
		width:          1052,                                           // Fixed map width
		height:         512,                                            // Fixed map height
		objectManager:  NewObjectManager(),                             // Initialize object manager
	}
}

func (gm *GameMap) Load(renderer *sdl.Renderer, mapPath string) error {
	// Calculate grid dimensions
	gm.gridWidth = (gm.width + TileSize - 1) / TileSize   // Ceiling division
	gm.gridHeight = (gm.height + TileSize - 1) / TileSize // Ceiling division

	// Initialize tile grid with grass tiles
	gm.tileGrid = make([][]int, gm.gridHeight)
	for i := range gm.tileGrid {
		gm.tileGrid[i] = make([]int, gm.gridWidth)
		for j := range gm.tileGrid[i] {
			gm.tileGrid[i][j] = TileGrass
		}
	}

	// Load grass texture
	err := gm.loadTileTexture(renderer, "assets/image/grass.png", &gm.grassTexture)
	if err != nil {
		return fmt.Errorf("failed to load grass texture: %w", err)
	}

	// Load water texture
	err = gm.loadTileTexture(renderer, "assets/image/water.png", &gm.waterTexture)
	if err != nil {
		return fmt.Errorf("failed to load water texture: %w", err)
	}

	// Set water tiles based on existing water areas
	gm.setWaterTiles()

	// Load object sprite sheet
	err = gm.objectManager.Load(renderer, "assets/image/sprite_sheet.png")
	if err != nil {
		return fmt.Errorf("failed to load object sprite sheet: %w", err)
	}

	return nil
}

func (gm *GameMap) loadTileTexture(renderer *sdl.Renderer, path string, texture **sdl.Texture) error {
	// The correct function in this library is 'img.LoadTexture'
	loadedTexture := img.LoadTexture(renderer, path)
	if loadedTexture == nil {
		return fmt.Errorf("failed to load texture from '%s': %s", path, sdl.GetError())
	}

	*texture = loadedTexture

	// Good practice: Ensure color modulation is set to neutral to avoid any tinting.
	success := sdl.SetTextureColorMod(*texture, 255, 255, 255)
	if !success {
		return fmt.Errorf("failed to set texture color modulation: %s", sdl.GetError())
	}

	return nil
}

func (gm *GameMap) uploadImageToTexture(img image.Image, texture *sdl.Texture) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create pixel buffer
	pixels := make([]uint32, width*height)

	// Convert image to RGBA8888 format
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			// Convert from 16-bit to 8-bit
			r8 := uint8(r >> 8)
			g8 := uint8(g >> 8)
			b8 := uint8(b >> 8)
			a8 := uint8(a >> 8)

			// Pack into RGBA format for SDL3 RGBA8888
			pixels[y*width+x] = uint32(r8) | (uint32(g8) << 8) | (uint32(b8) << 16) | (uint32(a8) << 24)
		}
	}

	// Update texture with pixel data
	success := sdl.UpdateTexture(texture, nil, unsafe.Pointer(&pixels[0]), int32(width*4))
	if !success {
		return fmt.Errorf("failed to update texture: %s", sdl.GetError())
	}

	return nil
}

func (gm *GameMap) setWaterTiles() {
	// Convert existing water rectangles to tile coordinates
	waterAreas := []struct {
		x, y, w, h int
	}{
		{128, 128, 128, 64}, // Main river
		{320, 192, 64, 144}, // River branch
		{704, 320, 96, 128}, // Another water area
	}

	for _, area := range waterAreas {
		// Convert pixel coordinates to tile coordinates
		startTileX := area.x / TileSize
		startTileY := area.y / TileSize
		endTileX := (area.x + area.w + TileSize - 1) / TileSize
		endTileY := (area.y + area.h + TileSize - 1) / TileSize

		// Clamp to grid bounds
		if startTileX < 0 {
			startTileX = 0
		}
		if startTileY < 0 {
			startTileY = 0
		}
		if endTileX > gm.gridWidth {
			endTileX = gm.gridWidth
		}
		if endTileY > gm.gridHeight {
			endTileY = gm.gridHeight
		}

		// Set water tiles
		for y := startTileY; y < endTileY; y++ {
			for x := startTileX; x < endTileX; x++ {
				gm.tileGrid[y][x] = TileWater
			}
		}
	}
}

func (gm *GameMap) IsWater(position common.Vector2) bool {
	// Convert world position to tile coordinates
	tileX := int(position.X) / TileSize
	tileY := int(position.Y) / TileSize

	// Check bounds
	if tileX < 0 || tileX >= gm.gridWidth || tileY < 0 || tileY >= gm.gridHeight {
		return false
	}

	// Check if tile is water
	return gm.tileGrid[tileY][tileX] == TileWater
}

func (gm *GameMap) IsValidTankPosition(position common.Vector2, tankRadius float64) bool {
	// Check multiple points around the tank's perimeter
	numChecks := 8
	for i := 0; i < numChecks; i++ {
		angle := float64(i) * 2 * math.Pi / float64(numChecks)
		checkX := position.X + math.Cos(angle)*tankRadius
		checkY := position.Y + math.Sin(angle)*tankRadius

		checkPos := common.Vector2{X: checkX, Y: checkY}
		if gm.IsWater(checkPos) {
			return false
		}
	}

	// Also check center for water
	if gm.IsWater(position) {
		return false
	}

	// Check collision with objects
	if gm.objectManager != nil && gm.objectManager.CheckCollision(position, tankRadius) {
		return false
	}

	return true
}

func (gm *GameMap) Render(renderer *sdl.Renderer) error {
	return gm.RenderScaled(renderer, 1.0, 1.0, float64(gm.width), float64(gm.height))
}

func (gm *GameMap) RenderScaled(renderer *sdl.Renderer, scaleX, scaleY, windowWidth, windowHeight float64) error {
	// Calculate scaled tile size
	scaledTileSize := float32(TileSize) * float32(scaleX)

	// Calculate how many tiles we need to fill the entire window
	tilesNeededX := int(math.Ceil(float64(windowWidth) / float64(scaledTileSize)))
	tilesNeededY := int(math.Ceil(float64(windowHeight) / float64(scaledTileSize)))

	// Render tiles to fill the entire window
	for y := 0; y < tilesNeededY; y++ {
		for x := 0; x < tilesNeededX; x++ {
			// Calculate screen position
			screenX := float32(x) * scaledTileSize
			screenY := float32(y) * scaledTileSize

			// Skip tiles that are outside the visible area (optimization)
			if screenX >= float32(windowWidth) || screenY >= float32(windowHeight) {
				continue
			}
			if screenX+scaledTileSize < 0 || screenY+scaledTileSize < 0 {
				continue
			}

			// Choose texture based on tile type (use existing grid if within bounds, otherwise default to grass)
			var texture *sdl.Texture
			if y < gm.gridHeight && x < gm.gridWidth {
				// Use existing tile data
				switch gm.tileGrid[y][x] {
				case TileGrass:
					texture = gm.grassTexture
				case TileWater:
					texture = gm.waterTexture
				default:
					texture = gm.grassTexture // Default to grass
				}
			} else {
				// Outside the original map bounds, fill with grass
				texture = gm.grassTexture
			}

			if texture == nil {
				continue // Skip if texture not loaded
			}

			// Set neutral color modulation to ensure correct color display
			sdl.SetTextureColorMod(texture, 255, 255, 255)

			// Create destination rectangle
			dstRect := &sdl.FRect{
				X: screenX,
				Y: screenY,
				W: scaledTileSize,
				H: scaledTileSize,
			}

			// Render the tile
			success := sdl.RenderTexture(renderer, texture, nil, dstRect)
			if !success {
				return fmt.Errorf("failed to render tile at (%d, %d): %s", x, y, sdl.GetError())
			}
		}
	}

	// Render objects on top of tiles
	err := gm.objectManager.Render(renderer, scaleX, scaleY)
	if err != nil {
		return fmt.Errorf("failed to render objects: %w", err)
	}

	return nil
}

func (gm *GameMap) Cleanup() {
	if gm.texture != nil {
		sdl.DestroyTexture(gm.texture)
		gm.texture = nil
	}
	if gm.grassTexture != nil {
		sdl.DestroyTexture(gm.grassTexture)
		gm.grassTexture = nil
	}
	if gm.waterTexture != nil {
		sdl.DestroyTexture(gm.waterTexture)
		gm.waterTexture = nil
	}
	if gm.objectManager != nil {
		gm.objectManager.Cleanup()
	}
}

func (gm *GameMap) GetWidth() int {
	return gm.width
}

func (gm *GameMap) GetHeight() int {
	return gm.height
}

// PlaceObject places an object at the specified position on the map
func (gm *GameMap) PlaceObject(objectID int, position common.Vector2) error {
	if gm.objectManager == nil {
		return fmt.Errorf("object manager not initialized")
	}
	return gm.objectManager.PlaceObject(objectID, position)
}

// RemoveObject removes an object at the specified position
func (gm *GameMap) RemoveObject(position common.Vector2) bool {
	if gm.objectManager == nil {
		return false
	}
	return gm.objectManager.RemoveObject(position)
}

// GetObjectManager returns the object manager for advanced operations
func (gm *GameMap) GetObjectManager() *ObjectManager {
	return gm.objectManager
}

// ClearAllObjects removes all placed objects from the map
func (gm *GameMap) ClearAllObjects() {
	if gm.objectManager != nil {
		gm.objectManager.ClearAllObjects()
	}
}
