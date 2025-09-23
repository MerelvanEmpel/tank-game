package ai

import (
	"math"
	"tank-game/lib/common"
	"tank-game/lib/game"
)

// ExampleAI demonstrates a basic AI implementation
type ExampleAI struct{}

func NewExampleAI() *ExampleAI {
	return &ExampleAI{}
}

func (ai *ExampleAI) Initialize(_ game.AIState) {
	// Initialization logic here
}

func (ai *ExampleAI) Update(state game.AIState, commands *game.Commands) {
	// Always move forward
	commands.MoveForward = true

	// Find nearest enemy tank
	nearestEnemy, enemyFound := ai.findNearestEnemy(state)
	if !enemyFound {
		return
	}

	// Turn towards enemy
	angleDiff := common.WrapToPi(state.MyTank.Position.RandianTo(nearestEnemy.Position) - state.MyTank.Rotation)

	// Turn towards target
	if angleDiff > 0.1 {
		commands.TurnRight = true
	} else if angleDiff < -0.1 {
		commands.TurnLeft = true
	}

	// Fire if roughly aimed at enemy (tank rotation is now barrel direction)
	if math.Abs(angleDiff) < 0.1 {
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
		distance := state.MyTank.Position.DistanceTo(tank.Position)
		if distance < minDistance {
			minDistance = distance
			nearest = tank
		}
	}

	return nearest, true
}
