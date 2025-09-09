package game

import ()

type GameState struct {
	Tanks         []*Tank
	Projectiles   []*Projectile
	AIControllers []*AIController
	
	// Arena bounds
	ArenaWidth  float64
	ArenaHeight float64
	
	// Game state
	GameTime    float64
	IsRunning   bool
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
	}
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
