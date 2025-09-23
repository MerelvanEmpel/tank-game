package ai

import (
	"math"
	"tank-game/lib/common"
	"tank-game/lib/game"
)

const (
	BertAIIdle = iota
	BertAIStateMoveToCorner
	BertAIStateDefendCorner
)

type BertAI struct {
	state int

	targetPos      common.Vector2
	targetRotation float64

	cornerOffset float64
}

func NewBertAI() *BertAI {
	return &BertAI{
		state: BertAIIdle,

		cornerOffset: 25,
	}
}

func (a *BertAI) Initialize(_ game.AIState) {}

func (a *BertAI) Update(state game.AIState, commands *game.Commands) {
	if a.state == BertAIIdle {
		a.state = BertAIStateMoveToCorner
		a.targetPos = a.findNearestCorner(state.MyTank.Position)
	}

	if a.state == BertAIStateMoveToCorner {
		if math.Abs(state.MyTank.Position.DistanceTo(a.targetPos)) < 1 {
			a.state = BertAIStateDefendCorner
			a.targetRotation = a.findTargetRotation(state.MyTank)
		} else {
			angleDiff := a.angleDiff(a.targetPos.RandianTo(state.MyTank.Position), state.MyTank.Rotation)

			if angleDiff > 0.05 {
				commands.TurnRight = true
			} else if angleDiff < -0.05 {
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

	if a.state == BertAIStateDefendCorner {
		nearestEnemy, ok := a.findNearestEnemy(state)
		if !ok {
			a.state = BertAIStateMoveToCorner
			a.targetPos = a.findNextCorner(state.MyTank.Position)
		} else {
			angleDiff := a.angleDiff(state.MyTank.Position.RandianTo(nearestEnemy.Position), state.MyTank.Rotation)
			if angleDiff > 0.05 {
				commands.TurnRight = true
			} else if angleDiff < -0.05 {
				commands.TurnLeft = true
			} else {
				commands.Fire = true
			}
		}
	}
}

func (a *BertAI) angleDiff(x, y float64) float64 {
	return common.WrapToPi(x - y)
}

func (a *BertAI) findNearestCorner(currentPos common.Vector2) common.Vector2 {
	if currentPos.X < (game.ArenaW / 2) {
		if currentPos.Y < (game.ArenaH / 2) {
			return common.Vector2{X: a.cornerOffset, Y: a.cornerOffset}
		}
		return common.Vector2{X: a.cornerOffset, Y: game.ArenaH - a.cornerOffset}
	}
	if currentPos.Y < (game.ArenaH / 2) {
		return common.Vector2{X: game.ArenaW - a.cornerOffset, Y: a.cornerOffset}
	}
	return common.Vector2{X: game.ArenaW - a.cornerOffset, Y: game.ArenaH - a.cornerOffset}
}

func (a *BertAI) findNextCorner(currentPos common.Vector2) common.Vector2 {
	if currentPos.X < (game.ArenaW / 2) {
		if currentPos.Y < (game.ArenaH / 2) {
			return common.Vector2{X: game.ArenaW - a.cornerOffset, Y: a.cornerOffset}
		}
		return common.Vector2{X: a.cornerOffset, Y: a.cornerOffset}
	}
	if currentPos.Y < (game.ArenaH / 2) {
		return common.Vector2{X: game.ArenaW - a.cornerOffset, Y: game.ArenaH - a.cornerOffset}
	}
	return common.Vector2{X: a.cornerOffset, Y: game.ArenaH - a.cornerOffset}
}

func (a *BertAI) findTargetRotation(myTank game.AIMyTankState) float64 {
	if myTank.Position.X < (game.ArenaH / 2) {
		if myTank.Position.Y < (game.ArenaH / 2) {
			return math.Pi * .25
		}
		return math.Pi * -.25
	}
	if myTank.Position.Y < (game.ArenaH / 2) {
		return math.Pi * .75
	}
	return math.Pi * -.75
}

func (a *BertAI) findNearestEnemy(state game.AIState) (game.AIOtherTankState, bool) {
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
