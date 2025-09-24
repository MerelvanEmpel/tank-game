package ai

import (
	"math"
	"tank-game/lib/common"
	"tank-game/lib/game"
)

const (
	SeekingForOpponents = iota
	SeekingForCorner
)

// MerelAI demonstrates a basic AI implementation
type MerelAI struct {
	state     int
	targetPos common.Vector2
}

func NewMerelAI() *MerelAI {
	return &MerelAI{
		state: SeekingForOpponents,
	}
}

func (ai *MerelAI) Initialize(_ game.AIState) {
	// Initialization logic here
}

func (ai *MerelAI) Update(state game.AIState, commands *game.Commands) {
	// if there are more than one opponent, move away.
	if len(state.VisibleTanks) > 1 {
		// Run away!
		nearestEnemy, enemyFound := ai.findNearestEnemy(state)
		if enemyFound {
			angleDiff := ai.angleDiff(ai.targetPos.RandianTo(nearestEnemy.Position), state.MyTank.Rotation)
			if angleDiff < 0.05 {
				commands.TurnRight = true
			} else if angleDiff > -0.05 {
				commands.TurnLeft = true
			}

			if angleDiff < math.Pi*0.2 {
				commands.MoveBackward = true
			}
			if math.Abs(angleDiff) > math.Pi*0.8 {
				commands.MoveForward = true
			}
		}
	}

	// Find nearest enemy tank
	nearestEnemy, enemyFound := ai.findNearestEnemy(state)
	if !enemyFound {
		return
	}

	// Turn towards enemy
	angleDiff := common.WrapToPi(state.MyTank.Position.RandianTo(nearestEnemy.Position) - state.MyTank.Rotation)

	// Turn towards target
	if angleDiff > 0.07 {
		commands.TurnRight = true
	} else if angleDiff < -0.07 {
		commands.TurnLeft = true
	}

	// Fire if roughly aimed at enemy (tank rotation is now barrel direction)
	if math.Abs(angleDiff) < 0.7 {
		commands.Fire = true
	}
}

func (ai *MerelAI) findNearestEnemy(state game.AIState) (game.AIOtherTankState, bool) {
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

func (a *MerelAI) angleDiff(x, y float64) float64 {
	return common.WrapToPi(x - y)
}
