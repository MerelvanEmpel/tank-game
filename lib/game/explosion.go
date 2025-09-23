package game

import (
	"tank-game/lib/common"
)

// Explosion represents an explosion animation
type Explosion struct {
	Position     common.Vector2 // Position where the explosion occurs
	CurrentFrame int            // Current animation frame (0-3)
	FrameTime    float64        // Time spent on current frame
	FrameSpeed   float64        // Time per frame in seconds (configurable speed)
	IsActive     bool           // Whether the explosion is still playing
	TotalFrames  int            // Total number of frames (4)
}

// NewExplosion creates a new explosion at the specified position
func NewExplosion(position common.Vector2, frameSpeed float64) *Explosion {
	return &Explosion{
		Position:     position,
		CurrentFrame: 0,
		FrameTime:    0,
		FrameSpeed:   frameSpeed,
		IsActive:     true,
		TotalFrames:  4,
	}
}

// Update advances the explosion animation
func (e *Explosion) Update(deltaTime float64) {
	if !e.IsActive {
		return
	}

	e.FrameTime += deltaTime

	// Check if it's time to advance to the next frame
	if e.FrameTime >= e.FrameSpeed {
		e.FrameTime = 0
		e.CurrentFrame++

		// Check if animation is complete
		if e.CurrentFrame >= e.TotalFrames {
			e.IsActive = false
		}
	}
}

// GetFrameRect returns the source rectangle for the current frame in the sprite sheet
func (e *Explosion) GetFrameRect() (x, y, width, height int32) {
	frameWidth := int32(112) // Each frame is 112x112
	frameHeight := int32(112)

	// Calculate x position based on current frame (frames are arranged horizontally)
	x = int32(e.CurrentFrame) * frameWidth
	y = 0

	return x, y, frameWidth, frameHeight
}
