package game

import (
	"math"
	"tank-game/lib/common"
)

type GameState struct {
	Tanks         []*Tank
	Projectiles   []*Projectile
	AIControllers []*AIController

	// Arena bounds
	ArenaWidth  float64
	ArenaHeight float64

	// Game state
	GameTime  float64
	IsRunning bool

	// Map reference for collision detection
	GameMap *GameMap
}

func NewGameState(arenaWidth, arenaHeight float64) *GameState {
	return &GameState{
		Tanks:         make([]*Tank, 0),
		Projectiles:   make([]*Projectile, 0),
		AIControllers: make([]*AIController, 0),
		ArenaWidth:    arenaWidth,
		ArenaHeight:   arenaHeight,
		GameTime:      0,
		IsRunning:     true,
		GameMap:       nil, // Will be set by main
	}
}

func (gs *GameState) SetGameMap(gameMap *GameMap) {
	gs.GameMap = gameMap
}

func (gs *GameState) AddTank(tank *Tank) {
	gs.Tanks = append(gs.Tanks, tank)
}

func (gs *GameState) AddAI(ai AI, tank *Tank) error {
	controller := NewAIController(ai, tank)
	err := controller.Initialize(gs)
	if err != nil {
		return err
	}
	gs.AIControllers = append(gs.AIControllers, controller)
	return nil
}

func (gs *GameState) AddProjectile(projectile *Projectile) {
	gs.Projectiles = append(gs.Projectiles, projectile)
}

func (gs *GameState) FireProjectile(tank *Tank) {
	if !tank.CanFire() {
		return
	}

	// Get barrel end position and direction
	barrelEnd := tank.GetBarrelEnd()
	direction := tank.Rotation + tank.BarrelRotation

	// Create projectile
	projectile := NewProjectile(barrelEnd, direction, tank.ProjectileDamage, tank)
	gs.AddProjectile(projectile)

	// Start cooldown
	tank.StartFireCooldown()
}

func (gs *GameState) Update(deltaTime float64) {
	if !gs.IsRunning {
		return
	}

	gs.GameTime += deltaTime

	// Update AI controllers
	for _, controller := range gs.AIControllers {
		controller.Update(gs, deltaTime)
	}

	// Update tanks
	for _, tank := range gs.Tanks {
		tank.Update(deltaTime)

		// Keep tanks in bounds
		gs.keepTankInBounds(tank)
	}

	// Handle tank-to-tank collisions
	gs.handleTankCollisions()

	// Update projectiles
	for i := len(gs.Projectiles) - 1; i >= 0; i-- {
		projectile := gs.Projectiles[i]
		projectile.Update(deltaTime)

		// Check bounds
		projectile.CheckBounds(gs.ArenaWidth, gs.ArenaHeight)

		// Check collisions with tanks
		for _, tank := range gs.Tanks {
			if projectile.CheckCollisionWithTank(tank) {
				tank.TakeDamage(projectile.Damage)
				projectile.IsActive = false
				break
			}
		}

		// Remove inactive projectiles
		if !projectile.IsActive {
			gs.Projectiles = append(gs.Projectiles[:i], gs.Projectiles[i+1:]...)
		}
	}

	// Check win condition
	aliveTanks := 0
	for _, tank := range gs.Tanks {
		if tank.IsAlive {
			aliveTanks++
		}
	}

	if aliveTanks <= 1 {
		// Game over - could trigger end game logic
	}
}

func (gs *GameState) keepTankInBounds(tank *Tank) {
	tankRadius := 15.0

	// Keep within arena bounds
	if tank.Position.X < tankRadius {
		tank.Position.X = tankRadius
		tank.Velocity.X = 0
	}
	if tank.Position.X > gs.ArenaWidth-tankRadius {
		tank.Position.X = gs.ArenaWidth - tankRadius
		tank.Velocity.X = 0
	}
	if tank.Position.Y < tankRadius {
		tank.Position.Y = tankRadius
		tank.Velocity.Y = 0
	}
	if tank.Position.Y > gs.ArenaHeight-tankRadius {
		tank.Position.Y = gs.ArenaHeight - tankRadius
		tank.Velocity.Y = 0
	}

	// Check water collision and push tank back if in water
	if gs.GameMap != nil && !gs.GameMap.IsValidTankPosition(tank.Position, tankRadius) {
		// Find nearest valid position by trying different directions
		found := false
		maxSearchDistance := 50.0

		for distance := 5.0; distance <= maxSearchDistance && !found; distance += 5.0 {
			for angle := 0.0; angle < 2*math.Pi; angle += math.Pi / 4 {
				testX := tank.Position.X + math.Cos(angle)*distance
				testY := tank.Position.Y + math.Sin(angle)*distance
				testPos := common.Vector2{X: testX, Y: testY}

				// Keep within bounds
				if testX >= tankRadius && testX <= gs.ArenaWidth-tankRadius &&
					testY >= tankRadius && testY <= gs.ArenaHeight-tankRadius {

					if gs.GameMap.IsValidTankPosition(testPos, tankRadius) {
						tank.Position = testPos
						tank.Velocity.X = 0
						tank.Velocity.Y = 0
						found = true
						break
					}
				}
			}
		}
	}
}

func (gs *GameState) IsValidPosition(position common.Vector2, tankRadius float64) bool {
	// Check bounds
	if position.X < tankRadius || position.X > gs.ArenaWidth-tankRadius ||
		position.Y < tankRadius || position.Y > gs.ArenaHeight-tankRadius {
		return false
	}

	// Check water collision if map is available
	if gs.GameMap != nil {
		return gs.GameMap.IsValidTankPosition(position, tankRadius)
	}

	return true
}

func (gs *GameState) GetAliveTanks() []*Tank {
	alive := make([]*Tank, 0)
	for _, tank := range gs.Tanks {
		if tank.IsAlive {
			alive = append(alive, tank)
		}
	}
	return alive
}

func (gs *GameState) IsTankValid(tank *Tank) bool {
	for _, t := range gs.Tanks {
		if t == tank && t.IsAlive {
			return true
		}
	}
	return false
}

func (gs *GameState) handleTankCollisions() {
	tankRadius := 15.0 // Half of tank size (25x25)

	for i, tankA := range gs.Tanks {
		if !tankA.IsAlive {
			continue
		}

		for j, tankB := range gs.Tanks {
			if i >= j || !tankB.IsAlive {
				continue // Skip same tank or already checked pairs
			}

			// Calculate distance between tank centers
			dx := tankA.Position.X - tankB.Position.X
			dy := tankA.Position.Y - tankB.Position.Y
			distance := math.Sqrt(dx*dx + dy*dy)

			// Check for collision
			minDistance := tankRadius * 2
			if distance < minDistance {
				// Calculate overlap
				overlap := minDistance - distance

				// Normalize direction vector
				if distance > 0 {
					dx /= distance
					dy /= distance
				} else {
					// Tanks are exactly on top of each other, push apart randomly
					dx = 1.0
					dy = 0.0
				}

				// Push tanks apart (half overlap each)
				pushDistance := overlap * 0.5
				tankA.Position.X += dx * pushDistance
				tankA.Position.Y += dy * pushDistance
				tankB.Position.X -= dx * pushDistance
				tankB.Position.Y -= dy * pushDistance

				// Stop their velocities to prevent bouncing
				tankA.Velocity.X = 0
				tankA.Velocity.Y = 0
				tankB.Velocity.X = 0
				tankB.Velocity.Y = 0

				// Keep them in bounds after pushing
				gs.keepTankInBounds(tankA)
				gs.keepTankInBounds(tankB)
			}
		}
	}
}
