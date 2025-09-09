package ai

import (
	"math"
	"tank-game/lib/game"
)

// ExampleAI2 demonstrates a basic AI implementation
type ExampleAI2 struct {
	name string
}

func NewExampleAI2() *ExampleAI2 {
	return &ExampleAI2{
		name: "Example AI 2",
	}
}

func (ai *ExampleAI2) GetName() string {
	return ai.name
}

func (ai *ExampleAI2) Initialize(tank *game.Tank, gameState *game.GameState) error {
	// Initialization logic here
	return nil
}

func (ai *ExampleAI2) Update(tank *game.Tank, gameState *game.GameState, commands *game.Commands) error {
	// Simple AI logic: move forward and turn randomly

	// Always move forward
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

		// Aim barrel at enemy
		// Calculate desired barrel angle (relative to tank body)
		desiredBarrelAngle := angle - tank.Rotation
		
		// Normalize desired barrel angle
		for desiredBarrelAngle > math.Pi {
			desiredBarrelAngle -= 2 * math.Pi
		}
		for desiredBarrelAngle < -math.Pi {
			desiredBarrelAngle += 2 * math.Pi
		}
		
		// Calculate difference between current and desired barrel angle
		barrelAngleDiff := desiredBarrelAngle - tank.BarrelRotation
		
		// Normalize barrel angle difference
		for barrelAngleDiff > math.Pi {
			barrelAngleDiff -= 2 * math.Pi
		}
		for barrelAngleDiff < -math.Pi {
			barrelAngleDiff += 2 * math.Pi
		}

		if barrelAngleDiff > 0.05 {
			commands.TurnBarrelRight = true
		} else if barrelAngleDiff < -0.05 {
			commands.TurnBarrelLeft = true
		}

		// Fire if roughly aimed at enemy (check total barrel direction)
		currentBarrelWorldAngle := tank.Rotation + tank.BarrelRotation
		aimError := angle - currentBarrelWorldAngle
		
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

func (ai *ExampleAI2) findNearestEnemy(myTank *game.Tank, gameState *game.GameState) *game.Tank {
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
