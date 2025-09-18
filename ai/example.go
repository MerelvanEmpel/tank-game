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

func (ai *ExampleAI) Initialize(_ game.AIState) {
	// Initialization logic here
}

func (ai *ExampleAI) Update(state game.AIState, commands *game.Commands) {
	// Simple AI logic: move forward and turn randomly

	// Always move forward
	commands.MoveForward = true

	// Find nearest enemy tank
	nearestEnemy, enemyFound := ai.findNearestEnemy(state)
	if !enemyFound {
		return
	}

	// Turn towards enemy
	nearestEnemyPos := nearestEnemy.Position
	tankPos := state.MyTank.Position
	angle := math.Atan2(nearestEnemyPos.Y-tankPos.Y, nearestEnemyPos.X-tankPos.X)
	angleDiff := angle - state.MyTank.Rotation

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
	aimError := angle - state.MyTank.Rotation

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

func (ai *ExampleAI) findNearestEnemy(state game.AIState) (game.AIOtherTankState, bool) {
	if len(state.VisibleTanks) == 0 {
		return game.AIOtherTankState{}, false
	}

	var nearest game.AIOtherTankState
	minDistance := math.MaxFloat64

	for _, tank := range state.VisibleTanks {
		tankPos := tank.Position
		myTankPos := state.MyTank.Position
		dx := tankPos.X - myTankPos.X
		dy := tankPos.Y - myTankPos.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance < minDistance {
			minDistance = distance
			nearest = tank
		}
	}

	return nearest, true
}
