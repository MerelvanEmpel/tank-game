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

	// Initialize the GameMap in GameState before spawning tanks
	// This ensures water detection works during spawning
	// Use the same GameMap instance that's already in Main
	main.GameState.SetGameMap(main.GameMap)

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
	tankRadius := 15.0 // Half of tank size (30x30) - must match collision detection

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

			// If still no valid position found, use guaranteed safe positions
			// This should rarely happen unless the map is very crowded
			if !found {
				// Try a series of known safe positions that are definitely on land
				safePositions := []common.Vector2{
					{X: 100, Y: 100}, // Top-left area
					{X: 600, Y: 100}, // Top-right area
					{X: 100, Y: 400}, // Bottom-left area
					{X: 600, Y: 400}, // Bottom-right area
					{X: 800, Y: 250}, // Right-center area
					{X: 50, Y: 250},  // Left-center area
					{X: 900, Y: 100}, // Far top-right
					{X: 900, Y: 400}, // Far bottom-right
				}

				// Try each safe position until we find one that works
				for _, safePos := range safePositions {
					if main.GameState.IsValidPosition(safePos, tankRadius) {
						randomPos = safePos
						found = true
						break
					}
				}

				// If even safe positions fail, use a position offset by tank index
				// This spreads tanks out and reduces collision chance
				if !found {
					randomPos = common.Vector2{X: 100 + float64(i*60), Y: 100}
					// Final validation - if this is still invalid, force it to be valid
					if !main.GameState.IsValidPosition(randomPos, tankRadius) {
						// Move to a definitely safe area (far from water)
						randomPos = common.Vector2{X: 800 + float64(i*30), Y: 100}
					}
				}
			}
		}

		tank := game.NewTank(randomPos, colors[i])
		main.GameState.AddTank(tank)

		aiInstance := constructor()
		err := main.GameState.AddAI(aiInstance, tank, name)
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
