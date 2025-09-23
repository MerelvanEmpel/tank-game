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
		distanceToTarget := math.Abs(state.MyTank.Position.X - a.targetPos.X + state.MyTank.Position.Y - a.targetPos.Y)
		if distanceToTarget < 1 {
			a.state = BertAIStateDefendCorner
			a.targetRotation = a.findTargetRotation(state.MyTank)
		} else {
			//angleDiff := a.angleDiff(a.calculateAngle(a.targetPos, state.MyTank.Position), state.MyTank.Rotation)
			angleDiff := a.angleDiff(a.calculateAngle(state.MyTank.Position, a.targetPos), state.MyTank.Rotation)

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
		commands.Fire = true

		angleDiff := a.angleDiff(a.targetRotation, state.MyTank.Rotation)
		//angleDiff := a.angleDiff(a.calculateAngle(common.Vector2{X: game.ArenaW / 2, Y: game.ArenaH / 2}, state.MyTank.Position), state.MyTank.Rotation)
		if angleDiff > 0.05 {
			commands.TurnRight = true
		} else if angleDiff < -0.05 {
			commands.TurnLeft = true
		} else {
			a.targetRotation = a.findTargetRotation(state.MyTank)
		}
	}

	//fmt.Printf("====================================\n")
	//fmt.Printf("BertAI state:    %+v\n", a.state)
	//fmt.Printf("BertAI targetRot:%+v\n", a.targetRotation)
	//fmt.Printf("BertAI mytank:   %+v\n", state.MyTank)
	//fmt.Printf("BertAI commands: %+v\n", commands)
}

func (a *BertAI) calculateAngle(pos1, pos2 common.Vector2) float64 {
	return math.Atan2(pos1.Y-pos2.Y, pos1.X-pos2.X)
}

func (a *BertAI) angleDiff(x, y float64) float64 {
	d := x - y
	if d > math.Pi {
		d -= 2 * math.Pi
	}
	if d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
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

func (a *BertAI) findTargetRotation(myTank game.AIMyTankState) float64 {
	//angleDiff := a.angleDiff(a.calculateAngle(common.Vector2{X: game.ArenaW / 2, Y: game.ArenaH / 2}, myTank.Position), myTank.Rotation)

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
