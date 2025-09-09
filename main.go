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
	}
	
	// Arena bounds (from game constants)
	arenaWidth := 1600.0
	arenaHeight := 900.0
	tankRadius := 25.0 // Keep tanks away from edges
	
	i := 0
	for name, constructor := range allAIs {
		if i >= len(colors) {
			break
		}
		
		// Generate random position within arena bounds
		randomX := tankRadius + rand.Float64()*(arenaWidth-2*tankRadius)
		randomY := tankRadius + rand.Float64()*(arenaHeight-2*tankRadius)
		randomPos := common.Vector2{X: randomX, Y: randomY}
		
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
