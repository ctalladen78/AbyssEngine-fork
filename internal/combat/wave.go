package combat

import (
	"github.com/OpenDiablo2/AbyssEngine/internal/entities"
	"github.com/OpenDiablo2/AbyssEngine/internal/physics"
)

// EnemyWave manages groups of enemies with coordinated behavior
type EnemyWave struct {
	WaveID        int
	Enemies       map[int]*entities.Character
	AIControllers map[int]*SmartMobAI
	Director      *CombatDirector
	TeamID        int

	// Wave configuration
	Difficulty        float64 // 0.5 (easy) to 2.0 (hard)
	CoordinationLevel float64 // 0.0 (solo) to 1.0 (perfect coordination)

	// Statistics
	EnemiesDefeated int
	IsActive        bool
}

func NewEnemyWave(waveID, teamID int, difficulty float64) *EnemyWave {
	maxTokens := int(3.0 * difficulty) // Scale tokens with difficulty
	if maxTokens < 1 {
		maxTokens = 1
	}

	return &EnemyWave{
		WaveID:            waveID,
		Enemies:           make(map[int]*entities.Character),
		AIControllers:     make(map[int]*SmartMobAI),
		Director:          NewCombatDirector(maxTokens),
		TeamID:            teamID,
		Difficulty:        difficulty,
		CoordinationLevel: 0.5 + (difficulty-1.0)*0.25,
		IsActive:          true,
	}
}

// AddEnemy adds enemy to wave
func (ew *EnemyWave) AddEnemy(
	enemy *entities.Character,
	role MobRole,
) {
	ew.Enemies[enemy.ID] = enemy

	// Create AI controller with personality based on difficulty
	controller := NewSmartMobAI(enemy.ID, ew.TeamID, role)

	// Scale stats based on difficulty
	controller.Aggression = 0.5 + ew.Difficulty*0.3
	controller.Intelligence = 0.4 + ew.Difficulty*0.4
	controller.Reflexes = 0.5 + ew.Difficulty*0.35

	// Give higher difficulty mobs longer anticipation (telegraphing more clearly)
	if ew.Difficulty > 1.0 {
		controller.AnticipationDuration *= 0.7 // Shorter telegraph = harder
	} else {
		controller.AnticipationDuration *= 1.2 // Longer telegraph = easier
	}

	ew.AIControllers[enemy.ID] = controller
}

// SpawnEnemies spawns multiple enemies of same type
func (ew *EnemyWave) SpawnEnemies(
	count int,
	baseStats *entities.Character,
	role MobRole,
	startX, startY float64,
) {
	for i := 0; i < count; i++ {
		enemy := &entities.Character{
			ID:       len(ew.Enemies) + 1,
			IsPlayer: false,
			Health: entities.Health{
				Current: baseStats.Health.Max,
				Max:     baseStats.Health.Max,
			},
			Stats: baseStats.Stats,
			Transform: entities.Transform{
				Position: physics.Vec2{X: startX + float64(i)*80, Y: startY},
			},
			Collider:    baseStats.Collider,
			CombatState: entities.CombatState{},
		}

		// Scale stats by difficulty
		enemy.Stats.AttackPower = int(float64(baseStats.Stats.AttackPower) * ew.Difficulty)
		enemy.Health.Max = int(float64(baseStats.Health.Max) * ew.Difficulty)
		enemy.Health.Current = enemy.Health.Max

		ew.AddEnemy(enemy, role)
	}
}

// Update all enemies in wave
func (ew *EnemyWave) Update(
	allCharacters []*entities.Character,
	deltaTime float64,
) {
	ew.Director.Update(deltaTime)

	// Update each enemy
	for mobID, controller := range ew.AIControllers {
		mob := ew.Enemies[mobID]

		if !mob.Health.IsAlive() {
			ew.EnemiesDefeated++
			delete(ew.AIControllers, mobID)
			delete(ew.Enemies, mobID)
			continue
		}

		// Get AI movement
		movement := controller.Update(mob, allCharacters, ew.Director, deltaTime)

		// Apply movement to character
		applyMovement(mob, movement, deltaTime)
	}

	// Check if wave is cleared
	if len(ew.Enemies) == 0 {
		ew.IsActive = false
	}
}

func applyMovement(character *entities.Character, movement physics.Vec2, deltaTime float64) {
	acceleration := character.Stats.MovementSpeed * 2.0
	character.Velocity.Linear.X += movement.X * acceleration * deltaTime
	character.Velocity.Linear.Y += movement.Y * acceleration * deltaTime

	// Cap velocity
	maxVelocity := character.Stats.MovementSpeed
	currentSpeed := physics.Distance(character.Velocity.Linear, physics.Vec2{})
	if currentSpeed > maxVelocity {
		normalized := physics.Vec2{
			X: character.Velocity.Linear.X / currentSpeed,
			Y: character.Velocity.Linear.Y / currentSpeed,
		}
		character.Velocity.Linear = physics.Vec2{
			X: normalized.X * maxVelocity,
			Y: normalized.Y * maxVelocity,
		}
	}
}
