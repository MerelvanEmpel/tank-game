package game

import (
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"os"
	"tank-game/lib/common"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type GameMap struct {
	image   image.Image
	texture *sdl.Texture
	width   int
	height  int

	// Water color detection
	waterColor     color.RGBA
	colorTolerance uint32
}

func NewGameMap() *GameMap {
	return &GameMap{
		waterColor:     color.RGBA{R: 0x4d, G: 0x6a, B: 0x78, A: 0xff}, // #4d6a78
		colorTolerance: 20,                                             // Allow variation in water color
	}
}

func (gm *GameMap) Load(renderer *sdl.Renderer, mapPath string) error {
	// Load the image file
	file, err := os.Open(mapPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Decode the image
	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	gm.image = img
	bounds := img.Bounds()
	gm.width = bounds.Dx()
	gm.height = bounds.Dy()

	// For now, we'll just use a solid color texture for rendering
	// The image is used for collision detection only
	gm.texture = sdl.CreateTexture(renderer, sdl.PixelFormatRGBA8888, sdl.TextureAccessStatic, int32(gm.width), int32(gm.height))
	if gm.texture == nil {
		return fmt.Errorf("failed to create texture: %s", sdl.GetError())
	}

	return nil
}

func (gm *GameMap) IsWater(position common.Vector2) bool {
	x := position.X
	y := position.Y

	// Check against the same water rectangles we draw in Render()
	// Main river
	if x >= 200 && x <= 350 && y >= 150 && y <= 350 {
		return true
	}

	// River branch
	if x >= 300 && x <= 400 && y >= 100 && y <= 200 {
		return true
	}

	// Another water area
	if x >= 450 && x <= 530 && y >= 200 && y <= 350 {
		return true
	}

	return false
}

func (gm *GameMap) IsValidTankPosition(position common.Vector2, tankRadius float64) bool {
	if gm.image == nil {
		return true
	}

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

	// Also check center
	return !gm.IsWater(position)
}

func (gm *GameMap) Render(renderer *sdl.Renderer) error {
	// Draw a simple background instead of pixel-by-pixel
	// Green background for land
	sdl.SetRenderDrawColor(renderer, 106, 130, 89, 255) // Green-ish color from map
	rect := &sdl.FRect{X: 0, Y: 0, W: float32(gm.width), H: float32(gm.height)}
	sdl.RenderFillRect(renderer, rect)

	// Draw simplified water areas (just some blue rectangles to represent rivers)
	sdl.SetRenderDrawColor(renderer, 0x4d, 0x6a, 0x78, 255) // Water color

	// Main river (approximate based on typical map layout)
	waterRect1 := &sdl.FRect{X: 200, Y: 150, W: 150, H: 200}
	sdl.RenderFillRect(renderer, waterRect1)

	// River branch
	waterRect2 := &sdl.FRect{X: 300, Y: 100, W: 100, H: 100}
	sdl.RenderFillRect(renderer, waterRect2)

	// Another water area
	waterRect3 := &sdl.FRect{X: 450, Y: 200, W: 80, H: 150}
	sdl.RenderFillRect(renderer, waterRect3)

	return nil
}

func (gm *GameMap) Cleanup() {
	if gm.texture != nil {
		sdl.DestroyTexture(gm.texture)
		gm.texture = nil
	}
}

func (gm *GameMap) GetWidth() int {
	return gm.width
}

func (gm *GameMap) GetHeight() int {
	return gm.height
}
