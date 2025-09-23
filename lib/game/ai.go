package game

import (
	"math"
	"tank-game/lib/common"
)

// Commands represents the actions an AI can take each frame
type Commands struct {
	MoveForward  bool
	MoveBackward bool
	TurnLeft     bool
	TurnRight    bool
	Fire         bool
}

func (c *Commands) Reset() {
	c.MoveForward = false
	c.MoveBackward = false
	c.TurnLeft = false
	c.TurnRight = false
	c.Fire = false
}

type AIState struct {
	MyTank       AIMyTankState
	VisibleTanks []AIOtherTankState
}

type AIMyTankState struct {
	Position common.Vector2
	Rotation float64

	Health int

	Velocity common.Vector2
}

type AIOtherTankState struct {
	Position common.Vector2
	Rotation float64

	Health int
}

// AI interface that all tank AI implementations must satisfy
type AI interface {
	Initialize(state AIState)
	Update(state AIState, commands *Commands)
}

// AIController manages an AI instance and its associated tank
type AIController struct {
	AI           AI
	Tank         *Tank
	RegistryName string // Store the registry name for display purposes
	Placement    int    // Final placement when tank dies (0 = still alive, 1 = 1st place, etc.)
}

func NewAIController(ai AI, tank *Tank, registryName string) *AIController {
	return &AIController{
		AI:           ai,
		Tank:         tank,
		RegistryName: registryName,
		Placement:    0, // 0 means still alive/no placement assigned yet
	}
}

func (aic *AIController) Initialize() {
	state := AIState{
		MyTank: AIMyTankState{
			Position: aic.Tank.Position,
			Rotation: aic.Tank.Rotation,
			Health:   aic.Tank.Health,
			Velocity: aic.Tank.Velocity,
		},
	}

	aic.AI.Initialize(state)
}

func (aic *AIController) Update(gameState *GameState, deltaTime float64) {
	if !aic.Tank.IsAlive {
		return
	}

	commands := Commands{}

	aiState := AIState{
		MyTank: AIMyTankState{
			Position: aic.Tank.Position,
			Rotation: aic.Tank.Rotation,
			Health:   aic.Tank.Health,
			Velocity: aic.Tank.Velocity,
		},
	}

	for _, tank := range gameState.GetVisibleTanks(aic.Tank) {
		// Adjust target position to compensate for barrel offset
		// Since AI aims from center but fires from barrel end, we need to adjust the target
		targetCenter := tank.Position
		shooterCenter := aic.Tank.Position

		// Calculate direction from shooter to target
		dx := targetCenter.X - shooterCenter.X
		dy := targetCenter.Y - shooterCenter.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance > 0 {
			// Normalize direction vector
			dirX := dx / distance
			dirY := dy / distance

			// Move target forward by barrel length to compensate for barrel offset
			barrelLength := 25.0
			adjustedTargetX := targetCenter.X + dirX*barrelLength
			adjustedTargetY := targetCenter.Y + dirY*barrelLength

			aiState.VisibleTanks = append(aiState.VisibleTanks, AIOtherTankState{
				Position: common.Vector2{X: adjustedTargetX, Y: adjustedTargetY},
				Rotation: tank.Rotation,
			})
		} else {
			// If tanks are at same position, use original position
			aiState.VisibleTanks = append(aiState.VisibleTanks, AIOtherTankState{
				Position: tank.Position,
				Rotation: tank.Rotation,
			})
		}
	}

	// Let AI decide what to do with the filtered tank list
	aic.AI.Update(aiState, &commands)

	// Execute commands
	if commands.MoveForward {
		aic.Tank.MoveForward(deltaTime)
	}
	if commands.MoveBackward {
		aic.Tank.MoveBackward(deltaTime)
	}
	if commands.TurnLeft {
		aic.Tank.TurnLeft(deltaTime)
	}
	if commands.TurnRight {
		aic.Tank.TurnRight(deltaTime)
	}
	if commands.Fire {
		gameState.FireProjectile(aic.Tank)
	}
}
