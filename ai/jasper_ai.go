package ai

import (
	"math"
	"tank-game/lib/common"
	"tank-game/lib/game"
	"time"
)

// AdvancedAI implements an improved tank AI with tactical decision-making.
type AdvancedAI struct {
	name           string
	collisionTimer *time.Timer
	lastPosition   *common.Vector2
	isStuck        bool
	isReversing    bool
	reversingStart time.Time
}

// NewAdvancedAI creates a new instance of the advanced AI.
func NewAdvancedAI() *AdvancedAI {
	return &AdvancedAI{
		name: "Jasper AI",
	}
}

// GetName returns the name of the AI.
func (ai *AdvancedAI) GetName() string {
	return ai.name
}

// Initialize is called once at the start of the game.
func (ai *AdvancedAI) Initialize(tank *game.Tank, gameState *game.GameState) error {
	// Initialize state for collision detection and movement
	ai.lastPosition = &common.Vector2{X: tank.Position.X, Y: tank.Position.Y}
	ai.collisionTimer = time.NewTimer(50 * time.Millisecond)
	ai.isStuck = false
	ai.isReversing = false
	return nil
}

// Update is called on every game frame to control the tank.
func (ai *AdvancedAI) Update(tank *game.Tank, gameState *game.GameState, commands *game.Commands) error {
	// --- State-based Behavior Tree ---

	// Priority 1: Handle being stuck
	if ai.isReversing {
		commands.MoveBackward = true
		// Reverse for a fixed duration
		if time.Since(ai.reversingStart).Seconds() > 1.0 {
			ai.isReversing = false
		}
		return nil // Don't perform other actions while reversing
	}

	if ai.detectStuck(tank) {
		ai.isStuck = true
		ai.isReversing = true
		ai.reversingStart = time.Now()
		return nil
	}

	// Priority 2: Engage nearest enemy
	nearestEnemy := ai.findNearestEnemy(tank, gameState)
	if nearestEnemy != nil {
		ai.engageEnemy(tank, nearestEnemy, commands)
	} else {
		// Priority 3: Patrol if no enemy is found
		ai.patrol(tank, commands)
	}

	// Always update position for the next check
	ai.lastPosition.X = tank.Position.X
	ai.lastPosition.Y = tank.Position.Y
	return nil
}

// detectStuck checks if the tank's speed has dropped, indicating a collision.
func (ai *AdvancedAI) detectStuck(tank *game.Tank) bool {
	currentSpeed := math.Sqrt(tank.Velocity.X*tank.Velocity.X + tank.Velocity.Y*tank.Velocity.Y)

	// If the tank is trying to move forward but its speed is very low,
	// it's likely stuck. A small buffer accounts for acceleration time.
	if currentSpeed < 10.0 && tank.Velocity.Y > 0 { // Check if tank is moving in the positive Y direction (forward) and is slow
		if ai.lastPosition.X == tank.Position.X && ai.lastPosition.Y == tank.Position.Y {
			// If position hasn't changed, it's definitely stuck
			return true
		}
	}
	return false
}

// engageEnemy contains the logic for targeting and attacking an enemy.
func (ai *AdvancedAI) engageEnemy(tank *game.Tank, enemy *game.Tank, commands *game.Commands) {
	// Predict enemy's future position to improve targeting accuracy
	projectileSpeed := 200.0 // Assuming a constant projectile speed
	dist := ai.getDistance(tank.Position, enemy.Position)
	timeToTarget := dist / projectileSpeed

	// Predict enemy's future position based on their velocity
	predictedX := enemy.Position.X + enemy.Velocity.X*timeToTarget
	predictedY := enemy.Position.Y + enemy.Velocity.Y*timeToTarget
	predictedPosition := common.Vector2{X: predictedX, Y: predictedY}

	// Calculate angle to the predicted position
	targetAngle := math.Atan2(predictedPosition.Y-tank.Position.Y, predictedPosition.X-tank.Position.X)
	angleDiff := targetAngle - tank.Rotation

	// Normalize angle difference to be within [-π, π]
	ai.normalizeAngle(&angleDiff)

	// Turn towards the predicted position
	if angleDiff > 0.05 { // A small threshold for precision
		commands.TurnRight = true
	} else if angleDiff < -0.05 {
		commands.TurnLeft = true
	}

	// Fire if we are well-aimed and can fire
	if math.Abs(angleDiff) < 0.1 && tank.CanFire() {
		commands.Fire = true
	}

	// Move forward to maintain pressure, but don't get stuck
	commands.MoveForward = true
}

// patrol implements a simple movement pattern when no enemies are in sight.
func (ai *AdvancedAI) patrol(tank *game.Tank, commands *game.Commands) {
	// A simple patrol by just moving forward and turning randomly to explore
	commands.MoveForward = true
	// You could add logic here to navigate to a target patrol point
}

// findNearestEnemy finds the closest living enemy tank.
func (ai *AdvancedAI) findNearestEnemy(myTank *game.Tank, gameState *game.GameState) *game.Tank {
	var nearest *game.Tank
	minDistance := math.MaxFloat64

	for _, tank := range gameState.Tanks {
		if tank == myTank || !tank.IsAlive {
			continue
		}

		distance := ai.getDistance(myTank.Position, tank.Position)
		if distance < minDistance {
			minDistance = distance
			nearest = tank
		}
	}
	return nearest
}

// getDistance calculates the Euclidean distance between two points.
func (ai *AdvancedAI) getDistance(pos1, pos2 common.Vector2) float64 {
	dx := pos1.X - pos2.X
	dy := pos1.Y - pos2.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// normalizeAngle normalizes an angle to be in the range [-π, π].
func (ai *AdvancedAI) normalizeAngle(angle *float64) {
	for *angle > math.Pi {
		*angle -= 2 * math.Pi
	}
	for *angle < -math.Pi {
		*angle += 2 * math.Pi
	}
}
