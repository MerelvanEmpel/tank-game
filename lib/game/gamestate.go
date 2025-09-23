package game

import (
	"math"
	"tank-game/lib/common"
)

// TankRadius defines the collision radius for tanks (half of tank size)
const TankRadius = 8.0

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
	Explosions    []*Explosion

	// Arena bounds (logical game world dimensions)
	ArenaWidth  float64
	ArenaHeight float64

	// Current window dimensions (scaled game area)
	WindowWidth  float64
	WindowHeight float64

	// Actual SDL window dimensions (real pixels)
	ActualWindowWidth  float64
	ActualWindowHeight float64

	// Scaling factors for coordinate transformation
	ScaleX float64
	ScaleY float64

	// Game state
	GameTime  float64
	IsRunning bool
	DebugMode bool
	IsPaused  bool
	TimeScale float64

	// Map reference for collision detection
	GameMap *GameMap

	// Callback for playing hit sound
	HitSoundCallback func()

	// Callback for win condition
	WinCallback func(*Tank)

	// Placement tracking for leaderboard
	NextPlacement int // Next placement to assign (starts at total AI count, decreases as AIs die)
}

func NewGameState(arenaWidth, arenaHeight float64) *GameState {
	return &GameState{
		Tanks:              make([]*Tank, 0),
		Projectiles:        make([]*Projectile, 0),
		AIControllers:      make([]*AIController, 0),
		HealthPopups:       make([]*HealthPopup, 0),
		Explosions:         make([]*Explosion, 0),
		ArenaWidth:         arenaWidth,
		ArenaHeight:        arenaHeight,
		WindowWidth:        arenaWidth, // Initialize with arena dimensions
		WindowHeight:       arenaHeight,
		ActualWindowWidth:  arenaWidth + 200, // Arena + leaderboard width
		ActualWindowHeight: arenaHeight,
		ScaleX:             1.0, // No scaling initially
		ScaleY:             1.0,
		GameTime:           0,
		IsRunning:          true,
		IsPaused:           false,
		TimeScale:          1.0,
		GameMap:            nil, // Will be set by main
	}
}

func (gs *GameState) SetGameMap(gameMap *GameMap) {
	gs.GameMap = gameMap
}

func (gs *GameState) UpdateWindowSize(newWidth, newHeight float64) {
	// Store actual window dimensions
	gs.ActualWindowWidth = newWidth
	gs.ActualWindowHeight = newHeight

	// Calculate the effective arena width (excluding leaderboard area)
	leaderboardWidth := 200.0
	effectiveWidth := newWidth - leaderboardWidth

	gs.WindowWidth = effectiveWidth
	gs.WindowHeight = newHeight

	// Calculate uniform scaling factor to maintain aspect ratio
	// Use the smaller ratio to ensure the entire arena fits in the window
	scaleX := effectiveWidth / gs.ArenaWidth
	scaleY := newHeight / gs.ArenaHeight
	uniformScale := math.Min(scaleX, scaleY)

	// Use uniform scaling for both axes to prevent position drift
	gs.ScaleX = uniformScale
	gs.ScaleY = uniformScale
}

// Transform game coordinates to screen coordinates
func (gs *GameState) GameToScreen(gameX, gameY float64) (float64, float64) {
	return gameX * gs.ScaleX, gameY * gs.ScaleY
}

// Transform screen coordinates to game coordinates
func (gs *GameState) ScreenToGame(screenX, screenY float64) (float64, float64) {
	return screenX / gs.ScaleX, screenY / gs.ScaleY
}

// GetLeaderboardBounds returns the leaderboard boundaries in game coordinates
// Following SOLID principles: Single Responsibility - this method only calculates leaderboard bounds
func (gs *GameState) GetLeaderboardBounds() (leftEdge, rightEdge, topEdge, bottomEdge float64) {
	// Base leaderboard width (consistent with render_gamestate.go)
	baseLeaderboardWidth := 200.0

	// Calculate scaled leaderboard width
	leaderboardWidth := baseLeaderboardWidth * gs.ScaleX

	// Convert to game coordinates
	leftEdge = (gs.ActualWindowWidth - leaderboardWidth) / gs.ScaleX
	rightEdge = gs.ActualWindowWidth / gs.ScaleX
	topEdge = 0
	bottomEdge = gs.ActualWindowHeight / gs.ScaleY

	return leftEdge, rightEdge, topEdge, bottomEdge
}

// IsInLeaderboardArea checks if a position with given radius overlaps with the leaderboard area
// Following SOLID principles: Single Responsibility - this method only checks leaderboard collision
func (gs *GameState) IsInLeaderboardArea(position common.Vector2, radius float64) bool {
	leftEdge, rightEdge, topEdge, bottomEdge := gs.GetLeaderboardBounds()

	// Check if any part of the tank (including radius) overlaps with leaderboard area
	tankLeft := position.X - radius
	tankRight := position.X + radius
	tankTop := position.Y - radius
	tankBottom := position.Y + radius

	// Check for overlap using AABB (Axis-Aligned Bounding Box) collision detection
	return tankRight > leftEdge && tankLeft < rightEdge &&
		tankBottom > topEdge && tankTop < bottomEdge
}

func (gs *GameState) AddTank(tank *Tank) {
	gs.Tanks = append(gs.Tanks, tank)
}

func (gs *GameState) AddAI(ai AI, tank *Tank, registryName string) error {
	controller := NewAIController(ai, tank, registryName)
	controller.Initialize()
	gs.AIControllers = append(gs.AIControllers, controller)

	// Update NextPlacement to total number of AIs (last to die gets 1st place)
	gs.NextPlacement = len(gs.AIControllers)

	return nil
}

func (gs *GameState) AddProjectile(projectile *Projectile) {
	gs.Projectiles = append(gs.Projectiles, projectile)
}

func (gs *GameState) AddExplosion(explosion *Explosion) {
	gs.Explosions = append(gs.Explosions, explosion)
}

// GetVisibleTanks returns only the tanks that are within the view range of the requesting tank
// This enforces view range restrictions at the game engine level
func (gs *GameState) GetVisibleTanks(requestingTank *Tank) []*Tank {
	var visibleTanks []*Tank
	viewRange := requestingTank.ViewRange

	for _, tank := range gs.Tanks {
		// Skip the requesting tank itself and dead tanks
		if tank == requestingTank || !tank.IsAlive {
			continue
		}

		// Calculate distance between tanks
		tankPos := tank.Position
		requestingTankPos := requestingTank.Position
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

func (gs *GameState) FireProjectile(tank *Tank) {
	if !tank.CanFire() {
		return
	}

	// Get barrel end position and direction
	barrelEnd := tank.GetBarrelEnd()
	direction := tank.Rotation

	// Create projectile
	projectile := NewProjectile(barrelEnd, direction, tank.ProjectileDamage, tank)
	gs.AddProjectile(projectile)

	// Start cooldown
	tank.StartFireCooldown()
}

func (gs *GameState) Update(deltaTime float64) {
	if !gs.IsRunning || gs.IsPaused {
		return
	}

	// Apply time scaling
	scaledDeltaTime := deltaTime * gs.TimeScale
	gs.GameTime += scaledDeltaTime

	// Update AI controllers
	for _, controller := range gs.AIControllers {
		controller.Update(gs, scaledDeltaTime)
	}

	// Update tanks
	for _, tank := range gs.Tanks {
		tank.Update(scaledDeltaTime)

		// Keep tanks in bounds
		gs.keepTankInBounds(tank)
	}

	// Handle tank-to-tank collisions
	gs.handleTankCollisions()

	// Update projectiles
	for i := len(gs.Projectiles) - 1; i >= 0; i-- {
		projectile := gs.Projectiles[i]
		projectile.Update(scaledDeltaTime)

		// Check bounds
		projectile.CheckBounds(gs.ArenaWidth, gs.ArenaHeight)

		// Check collisions with tanks
		for _, tank := range gs.Tanks {
			if projectile.CheckCollisionWithTank(tank) {
				// Check if tank was alive before taking damage
				wasAlive := tank.IsAlive
				tank.TakeDamage(projectile.Damage)

				// If tank died from this damage, assign placement
				if wasAlive && !tank.IsAlive {
					// Create explosion at tank position
					explosion := NewExplosion(tank.Position, 0.15) // 0.15 seconds per frame (configurable speed)
					gs.AddExplosion(explosion)

					// Find the AIController for this tank and assign placement
					for _, controller := range gs.AIControllers {
						if controller.Tank == tank && controller.Placement == 0 {
							controller.Placement = gs.NextPlacement
							gs.NextPlacement--
							break
						}
					}

					// If projectile has an owner, give health back
					if projectile.OwnerTank != nil && projectile.OwnerTank.IsAlive {
						projectile.OwnerTank.AddHealth(35)

						// Create health popup above the shooter tank
						popup := &HealthPopup{
							Position:    projectile.OwnerTank.Position,
							Text:        "+35 HP",
							Lifetime:    0,
							MaxLifetime: 1.0, // 1 second
						}
						gs.HealthPopups = append(gs.HealthPopups, popup)
					}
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
		popup.Lifetime += scaledDeltaTime

		// Remove expired popups
		if popup.Lifetime >= popup.MaxLifetime {
			gs.HealthPopups = append(gs.HealthPopups[:i], gs.HealthPopups[i+1:]...)
		}
	}

	// Update explosions
	for i := len(gs.Explosions) - 1; i >= 0; i-- {
		explosion := gs.Explosions[i]
		explosion.Update(scaledDeltaTime)

		// Remove inactive explosions
		if !explosion.IsActive {
			gs.Explosions = append(gs.Explosions[:i], gs.Explosions[i+1:]...)
		}
	}

	// Check win condition
	aliveTanks := gs.GetAliveTanks()

	if len(aliveTanks) == 1 {
		// One tank remaining - trigger win condition
		if gs.WinCallback != nil {
			gs.WinCallback(aliveTanks[0])
		}
	}
}

func (gs *GameState) keepTankInBounds(tank *Tank) {
	tankRadius := TankRadius
	pos := tank.Position

	// Keep within arena bounds
	if pos.X < tankRadius {
		tank.Position.X = tankRadius
		tank.Velocity.X = 0
	}
	if pos.X > gs.ArenaWidth-tankRadius {
		tank.Position.X = gs.ArenaWidth - tankRadius
		tank.Velocity.X = 0
	}
	if pos.Y < tankRadius {
		tank.Position.Y = tankRadius
		tank.Velocity.Y = 0
	}
	if pos.Y > gs.ArenaHeight-tankRadius {
		tank.Position.Y = gs.ArenaHeight - tankRadius
		tank.Velocity.Y = 0
	}

	// Check leaderboard collision - prevent tanks from moving into leaderboard area
	// Following SOLID principles: Single Responsibility - dedicated collision handling
	currentPos := tank.Position
	if gs.IsInLeaderboardArea(currentPos, tankRadius) {
		// Calculate the previous valid position (before this frame's movement)
		prevX := currentPos.X - tank.Velocity.X*0.016 // Approximate previous position
		prevY := currentPos.Y - tank.Velocity.Y*0.016
		prevPos := common.Vector2{X: prevX, Y: prevY}

		// If the previous position was valid and not in leaderboard area, move back to it
		if !gs.IsInLeaderboardArea(prevPos, tankRadius) &&
			prevX >= tankRadius && prevX <= gs.ArenaWidth-tankRadius &&
			prevY >= tankRadius && prevY <= gs.ArenaHeight-tankRadius {
			tank.Position = prevPos
		} else {
			// If we can't find a valid previous position, push tank away from leaderboard
			leftEdge, _, _, _ := gs.GetLeaderboardBounds()
			tank.Position.X = leftEdge - tankRadius - 1.0 // Push slightly away from edge
		}

		// Stop the tank's velocity (like hitting a solid wall)
		tank.Velocity.X = 0
		tank.Velocity.Y = 0
	}

	// Check water collision and treat it as a solid surface
	if gs.GameMap != nil && !gs.GameMap.IsValidTankPosition(currentPos, tankRadius) {
		// Calculate the previous valid position (before this frame's movement)
		prevX := currentPos.X - tank.Velocity.X*0.016 // Approximate previous position
		prevY := currentPos.Y - tank.Velocity.Y*0.016
		prevPos := common.Vector2{X: prevX, Y: prevY}

		// If the previous position was valid, move back to it
		if gs.GameMap.IsValidTankPosition(prevPos, tankRadius) &&
			prevX >= tankRadius && prevX <= gs.ArenaWidth-tankRadius &&
			prevY >= tankRadius && prevY <= gs.ArenaHeight-tankRadius &&
			!gs.IsInLeaderboardArea(prevPos, tankRadius) {
			tank.Position = prevPos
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

	// Check leaderboard collision - tanks cannot spawn or move into leaderboard area
	// Following SOLID principles: Open/Closed - extending validation without modifying existing logic
	if gs.IsInLeaderboardArea(position, tankRadius) {
		return false
	}

	// Check water collision if map is available
	if gs.GameMap != nil && !gs.GameMap.IsValidTankPosition(position, tankRadius) {
		return false
	}

	// Check collision with existing tanks
	minDistance := tankRadius * 2 // Minimum distance between tank centers
	for _, tank := range gs.Tanks {
		if !tank.IsAlive {
			continue
		}

		tankPos := tank.Position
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

// TogglePause toggles the pause state of the game
func (gs *GameState) TogglePause() {
	gs.IsPaused = !gs.IsPaused
}

// SetTimeScale sets the time scale for the game
func (gs *GameState) SetTimeScale(scale float64) {
	gs.TimeScale = scale
}

// Reset clears all dynamic game data while preserving the GameState instance
// This ensures input handlers that reference this GameState continue to work
func (gs *GameState) Reset() {
	// Clear all dynamic collections
	gs.Tanks = make([]*Tank, 0)
	gs.Projectiles = make([]*Projectile, 0)
	gs.AIControllers = make([]*AIController, 0)
	gs.HealthPopups = make([]*HealthPopup, 0)
	gs.Explosions = make([]*Explosion, 0)

	// Reset game state variables
	gs.GameTime = 0
	gs.IsRunning = true
	gs.IsPaused = false
	gs.TimeScale = 1.0
	gs.NextPlacement = 0

	// Note: We preserve window dimensions, scaling, callbacks, and GameMap
	// as these should not be reset during game restart
}

func (gs *GameState) handleTankCollisions() {
	tankRadius := TankRadius // Half of tank size (25x25)

	for i, tankA := range gs.Tanks {
		if !tankA.IsAlive {
			continue
		}

		for j, tankB := range gs.Tanks {
			if i >= j || !tankB.IsAlive {
				continue // Skip same tank or already checked pairs
			}

			// Calculate distance between tank centers
			posA := tankA.Position
			posB := tankB.Position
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
				tankA.Position = common.Vector2{X: posA.X + dx*pushDistance, Y: posA.Y + dy*pushDistance}
				tankB.Position = common.Vector2{X: posB.X - dx*pushDistance, Y: posB.Y - dy*pushDistance}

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
