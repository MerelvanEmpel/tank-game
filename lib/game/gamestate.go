package game

import (
	"math"
	"tank-game/lib/common"
)

type HealthPopup struct {
	Position    common.Vector2
	Text        string
	Lifetime    float64
	MaxLifetime float64
}

type GameState struct {
	Tanks         []*Tank
	Projectiles   []*Projectile
	AIControllers []*AIController
	HealthPopups  []*HealthPopup

	// Arena bounds (logical game world dimensions)
	ArenaWidth  float64
	ArenaHeight float64

	// Current window dimensions
	WindowWidth  float64
	WindowHeight float64

	// Scaling factors for coordinate transformation
	ScaleX float64
	ScaleY float64

	// Game state
	GameTime  float64
	IsRunning bool
	DebugMode bool

	// Map reference for collision detection
	GameMap *GameMap

	// Callback for playing hit sound
	HitSoundCallback func()
}

func NewGameState(arenaWidth, arenaHeight float64) *GameState {
	return &GameState{
		Tanks:         make([]*Tank, 0),
		Projectiles:   make([]*Projectile, 0),
		AIControllers: make([]*AIController, 0),
		HealthPopups:  make([]*HealthPopup, 0),
		ArenaWidth:    arenaWidth,
		ArenaHeight:   arenaHeight,
		WindowWidth:   arenaWidth, // Initialize with arena dimensions
		WindowHeight:  arenaHeight,
		ScaleX:        1.0, // No scaling initially
		ScaleY:        1.0,
		GameTime:      0,
		IsRunning:     true,
		GameMap:       nil, // Will be set by main
	}
}

func (gs *GameState) SetGameMap(gameMap *GameMap) {
	gs.GameMap = gameMap
}

func (gs *GameState) UpdateWindowSize(newWidth, newHeight float64) {
	gs.WindowWidth = newWidth
	gs.WindowHeight = newHeight

	// Calculate scaling factors to maintain aspect ratio
	gs.ScaleX = newWidth / gs.ArenaWidth
	gs.ScaleY = newHeight / gs.ArenaHeight
}

// Transform game coordinates to screen coordinates
func (gs *GameState) GameToScreen(gameX, gameY float64) (float64, float64) {
	return gameX * gs.ScaleX, gameY * gs.ScaleY
}

// Transform screen coordinates to game coordinates
func (gs *GameState) ScreenToGame(screenX, screenY float64) (float64, float64) {
	return screenX / gs.ScaleX, screenY / gs.ScaleY
}

func (gs *GameState) AddTank(tank *Tank) {
	gs.Tanks = append(gs.Tanks, tank)
}

func (gs *GameState) AddAI(ai AI, tank *Tank, registryName string) error {
	controller := NewAIController(ai, tank, registryName)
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

// GetVisibleTanks returns only the tanks that are within the view range of the requesting tank
// This enforces view range restrictions at the game engine level
func (gs *GameState) GetVisibleTanks(requestingTank *Tank) []*Tank {
	var visibleTanks []*Tank
	viewRange := requestingTank.GetViewRange()

	for _, tank := range gs.Tanks {
		// Skip the requesting tank itself and dead tanks
		if tank == requestingTank || !tank.IsAlive {
			continue
		}

		// Calculate distance between tanks
		tankPos := tank.GetPosition()
		requestingTankPos := requestingTank.GetPosition()
		dx := tankPos.X - requestingTankPos.X
		dy := tankPos.Y - requestingTankPos.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		// Only include tanks within view range
		if distance <= viewRange {
			visibleTanks = append(visibleTanks, tank)
		}
	}

	return visibleTanks
}

// AIGameState provides a restricted view of the game state for AI scripts
// It prevents direct access to all tanks and enforces view range restrictions
type AIGameState struct {
	gameState      *GameState
	requestingTank *Tank
}

// NewAIGameState creates a new AIGameState for the given tank
func NewAIGameState(gameState *GameState, requestingTank *Tank) *AIGameState {
	return &AIGameState{
		gameState:      gameState,
		requestingTank: requestingTank,
	}
}

// GetVisibleTanks returns only tanks within the requesting tank's view range
func (ags *AIGameState) GetVisibleTanks() []*Tank {
	return ags.gameState.GetVisibleTanks(ags.requestingTank)
}

// GetProjectiles returns all projectiles (no view range restriction needed)
func (ags *AIGameState) GetProjectiles() []*Projectile {
	return ags.gameState.Projectiles
}

// GetArenaWidth returns the arena width
func (ags *AIGameState) GetArenaWidth() float64 {
	return ags.gameState.ArenaWidth
}

// GetArenaHeight returns the arena height
func (ags *AIGameState) GetArenaHeight() float64 {
	return ags.gameState.ArenaHeight
}

// GetGameTime returns the current game time
func (ags *AIGameState) GetGameTime() float64 {
	return ags.gameState.GameTime
}

// GetGameMap returns the game map
func (ags *AIGameState) GetGameMap() *GameMap {
	return ags.gameState.GameMap
}

func (gs *GameState) FireProjectile(tank *Tank) {
	if !tank.CanFire() {
		return
	}

	// Get barrel end position and direction
	barrelEnd := tank.GetBarrelEnd()
	direction := tank.Rotation

	// Create projectile
	projectile := NewProjectile(barrelEnd, direction, tank.GetProjectileDamage(), tank)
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
				// Check if tank was alive before taking damage
				wasAlive := tank.IsAlive
				tank.TakeDamage(projectile.Damage)

				// If tank died from this damage and projectile has an owner, give health back
				if wasAlive && !tank.IsAlive && projectile.OwnerTank != nil && projectile.OwnerTank.IsAlive {
					projectile.OwnerTank.AddHealth(25)

					// Create health popup above the shooter tank
					popup := &HealthPopup{
						Position:    projectile.OwnerTank.GetPosition(),
						Text:        "+25 HP",
						Lifetime:    0,
						MaxLifetime: 1.0, // 1 second
					}
					gs.HealthPopups = append(gs.HealthPopups, popup)
				}

				// Play hit sound
				if gs.HitSoundCallback != nil {
					gs.HitSoundCallback()
				}
				projectile.IsActive = false
				break
			}
		}

		// Remove inactive projectiles
		if !projectile.IsActive {
			gs.Projectiles = append(gs.Projectiles[:i], gs.Projectiles[i+1:]...)
		}
	}

	// Update health popups
	for i := len(gs.HealthPopups) - 1; i >= 0; i-- {
		popup := gs.HealthPopups[i]
		popup.Lifetime += deltaTime

		// Remove expired popups
		if popup.Lifetime >= popup.MaxLifetime {
			gs.HealthPopups = append(gs.HealthPopups[:i], gs.HealthPopups[i+1:]...)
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
	pos := tank.GetPosition()

	// Keep within arena bounds
	if pos.X < tankRadius {
		pos.X = tankRadius
		tank.SetPosition(pos)
		tank.Velocity.X = 0
	}
	if pos.X > gs.ArenaWidth-tankRadius {
		pos.X = gs.ArenaWidth - tankRadius
		tank.SetPosition(pos)
		tank.Velocity.X = 0
	}
	if pos.Y < tankRadius {
		pos.Y = tankRadius
		tank.SetPosition(pos)
		tank.Velocity.Y = 0
	}
	if pos.Y > gs.ArenaHeight-tankRadius {
		pos.Y = gs.ArenaHeight - tankRadius
		tank.SetPosition(pos)
		tank.Velocity.Y = 0
	}

	// Check water collision and treat it as a solid surface
	currentPos := tank.GetPosition()
	if gs.GameMap != nil && !gs.GameMap.IsValidTankPosition(currentPos, tankRadius) {
		// Calculate the previous valid position (before this frame's movement)
		prevX := currentPos.X - tank.Velocity.X*0.016 // Approximate previous position
		prevY := currentPos.Y - tank.Velocity.Y*0.016
		prevPos := common.Vector2{X: prevX, Y: prevY}

		// If the previous position was valid, move back to it
		if gs.GameMap.IsValidTankPosition(prevPos, tankRadius) &&
			prevX >= tankRadius && prevX <= gs.ArenaWidth-tankRadius &&
			prevY >= tankRadius && prevY <= gs.ArenaHeight-tankRadius {
			tank.SetPosition(prevPos)
		}

		// Stop the tank's velocity (like hitting a solid wall)
		tank.Velocity.X = 0
		tank.Velocity.Y = 0
	}
}

func (gs *GameState) IsValidPosition(position common.Vector2, tankRadius float64) bool {
	// Check bounds
	if position.X < tankRadius || position.X > gs.ArenaWidth-tankRadius ||
		position.Y < tankRadius || position.Y > gs.ArenaHeight-tankRadius {
		return false
	}

	// Check water collision if map is available
	if gs.GameMap != nil && !gs.GameMap.IsValidTankPosition(position, tankRadius) {
		return false
	}

	// Check collision with objects if map is available
	if gs.GameMap != nil {
		objectManager := gs.GameMap.GetObjectManager()
		if objectManager != nil && objectManager.CheckCollision(position, tankRadius) {
			return false
		}
	}

	// Check collision with existing tanks
	minDistance := tankRadius * 2 // Minimum distance between tank centers
	for _, tank := range gs.Tanks {
		if !tank.IsAlive {
			continue
		}

		tankPos := tank.GetPosition()
		dx := position.X - tankPos.X
		dy := position.Y - tankPos.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance < minDistance {
			return false
		}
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
			posA := tankA.GetPosition()
			posB := tankB.GetPosition()
			dx := posA.X - posB.X
			dy := posA.Y - posB.Y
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
				newPosA := common.Vector2{X: posA.X + dx*pushDistance, Y: posA.Y + dy*pushDistance}
				newPosB := common.Vector2{X: posB.X - dx*pushDistance, Y: posB.Y - dy*pushDistance}
				tankA.SetPosition(newPosA)
				tankB.SetPosition(newPosB)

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
