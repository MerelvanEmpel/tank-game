package ai

import (
	"math"
	"tank-game/lib/game"
)

// TestAI3 demonstrates a basic AI implementation
type TestAI3 struct {
	name string
}

func NewTestAI3() *TestAI3 {
	return &TestAI3{
		name: "Test AI 3",
	}
}

func (ai *TestAI3) GetName() string {
	return ai.name
}

func (ai *TestAI3) Initialize(tank *game.Tank, gameState *game.GameState) error {
	return nil
}

func (ai *TestAI3) Update(tank *game.Tank, gameState *game.GameState, commands *game.Commands) error {
	// Simple AI logic: move forward and turn randomly
	commands.MoveForward = true

	// Find nearest enemy tank
	nearestEnemy := ai.findNearestEnemy(tank, gameState)
	if nearestEnemy != nil {
		// Turn towards enemy
		angle := math.Atan2(nearestEnemy.Position.Y-tank.Position.Y, nearestEnemy.Position.X-tank.Position.X)
		angleDiff := angle - tank.Rotation

		// Normalize angle difference
		for angleDiff > math.Pi {
			angleDiff -= 2 * math.Pi
		}
		for angleDiff < -math.Pi {
			angleDiff += 2 * math.Pi
		}

		// Turn towards target
		if angleDiff > 0.1 {
			commands.TurnRight = true
		} else if angleDiff < -0.1 {
			commands.TurnLeft = true
		}

		// Fire if roughly aimed at enemy
		aimError := angle - tank.Rotation
		for aimError > math.Pi {
			aimError -= 2 * math.Pi
		}
		for aimError < -math.Pi {
			aimError += 2 * math.Pi
		}

		if math.Abs(aimError) < 0.1 {
			commands.Fire = true
		}
	}

	return nil
}

func (ai *TestAI3) findNearestEnemy(myTank *game.Tank, gameState *game.GameState) *game.Tank {
	var nearest *game.Tank
	minDistance := math.MaxFloat64

	for _, tank := range gameState.Tanks {
		if tank == myTank || !tank.IsAlive {
			continue
		}

		dx := tank.Position.X - myTank.Position.X
		dy := tank.Position.Y - myTank.Position.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance < minDistance {
			minDistance = distance
			nearest = tank
		}
	}

	return nearest
}
