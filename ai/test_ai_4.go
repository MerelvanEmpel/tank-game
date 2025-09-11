package ai

import (
	"math"
	"tank-game/lib/game"
)

type TestAI4 struct {
	name string
}

func NewTestAI4() *TestAI4 {
	return &TestAI4{
		name: "Test AI 4",
	}
}

func (ai *TestAI4) GetName() string {
	return ai.name
}

func (ai *TestAI4) Initialize(tank *game.Tank, gameState *game.GameState) error {
	return nil
}

func (ai *TestAI4) Update(tank *game.Tank, gameState *game.GameState, commands *game.Commands) error {
	commands.MoveForward = true
	nearestEnemy := ai.findNearestEnemy(tank, gameState)
	if nearestEnemy != nil {
		angle := math.Atan2(nearestEnemy.Position.Y-tank.Position.Y, nearestEnemy.Position.X-tank.Position.X)
		angleDiff := angle - tank.Rotation
		for angleDiff > math.Pi {
			angleDiff -= 2 * math.Pi
		}
		for angleDiff < -math.Pi {
			angleDiff += 2 * math.Pi
		}
		if angleDiff > 0.1 {
			commands.TurnRight = true
		} else if angleDiff < -0.1 {
			commands.TurnLeft = true
		}
		if math.Abs(angleDiff) < 0.1 {
			commands.Fire = true
		}
	}
	return nil
}

func (ai *TestAI4) findNearestEnemy(myTank *game.Tank, gameState *game.GameState) *game.Tank {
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
