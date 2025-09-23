package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"tank-game/ai"
	"tank-game/lib/common"
	"tank-game/lib/game"
)

// spawnTanks creates and spawns all AI-controlled tanks in the game state
func spawnTanks(gameState *game.GameState) error {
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
	// Reduced width to account for leaderboard strip (200 pixels)
	arenaWidth := float64(game.ArenaW)
	arenaHeight := float64(game.ArenaH)
	tankRadius := game.TankRadius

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

			if gameState.IsValidPosition(testPos, tankRadius) {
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
					if gameState.IsValidPosition(testPos, tankRadius) {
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
					if gameState.IsValidPosition(safePos, tankRadius) {
						randomPos = safePos
						found = true
						break
					}
				}

				// If even safe positions fail, try more systematic fallback positions
				// This spreads tanks out and reduces collision chance
				if !found {
					// Try a wider grid of fallback positions, all properly validated
					fallbackPositions := []common.Vector2{
						{X: 100 + float64(i*60), Y: 100},
						{X: 800 + float64(i*30), Y: 100},
						{X: 100 + float64(i*40), Y: 300},
						{X: 700 + float64(i*25), Y: 300},
						{X: 200 + float64(i*50), Y: 150},
						{X: 600 + float64(i*35), Y: 350},
						{X: 150 + float64(i*45), Y: 250},
						{X: 750 + float64(i*20), Y: 200},
					}

					// Try each fallback position with proper validation
					for _, fallbackPos := range fallbackPositions {
						if gameState.IsValidPosition(fallbackPos, tankRadius) {
							randomPos = fallbackPos
							found = true
							break
						}
					}

					// If still no valid position found, skip this AI (should be extremely rare)
					if !found {
						fmt.Printf("Warning: Could not find valid spawn position for AI %s, skipping\n", name)
						continue
					}
				}
			}
		}

		tank := game.NewTank(randomPos, rand.Float64(), colors[i])
		gameState.AddTank(tank)

		aiInstance := constructor()
		err := gameState.AddAI(aiInstance, tank, name)
		if err != nil {
			return fmt.Errorf("failed to add AI %s: %w", name, err)
		}

		i++
	}

	return nil
}

func main() {
	runtime.LockOSThread()

	// Parse command line flags
	fullscreen := flag.Bool("fullscreen", false, "start the game in fullscreen mode")
	flag.Parse()

	main := game.NewMain(*fullscreen)

	// Initialize the GameMap in GameState before spawning tanks
	// This ensures water detection works during spawning
	// Use the same GameMap instance that's already in Main
	main.GameState.SetGameMap(main.GameMap)

	// Set the spawn tanks callback
	main.SpawnTanksCallback = spawnTanks

	// Spawn initial tanks
	err := spawnTanks(main.GameState)
	if err != nil {
		panic(fmt.Errorf("failed to spawn initial tanks: %w", err))
	}

	err = main.Run()
	if err != nil {
		panic(err)
	}
}
