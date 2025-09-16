package ai

import (
	"log"
	"math"
	"tank-game/lib/common"
	"tank-game/lib/game"
)

type MaxAI struct {
	name          string
	wasInWater    int
	lastHealth    int
	lastPos       common.Vector2
	moveCooldown  int
	evade         int
	evadeTurn     int
	evadeCooldown int
}

func NewMaxAI() *MaxAI {
	return &MaxAI{
		name:         "Test AI 4",
		lastHealth:   100,
		lastPos:      common.NewVector2(-1, -1),
		moveCooldown: 5,
	}
}

func (ai *MaxAI) GetName() string {
	return ai.name
}

func (ai *MaxAI) Initialize(tank *game.Tank, gameState *game.GameState) error {
	return nil
}

func (ai *MaxAI) Update(tank *game.Tank, gameState *game.GameState, commands *game.Commands) error {
	commands.MoveForward = true

	nearestEnemy := ai.findNearestEnemy(tank, gameState)
	if nearestEnemy != nil {
		nearestEnemyPos := nearestEnemy.GetPosition()
		tankPos := tank.GetPosition()
		angle := math.Atan2(nearestEnemyPos.Y-tankPos.Y, nearestEnemyPos.X-tankPos.X)

		angleDiff := angle - tank.Rotation
		for angleDiff > math.Pi {
			angleDiff -= 2 * math.Pi
		}
		for angleDiff < -math.Pi {
			angleDiff += 2 * math.Pi
		}

		if ai.evadeTurn > 0 {
			commands.TurnRight = true
		} else {
			if angleDiff > 0.01 {
				commands.TurnRight = true
			} else if angleDiff < -0.01 {
				commands.TurnLeft = true
			}
		}

		if math.Abs(angleDiff) < 0.1 {
			commands.Fire = true
		}
	}

	notMoved := false
	tankPos := tank.GetPosition()
	if int(ai.lastPos.X*100) == int(tankPos.X*100) && int(ai.lastPos.Y*100) == int(tankPos.Y*100) && ai.moveCooldown > 0 {
		log.Printf("not moved x %v y %v, x %v y %v", tankPos.X, tankPos.Y, ai.lastPos.X, ai.lastPos.Y)
		notMoved = true
	}
	ai.lastPos = tankPos
	if ai.moveCooldown > 0 {
		ai.moveCooldown -= ai.evadeCooldown
	} else {
		ai.moveCooldown = 5
	}

	if notMoved {
		ai.evade += 200
		ai.evadeTurn += 30
		ai.evadeCooldown += 300
	}

	if ai.wasInWater > 0 || ai.evade > 0 || notMoved {
		commands.MoveForward = false
		commands.MoveBackward = true
	}

	if ai.evade > 0 {
		ai.evade -= 1
	}

	if ai.evadeTurn > 0 {
		ai.evadeTurn -= 1
	}

	if ai.evadeCooldown > 0 {
		ai.evadeCooldown -= 1
	}

	return nil
}

func (ai *MaxAI) findNearestEnemy(myTank *game.Tank, gameState *game.GameState) *game.Tank {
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
