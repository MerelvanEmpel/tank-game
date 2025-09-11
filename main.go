package main

import (
	"math/rand"
	"runtime"
	"tank-game/ai"
	"tank-game/lib/common"
	"tank-game/lib/game"
	"time"
)

func main() {
	runtime.LockOSThread()

	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	main := game.NewMain()

	// Initialize AI-controlled tanks with random positions
	allAIs := ai.GetAllAIs()
	colors := []common.Color{
		common.NewColor(1, 0, 0, 1), // Red
		common.NewColor(0, 1, 0, 1), // Green
		common.NewColor(0, 0, 1, 1), // Blue
		common.NewColor(1, 1, 0, 1), // Yellow
		common.NewColor(1, 0, 1, 1), // Magenta
		common.NewColor(0, 1, 1, 1), // Cyan

		common.NewColor(0.5, 0, 1, 1), // Purple
		common.NewColor(1, 0.5, 0, 1), // Orange
		common.NewColor(0.5, 1, 0, 1), // Lime Green
		common.NewColor(0, 0.5, 1, 1), // Sky Blue
		common.NewColor(1, 0, 0.5, 1), // Rose
		common.NewColor(0, 1, 0.5, 1), // Teal

		common.NewColor(0.8, 0.8, 0.8, 1), // Light Gray
		common.NewColor(0.4, 0.2, 0, 1),   // Brown
		common.NewColor(0.7, 0.4, 0.2, 1), // Peach
		common.NewColor(0.2, 0.8, 0.6, 1), // Seafoam Green
		common.NewColor(0.6, 0.2, 0.8, 1), // Lavender
	}

	// Arena bounds (from game constants)
	arenaWidth := 1024.0
	arenaHeight := 512.0
	tankRadius := 25.0 // Keep tanks away from edges

	i := 0
	for name, constructor := range allAIs {
		if i >= len(colors) {
			break
		}

		// Generate random valid position (not on water)
		var randomPos common.Vector2
		maxAttempts := 100
		validPositionFound := false

		for attempt := 0; attempt < maxAttempts; attempt++ {
			randomX := tankRadius + rand.Float64()*(arenaWidth-2*tankRadius)
			randomY := tankRadius + rand.Float64()*(arenaHeight-2*tankRadius)
			testPos := common.Vector2{X: randomX, Y: randomY}

			if main.GameState.IsValidPosition(testPos, tankRadius) {
				randomPos = testPos
				validPositionFound = true
				break
			}
		}

		if !validPositionFound {
			// Fallback: try systematic grid search for a valid position
			gridSize := 50.0
			found := false

			for gridY := tankRadius + gridSize; gridY < arenaHeight-tankRadius && !found; gridY += gridSize {
				for gridX := tankRadius + gridSize; gridX < arenaWidth-tankRadius && !found; gridX += gridSize {
					testPos := common.Vector2{X: gridX, Y: gridY}
					if main.GameState.IsValidPosition(testPos, tankRadius) {
						randomPos = testPos
						found = true
					}
				}
			}

			// If still no valid position found, use a default safe position
			// This should rarely happen unless the map is very crowded
			if !found {
				randomPos = common.Vector2{X: 100 + float64(i*50), Y: 100}
			}
		}

		tank := game.NewTank(randomPos, colors[i])
		main.GameState.AddTank(tank)

		aiInstance := constructor()
		err := main.GameState.AddAI(aiInstance, tank)
		if err != nil {
			panic(err)
		}

		// Use AI name for debugging
		_ = name
		i++
	}

	err := main.Run()
	if err != nil {
		panic(err)
	}
}
