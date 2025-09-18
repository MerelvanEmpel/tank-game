package game

import (
	"fmt"
	"github.com/jupiterrider/purego-sdl3/img"
	"github.com/jupiterrider/purego-sdl3/sdl"
	"tank-game/lib/common"
)

const (
	ObjectSize            = 32  // Each object is 32x32 pixels
	ObjectCollisionWidth  = 16  // Collision box width is 16 pixels (centered in 32x32)
	ObjectCollisionHeight = 32  // Collision box height is 32 pixels (centered in 32x32)
	SpriteSheetSize       = 128 // Sprite sheet is 128x128 pixels
	ObjectsPerRow         = 4   // 4 objects per row in the sprite sheet
	ObjectsPerCol         = 4   // 4 objects per column in the sprite sheet
	TotalObjects          = 16  // Total number of objects (4x4 = 16)
)

// Object represents a single object that can be placed on the map
type Object struct {
	ID       int            // Object identifier (1-16)
	Position common.Vector2 // Position on the map
	SrcRect  *sdl.FRect     // Source rectangle in the sprite sheet
}

// PlacedObject represents an object that has been placed on the map
type PlacedObject struct {
	ObjectID int            // Which object type (1-16)
	Position common.Vector2 // Where it's placed on the map
}

// ObjectManager handles loading and managing map objects
type ObjectManager struct {
	spriteSheet   *sdl.Texture    // The loaded sprite sheet texture
	objects       []*Object       // Array of available objects (object_1 to object_16)
	placedObjects []*PlacedObject // Objects placed on the map
}

// NewObjectManager creates a new object manager
func NewObjectManager() *ObjectManager {
	return &ObjectManager{
		objects:       make([]*Object, TotalObjects),
		placedObjects: make([]*PlacedObject, 0),
	}
}

// Load loads the sprite sheet and initializes all objects
func (om *ObjectManager) Load(renderer *sdl.Renderer, spriteSheetPath string) error {
	// Load the sprite sheet texture
	om.spriteSheet = img.LoadTexture(renderer, spriteSheetPath)
	if om.spriteSheet == nil {
		return fmt.Errorf("failed to load sprite sheet from '%s': %s", spriteSheetPath, sdl.GetError())
	}

	// Set neutral color modulation
	success := sdl.SetTextureColorMod(om.spriteSheet, 255, 255, 255)
	if !success {
		return fmt.Errorf("failed to set texture color modulation: %s", sdl.GetError())
	}

	// Initialize all objects with their source rectangles
	for i := 0; i < TotalObjects; i++ {
		// Calculate row and column in the sprite sheet
		row := i / ObjectsPerRow
		col := i % ObjectsPerRow

		// Calculate source rectangle for this object
		srcRect := &sdl.FRect{
			X: float32(col * ObjectSize),
			Y: float32(row * ObjectSize),
			W: ObjectSize,
			H: ObjectSize,
		}

		// Create object with ID starting from 1 (object_1, object_2, etc.)
		om.objects[i] = &Object{
			ID:      i + 1,
			SrcRect: srcRect,
		}
	}

	return nil
}

// GetObject returns an object by its ID (1-16)
func (om *ObjectManager) GetObject(objectID int) (*Object, error) {
	if objectID < 1 || objectID > TotalObjects {
		return nil, fmt.Errorf("invalid object ID: %d (must be between 1 and %d)", objectID, TotalObjects)
	}

	return om.objects[objectID-1], nil
}

// PlaceObject places an object at the specified position on the map
func (om *ObjectManager) PlaceObject(objectID int, position common.Vector2) error {
	// Validate object ID
	if objectID < 1 || objectID > TotalObjects {
		return fmt.Errorf("invalid object ID: %d (must be between 1 and %d)", objectID, TotalObjects)
	}

	// Create placed object
	placedObject := &PlacedObject{
		ObjectID: objectID,
		Position: position,
	}

	// Add to placed objects list
	om.placedObjects = append(om.placedObjects, placedObject)

	return nil
}

// RemoveObject removes an object at the specified position (if any)
func (om *ObjectManager) RemoveObject(position common.Vector2) bool {
	for i, placedObj := range om.placedObjects {
		// Check if there's an object at this position (with some tolerance)
		if placedObj.Position.X == position.X && placedObj.Position.Y == position.Y {
			// Remove object from slice
			om.placedObjects = append(om.placedObjects[:i], om.placedObjects[i+1:]...)
			return true
		}
	}
	return false
}

// GetPlacedObjects returns all objects placed on the map
func (om *ObjectManager) GetPlacedObjects() []*PlacedObject {
	return om.placedObjects
}

// CheckCollision checks if a position with given radius collides with any placed objects
func (om *ObjectManager) CheckCollision(position common.Vector2, radius float64) bool {
	for _, placedObj := range om.placedObjects {
		// Calculate object center (since position is top-left corner of the 32x32 object)
		objCenterX := placedObj.Position.X + ObjectSize/2
		objCenterY := placedObj.Position.Y + ObjectSize/2

		// Calculate object collision box bounds (centered in the 32x32 object)
		objLeft := objCenterX - ObjectCollisionWidth/2
		objRight := objCenterX + ObjectCollisionWidth/2
		objTop := objCenterY - ObjectCollisionHeight/2
		objBottom := objCenterY + ObjectCollisionHeight/2

		// Calculate tank collision box bounds (circular tank treated as square for simplicity)
		tankLeft := position.X - radius
		tankRight := position.X + radius
		tankTop := position.Y - radius
		tankBottom := position.Y + radius

		// Check for AABB collision
		if tankRight > objLeft && tankLeft < objRight &&
			tankBottom > objTop && tankTop < objBottom {
			return true // Collision detected
		}
	}
	return false // No collision
}

// ClearAllObjects removes all placed objects from the map
func (om *ObjectManager) ClearAllObjects() {
	om.placedObjects = make([]*PlacedObject, 0)
}

// Render renders all placed objects on the map
func (om *ObjectManager) Render(renderer *sdl.Renderer, scaleX, scaleY float64) error {
	if om.spriteSheet == nil {
		return nil // No sprite sheet loaded
	}

	// Calculate scaled object size
	scaledObjectSize := float32(ObjectSize) * float32(scaleX)

	// Render each placed object
	for _, placedObj := range om.placedObjects {
		// Get the object definition
		obj, err := om.GetObject(placedObj.ObjectID)
		if err != nil {
			continue // Skip invalid objects
		}

		// Calculate screen position
		screenX := float32(placedObj.Position.X) * float32(scaleX)
		screenY := float32(placedObj.Position.Y) * float32(scaleY)

		// Create destination rectangle
		dstRect := &sdl.FRect{
			X: screenX,
			Y: screenY,
			W: scaledObjectSize,
			H: scaledObjectSize,
		}

		// Render the object using its source rectangle from the sprite sheet
		success := sdl.RenderTexture(renderer, om.spriteSheet, obj.SrcRect, dstRect)
		if !success {
			return fmt.Errorf("failed to render object %d at (%.2f, %.2f): %s",
				placedObj.ObjectID, placedObj.Position.X, placedObj.Position.Y, sdl.GetError())
		}
	}

	return nil
}

// Cleanup cleans up resources
func (om *ObjectManager) Cleanup() {
	if om.spriteSheet != nil {
		sdl.DestroyTexture(om.spriteSheet)
		om.spriteSheet = nil
	}
}
