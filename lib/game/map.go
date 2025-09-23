package game

import (
	"fmt"
	"github.com/jupiterrider/purego-sdl3/img"
	"github.com/jupiterrider/purego-sdl3/sdl"
	"image/color"
	_ "image/png"
	"math"
	"math/rand"
	"tank-game/lib/common"
	"time"
)

const (
	TileSize        = 16
	TileGrass       = 0
	TileWater       = 1
	GrassSheetSize  = 64 // 64x64 grass sheet
	GrassTileSize   = 16 // Each tile is 16x16
	GrassSheetTiles = 4  // 4x4 grid of tiles in the sheet
)

type GameMap struct {
	texture *sdl.Texture
	width   int
	height  int

	// Tileset system
	tileGrid     [][]int // 2D grid of tile types
	gridWidth    int     // Number of tiles horizontally
	gridHeight   int     // Number of tiles vertically
	grassTexture *sdl.Texture
	waterTexture *sdl.Texture

	// Grass sheet system - stores which tile from the 4x4 grid to use for each position
	grassTileGrid [][]int // 2D grid storing tile indices (0-15) from grass sheet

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
	}
}

func (gm *GameMap) Load(renderer *sdl.Renderer, mapPath string) error {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Calculate grid dimensions
	gm.gridWidth = (gm.width + TileSize - 1) / TileSize   // Ceiling division
	gm.gridHeight = (gm.height + TileSize - 1) / TileSize // Ceiling division

	// Initialize tile grid with grass tiles
	gm.tileGrid = make([][]int, gm.gridHeight)
	gm.grassTileGrid = make([][]int, gm.gridHeight)
	for i := range gm.tileGrid {
		gm.tileGrid[i] = make([]int, gm.gridWidth)
		gm.grassTileGrid[i] = make([]int, gm.gridWidth)
		for j := range gm.tileGrid[i] {
			gm.tileGrid[i][j] = TileGrass
			// Randomly select a tile from the 4x4 grass sheet (0-15)
			gm.grassTileGrid[i][j] = rand.Intn(GrassSheetTiles * GrassSheetTiles)
		}
	}

	// Load grass sheet texture
	err := gm.loadTileTexture(renderer, "assets/image/grass_sheet.png", &gm.grassTexture)
	if err != nil {
		return fmt.Errorf("failed to load grass sheet texture: %w", err)
	}

	// Load water texture
	err = gm.loadTileTexture(renderer, "assets/image/water.png", &gm.waterTexture)
	if err != nil {
		return fmt.Errorf("failed to load water texture: %w", err)
	}

	// Set water tiles based on existing water areas
	gm.setWaterTiles()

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

func (gm *GameMap) setWaterTiles() {
	// Convert existing water rectangles to tile coordinates
	waterAreas := []struct {
		x, y, w, h int
	}{}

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

			// Choose texture and source rectangle based on tile type
			var texture *sdl.Texture
			var srcRect *sdl.FRect

			if y < gm.gridHeight && x < gm.gridWidth {
				// Use existing tile data
				switch gm.tileGrid[y][x] {
				case TileGrass:
					texture = gm.grassTexture
					// Calculate source rectangle for the random grass tile
					tileIndex := gm.grassTileGrid[y][x]
					tileX := tileIndex % GrassSheetTiles
					tileY := tileIndex / GrassSheetTiles
					srcRect = &sdl.FRect{
						X: float32(tileX * GrassTileSize),
						Y: float32(tileY * GrassTileSize),
						W: float32(GrassTileSize),
						H: float32(GrassTileSize),
					}
				case TileWater:
					texture = gm.waterTexture
					srcRect = nil // Use entire water texture
				default:
					texture = gm.grassTexture
					// Default to first grass tile (0,0)
					srcRect = &sdl.FRect{
						X: 0,
						Y: 0,
						W: float32(GrassTileSize),
						H: float32(GrassTileSize),
					}
				}
			} else {
				// Outside the original map bounds, fill with random grass
				texture = gm.grassTexture
				// Generate a random tile for areas outside the original map
				randomTileIndex := rand.Intn(GrassSheetTiles * GrassSheetTiles)
				tileX := randomTileIndex % GrassSheetTiles
				tileY := randomTileIndex / GrassSheetTiles
				srcRect = &sdl.FRect{
					X: float32(tileX * GrassTileSize),
					Y: float32(tileY * GrassTileSize),
					W: float32(GrassTileSize),
					H: float32(GrassTileSize),
				}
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

			// Render the tile with appropriate source rectangle
			success := sdl.RenderTexture(renderer, texture, srcRect, dstRect)
			if !success {
				return fmt.Errorf("failed to render tile at (%d, %d): %s", x, y, sdl.GetError())
			}
		}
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
}

func (gm *GameMap) GetWidth() int {
	return gm.width
}

func (gm *GameMap) GetHeight() int {
	return gm.height
}
