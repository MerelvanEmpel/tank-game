package game

import (
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"tank-game/lib/common"
	"unsafe"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type TankTextures struct {
	bottomTexture *sdl.Texture
	topTexture    *sdl.Texture
	bottomImage   image.Image
	topImage      image.Image
	renderer      *sdl.Renderer
}

func NewTankTextures(renderer *sdl.Renderer) *TankTextures {
	return &TankTextures{
		renderer: renderer,
	}
}

func (tt *TankTextures) Load() error {
	// Load tank bottom image
	err := tt.loadImage("assets/image/tank_bottom.png", &tt.bottomImage, &tt.bottomTexture)
	if err != nil {
		return fmt.Errorf("failed to load tank_bottom.png: %w", err)
	}

	// Load tank top image
	err = tt.loadImage("assets/image/tank_top.png", &tt.topImage, &tt.topTexture)
	if err != nil {
		return fmt.Errorf("failed to load tank_top.png: %w", err)
	}

	return nil
}

func (tt *TankTextures) loadImage(path string, img *image.Image, texture **sdl.Texture) error {
	// Load the image file
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Decode the image
	decodedImg, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	*img = decodedImg
	bounds := decodedImg.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create SDL texture
	*texture = sdl.CreateTexture(tt.renderer, sdl.PixelFormatRGBA8888, sdl.TextureAccessStatic, int32(width), int32(height))
	if *texture == nil {
		return fmt.Errorf("failed to create texture: %s", sdl.GetError())
	}

	// Convert image to RGBA format and upload to texture
	err = tt.uploadImageToTexture(decodedImg, *texture)
	if err != nil {
		return err
	}

	// Set neutral color modulation to ensure correct color display
	sdl.SetTextureColorMod(*texture, 255, 255, 255)

	return nil
}

func (tt *TankTextures) uploadImageToTexture(img image.Image, texture *sdl.Texture) error {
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

func (tt *TankTextures) CreateColoredTexture(img image.Image, tankColor common.Color) (*sdl.Texture, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Create a new texture for the colored version
	coloredTexture := sdl.CreateTexture(tt.renderer, sdl.PixelFormatRGBA8888, sdl.TextureAccessStatic, int32(width), int32(height))
	if coloredTexture == nil {
		return nil, fmt.Errorf("failed to create colored texture: %s", sdl.GetError())
	}

	// Create RGBA pixel data with color overlay
	pixels := make([]uint8, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			originalColor := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			idx := (y*width + x) * 4

			// If pixel is transparent, keep it transparent
			if originalColor.A == 0 {
				pixels[idx] = 0
				pixels[idx+1] = 0
				pixels[idx+2] = 0
				pixels[idx+3] = 0
			} else {
				// Apply color overlay to non-transparent pixels
				// The original images are white with black borders, so we can multiply by the tank color
				// For white pixels (255,255,255), multiply by tank color
				// For black pixels (0,0,0), keep them black for borders

				// Normalize original color to 0-1 range
				origR := float64(originalColor.R) / 255.0
				origG := float64(originalColor.G) / 255.0
				origB := float64(originalColor.B) / 255.0

				// Apply color overlay - multiply white areas by tank color, keep black areas black
				newR := origR * tankColor.R
				newG := origG * tankColor.G
				newB := origB * tankColor.B

				// Convert back to 0-255 range (RGBA order for SDL3)
				pixels[idx] = uint8(newR * 255.0)          // Red
				pixels[idx+1] = uint8(newG * 255.0)        // Green
				pixels[idx+2] = uint8(newB * 255.0)        // Blue
				pixels[idx+3] = uint8(tankColor.A * 255.0) // Alpha
			}
		}
	}

	// Upload pixels to texture
	success := sdl.UpdateTexture(coloredTexture, nil, unsafe.Pointer(&pixels[0]), int32(width*4))
	if !success {
		sdl.DestroyTexture(coloredTexture)
		return nil, fmt.Errorf("failed to update colored texture: %s", sdl.GetError())
	}

	// Set neutral color modulation to ensure correct color display
	sdl.SetTextureColorMod(coloredTexture, 255, 255, 255)

	return coloredTexture, nil
}

func (tt *TankTextures) GetBottomTexture() *sdl.Texture {
	return tt.bottomTexture
}

func (tt *TankTextures) GetTopTexture() *sdl.Texture {
	return tt.topTexture
}

func (tt *TankTextures) GetBottomImage() image.Image {
	return tt.bottomImage
}

func (tt *TankTextures) GetTopImage() image.Image {
	return tt.topImage
}

func (tt *TankTextures) Cleanup() {
	if tt.bottomTexture != nil {
		sdl.DestroyTexture(tt.bottomTexture)
		tt.bottomTexture = nil
	}
	if tt.topTexture != nil {
		sdl.DestroyTexture(tt.topTexture)
		tt.topTexture = nil
	}
}
