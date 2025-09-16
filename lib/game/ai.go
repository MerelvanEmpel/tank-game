package game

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

// AI interface that all tank AI implementations must satisfy
type AI interface {
	GetName() string
	Initialize(tank *Tank, gameState *GameState) error
	Update(tank *Tank, gameState *GameState, commands *Commands) error
}

// AIController manages an AI instance and its associated tank
type AIController struct {
	AI           AI
	Tank         *Tank
	Commands     *Commands
	RegistryName string // Store the registry name for display purposes
}

func NewAIController(ai AI, tank *Tank, registryName string) *AIController {
	return &AIController{
		AI:           ai,
		Tank:         tank,
		Commands:     &Commands{},
		RegistryName: registryName,
	}
}

func (aic *AIController) Initialize(gameState *GameState) error {
	return aic.AI.Initialize(aic.Tank, gameState)
}

func (aic *AIController) Update(gameState *GameState, deltaTime float64) error {
	if !aic.Tank.IsAlive {
		return nil
	}

	// Reset commands from previous frame
	aic.Commands.Reset()

	// Temporarily replace the Tanks slice with a filtered version to enforce view range
	originalTanks := gameState.Tanks
	gameState.Tanks = gameState.GetVisibleTanks(aic.Tank)

	// Let AI decide what to do with the filtered tank list
	err := aic.AI.Update(aic.Tank, gameState, aic.Commands)

	// Restore the original Tanks slice
	gameState.Tanks = originalTanks

	if err != nil {
		return err
	}

	// Execute commands
	if aic.Commands.MoveForward {
		aic.Tank.MoveForward(deltaTime)
	}
	if aic.Commands.MoveBackward {
		aic.Tank.MoveBackward(deltaTime)
	}
	if aic.Commands.TurnLeft {
		aic.Tank.TurnLeft(deltaTime)
	}
	if aic.Commands.TurnRight {
		aic.Tank.TurnRight(deltaTime)
	}
	if aic.Commands.Fire {
		gameState.FireProjectile(aic.Tank)
	}

	return nil
}
