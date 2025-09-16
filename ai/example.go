package ai

import (
	"math"
	"tank-game/lib/game"
)

// ExampleAI demonstrates a basic AI implementation
type ExampleAI struct {
	name string
}

func NewExampleAI() *ExampleAI {
	return &ExampleAI{
		name: "Example AI",
	}
}

func (ai *ExampleAI) GetName() string {
	return ai.name
}

func (ai *ExampleAI) Initialize(tank *game.Tank, gameState *game.GameState) error {
	// Initialization logic here
	return nil
}

func (ai *ExampleAI) Update(tank *game.Tank, gameState *game.GameState, commands *game.Commands) error {
	// Simple AI logic: move forward and turn randomly

	// Always move forward
	commands.MoveForward = true

	// Find nearest enemy tank
	nearestEnemy := ai.findNearestEnemy(tank, gameState)
	if nearestEnemy != nil {
		// Turn towards enemy
		nearestEnemyPos := nearestEnemy.GetPosition()
		tankPos := tank.GetPosition()
		angle := math.Atan2(nearestEnemyPos.Y-tankPos.Y, nearestEnemyPos.X-tankPos.X)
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

		// Fire if roughly aimed at enemy (tank rotation is now barrel direction)
		aimError := angle - tank.Rotation

		// Normalize aim error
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

func (ai *ExampleAI) findNearestEnemy(myTank *game.Tank, gameState *game.GameState) *game.Tank {
	var nearest *game.Tank
	minDistance := math.MaxFloat64

	for _, tank := range gameState.Tanks {
		if tank == myTank || !tank.IsAlive {
			continue
		}

		tankPos := tank.GetPosition()
		myTankPos := myTank.GetPosition()
		dx := tankPos.X - myTankPos.X
		dy := tankPos.Y - myTankPos.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance < minDistance {
			minDistance = distance
			nearest = tank
		}
	}

	return nearest
}
