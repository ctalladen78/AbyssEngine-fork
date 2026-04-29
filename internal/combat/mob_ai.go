package combat

import (
	"math"
	"math/rand"
	"time"

	"github.com/OpenDiablo2/AbyssEngine/internal/entities"
	"github.com/OpenDiablo2/AbyssEngine/internal/physics"
)

// MobState defines AI states for mobs
type MobState int

const (
	StateIdle MobState = iota
	StateSearching      // Looking for targets
	StateChasing        // Moving to target
	StateCircling       // Tactical flanking movement
	StateAnticipation   // Wind-up for attack
	StateAttacking      // Active attack with hitbox
	StateRecovery       // Post-attack vulnerability
	StateKnockedback    // Stunned from impact
)

func (ms MobState) String() string {
	states := []string{
		"Idle", "Searching", "Chasing", "Circling",
		"Anticipation", "Attacking", "Recovery", "Knockedback",
	}
	if ms >= 0 && ms < MobState(len(states)) {
		return states[ms]
	}
	return "Unknown"
}

// SmartMobAI individual mob AI controller
type SmartMobAI struct {
	// Identification
	MobID  int
	TeamID int // For coordinated attacks
	Role   MobRole

	// State machine
	CurrentState   MobState
	StateTimer     float64
	StateStartTime time.Time

	// Combat awareness
	TargetID       int
	LastSeenPlayer physics.Vec2
	SearchRadius   float64
	AttackRange    float64

	// Decision making
	LastDecision   float64
	DecisionDelay  float64
	HasAttackToken bool
	RequestedToken bool

	// Movement behavior
	PreferredDistance float64
	FlankingRadius    float64

	// Tactical parameters
	AnticipationDuration float64
	AttackDuration       float64
	RecoveryDuration     float64

	// Personality (varies difficulty)
	Aggression   float64 // 0-1, how likely to attack vs dodge
	Intelligence float64 // 0-1, how tactical in movement
	Reflexes     float64 // 0-1, reaction speed
}

type MobRole int

const (
	RoleBasic MobRole = iota
	RoleTanker        // Tank damage, front-line
	RoleFlanker       // Mobility, surround player
	RoleDisruptor     // Interrupt player actions
)

// NewSmartMobAI constructor
func NewSmartMobAI(mobID, teamID int, role MobRole) *SmartMobAI {
	return &SmartMobAI{
		MobID:                mobID,
		TeamID:               teamID,
		Role:                 role,
		CurrentState:         StateIdle,
		TargetID:             -1,
		SearchRadius:         400.0,
		AttackRange:          60.0,
		DecisionDelay:        0.3,
		PreferredDistance:    80.0,
		FlankingRadius:       120.0,
		AnticipationDuration: 0.4,
		AttackDuration:       0.2,
		RecoveryDuration:     0.3,
		Aggression:           0.7,
		Intelligence:         0.6,
		Reflexes:             0.8,
	}
}

// Update main AI update function
func (ai *SmartMobAI) Update(
	mob *entities.Character,
	allCharacters []*entities.Character,
	director *CombatDirector,
	deltaTime float64,
) physics.Vec2 {
	ai.StateTimer += deltaTime
	ai.LastDecision += deltaTime

	// Update attack token status
	if !ai.HasAttackToken && ai.RequestedToken {
		ai.HasAttackToken = director.RequestToken(ai.MobID)
	}

	// Decision making at intervals
	if ai.LastDecision >= ai.DecisionDelay {
		ai.MakeDecision(mob, allCharacters, director)
		ai.LastDecision = 0
	}

	// Execute current state
	return ai.ExecuteState(mob, allCharacters, director, deltaTime)
}

// MakeDecision makes tactical decisions
func (ai *SmartMobAI) MakeDecision(
	mob *entities.Character,
	allCharacters []*entities.Character,
	director *CombatDirector,
) {
	// Find nearest player
	player := ai.FindNearestPlayer(mob, allCharacters)

	if player == nil || !player.Health.IsAlive() {
		ai.CurrentState = StateSearching
		ai.TargetID = -1
		return
	}

	ai.TargetID = player.ID
	distToPlayer := physics.Distance(mob.Transform.Position, player.Transform.Position)

	// Decision tree based on distance and state
	switch {
	case distToPlayer > ai.SearchRadius:
		// Out of range, search
		ai.CurrentState = StateSearching

	case distToPlayer > ai.PreferredDistance:
		// Chase to optimal distance
		ai.CurrentState = StateChasing

	case distToPlayer <= ai.AttackRange:
		// In attack range - decide on attack
		if ai.CanInitiateAttack(director) {
			ai.CurrentState = StateAnticipation
			ai.RequestedToken = true
		} else if ai.Intelligence > rand.Float64() {
			// Use intelligence to flank instead of rushing
			ai.CurrentState = StateCircling
		} else {
			ai.CurrentState = StateChasing
		}

	default:
		// Optimal fighting distance - flank around player
		if ai.Intelligence > 0.4 && rand.Float64() < 0.3 {
			ai.CurrentState = StateCircling
		} else {
			ai.CurrentState = StateChasing
		}
	}
}

// CanInitiateAttack checks if mob can start an attack
func (ai *SmartMobAI) CanInitiateAttack(director *CombatDirector) bool {
	if ai.CurrentState == StateRecovery || ai.CurrentState == StateAttacking {
		return false
	}

	// Only attack if we have a token or director approves
	return director.CanAttack(ai.MobID, ai.TeamID)
}

// ExecuteState executes state behavior
func (ai *SmartMobAI) ExecuteState(
	mob *entities.Character,
	allCharacters []*entities.Character,
	director *CombatDirector,
	deltaTime float64,
) physics.Vec2 {
	var movement physics.Vec2

	switch ai.CurrentState {
	case StateIdle:
		movement = ai.ExecuteIdle(mob, deltaTime)

	case StateSearching:
		movement = ai.ExecuteSearching(mob, deltaTime)

	case StateChasing:
		player := ai.FindCharacterByID(allCharacters, ai.TargetID)
		if player != nil {
			movement = ai.ExecuteChasing(mob, player, deltaTime)
		}

	case StateCircling:
		player := ai.FindCharacterByID(allCharacters, ai.TargetID)
		if player != nil {
			movement = ai.ExecuteCircling(mob, player, deltaTime)
		}

	case StateAnticipation:
		movement = ai.ExecuteAnticipation(mob, deltaTime)

	case StateAttacking:
		movement = ai.ExecuteAttacking(mob, allCharacters, director, deltaTime)

	case StateRecovery:
		movement = ai.ExecuteRecovery(mob, deltaTime)

	case StateKnockedback:
		movement = ai.ExecuteKnockedback(mob, deltaTime)
	}

	return movement
}

// ExecuteIdle state implementation
func (ai *SmartMobAI) ExecuteIdle(mob *entities.Character, deltaTime float64) physics.Vec2 {
	return physics.Vec2{} // No movement
}

func (ai *SmartMobAI) ExecuteSearching(mob *entities.Character, deltaTime float64) physics.Vec2 {
	// Wander slowly while searching
	angle := (ai.StateTimer / 2.0) * math.Pi * 2
	return physics.Vec2{
		X: math.Cos(angle) * 0.3,
		Y: math.Sin(angle) * 0.3,
	}
}

func (ai *SmartMobAI) ExecuteChasing(
	mob *entities.Character,
	target *entities.Character,
	deltaTime float64,
) physics.Vec2 {
	// Direct chase toward target
	direction := physics.Vec2{
		X: target.Transform.Position.X - mob.Transform.Position.X,
		Y: target.Transform.Position.Y - mob.Transform.Position.Y,
	}

	dist := physics.Distance(direction, physics.Vec2{})
	if dist > 0 {
		direction.X /= dist
		direction.Y /= dist
	}

	return direction
}

func (ai *SmartMobAI) ExecuteCircling(
	mob *entities.Character,
	target *entities.Character,
	deltaTime float64,
) physics.Vec2 {
	// Tactical circling - maintain distance while orbiting
	direction := physics.Vec2{
		X: target.Transform.Position.X - mob.Transform.Position.X,
		Y: target.Transform.Position.Y - mob.Transform.Position.Y,
	}

	dist := physics.Distance(direction, physics.Vec2{})
	if dist == 0 {
		return physics.Vec2{}
	}

	// Normalize
	direction.X /= dist
	direction.Y /= dist

	// Get desired distance
	desiredDist := ai.PreferredDistance + ai.FlankingRadius

	// If too close, back away perpendicular
	if dist < ai.PreferredDistance*0.8 {
		perpX := -direction.Y
		perpY := direction.X

		// Randomize which direction to circle
		if rand.Float64() > 0.5 {
			perpX = -perpX
			perpY = -perpY
		}

		return physics.Vec2{X: perpX * 0.6, Y: perpY * 0.6}
	}

	// Orbit around player
	circleAngle := ai.StateTimer * 1.5 // Rad per second

	orbitX := target.Transform.Position.X + math.Cos(circleAngle)*desiredDist
	orbitY := target.Transform.Position.Y + math.Sin(circleAngle)*desiredDist

	moveDir := physics.Vec2{
		X: orbitX - mob.Transform.Position.X,
		Y: orbitY - mob.Transform.Position.Y,
	}

	moveDist := physics.Distance(moveDir, physics.Vec2{})
	if moveDist > 0 {
		moveDir.X /= moveDist
		moveDir.Y /= moveDist
	}

	return moveDir
}

func (ai *SmartMobAI) ExecuteAnticipation(
	mob *entities.Character,
	deltaTime float64,
) physics.Vec2 {
	// Wind-up animation - slow down and telegraph intent
	progress := ai.StateTimer / ai.AnticipationDuration

	if progress >= 1.0 {
		// Transition to attacking
		ai.CurrentState = StateAttacking
		ai.StateTimer = 0
		ai.HasAttackToken = false
	}

	// Return minimal movement (slowed)
	return physics.Vec2{X: mob.Velocity.Linear.X * 0.1, Y: mob.Velocity.Linear.Y * 0.1}
}

func (ai *SmartMobAI) ExecuteAttacking(
	mob *entities.Character,
	allCharacters []*entities.Character,
	director *CombatDirector,
	deltaTime float64,
) physics.Vec2 {
	progress := ai.StateTimer / ai.AttackDuration

	// Trigger attack at start of state
	if ai.StateTimer < deltaTime {
		player := ai.FindCharacterByID(allCharacters, ai.TargetID)
		if player != nil {
			ai.PerformMeleeAttack(mob, player, director)
		}
	}

	if progress >= 1.0 {
		// Transition to recovery
		ai.CurrentState = StateRecovery
		ai.StateTimer = 0
		ai.RequestedToken = false
	}

	// Small lunge forward during attack
	direction := physics.Vec2{
		X: mob.Velocity.Linear.X,
		Y: mob.Velocity.Linear.Y,
	}

	return physics.Vec2{
		X: direction.X * 0.5 * (1.0 - progress),
		Y: direction.Y * 0.5 * (1.0 - progress),
	}
}

func (ai *SmartMobAI) ExecuteRecovery(mob *entities.Character, deltaTime float64) physics.Vec2 {
	progress := ai.StateTimer / ai.RecoveryDuration

	if progress >= 1.0 {
		// Recovery complete, return to decision making
		ai.CurrentState = StateSearching
		ai.StateTimer = 0
	}

	// Greatly reduced mobility during recovery
	return physics.Vec2{}
}

func (ai *SmartMobAI) ExecuteKnockedback(mob *entities.Character, deltaTime float64) physics.Vec2 {
	knockbackDuration := 0.3
	if ai.StateTimer >= knockbackDuration {
		ai.CurrentState = StateSearching
		ai.StateTimer = 0
	}

	return physics.Vec2{} // Knockback handled by physics system
}

// PerformMeleeAttack performs coordinated melee attack
func (ai *SmartMobAI) PerformMeleeAttack(
	mob *entities.Character,
	target *entities.Character,
	director *CombatDirector,
) {
	if !ai.HasAttackToken {
		return
	}

	// Apply damage
	damageVariance := float64(mob.Stats.AttackPower) * 0.2
	damage := mob.Stats.AttackPower + int(randomRange(-damageVariance, damageVariance))
	target.Health.TakeDamage(damage)

	// Calculate knockback direction
	direction := physics.Vec2{
		X: target.Transform.Position.X - mob.Transform.Position.X,
		Y: target.Transform.Position.Y - mob.Transform.Position.Y,
	}

	dist := physics.Distance(direction, physics.Vec2{})
	if dist > 0 {
		direction.X /= dist
		direction.Y /= dist
	}

	knockbackForce := 150.0
	target.Velocity.Linear = physics.Vec2{
		X: direction.X * knockbackForce,
		Y: direction.Y * knockbackForce,
	}

	// Notify director
	director.RegisterHit(ai.MobID)
}

// FindNearestPlayer finds the nearest player character
func (ai *SmartMobAI) FindNearestPlayer(mob *entities.Character, characters []*entities.Character) *entities.Character {
	var nearest *entities.Character
	var minDist float64 = math.MaxFloat64

	for _, char := range characters {
		if char.IsPlayer && char.Health.IsAlive() {
			dist := physics.Distance(
				mob.Transform.Position,
				char.Transform.Position,
			)
			if dist < minDist {
				minDist = dist
				nearest = char
			}
		}
	}

	return nearest
}

// FindCharacterByID finds a character by its ID
func (ai *SmartMobAI) FindCharacterByID(characters []*entities.Character, id int) *entities.Character {
	for _, char := range characters {
		if char.ID == id {
			return char
		}
	}
	return nil
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}
