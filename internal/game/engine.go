package game

import (
	"github.com/OpenDiablo2/AbyssEngine/internal/combat"
	"github.com/OpenDiablo2/AbyssEngine/internal/entities"
	"github.com/OpenDiablo2/AbyssEngine/internal/physics"
)

type GameEngine struct {
	Player        *entities.Character
	CurrentWave   *combat.EnemyWave
	PhysicsSystem *physics.PhysicsSystem
	AllCharacters []*entities.Character
}

func (ge *GameEngine) Update(deltaTime float64) {
	// Update physics for all characters
	for _, char := range ge.AllCharacters {
		ge.PhysicsSystem.Update(&char.Transform.Position, &char.Velocity.Linear, deltaTime)
	}

	// Update current enemy wave
	if ge.CurrentWave != nil && ge.CurrentWave.IsActive {
		// Get all combatants
		allChars := append(ge.AllCharacters, ge.Player)

		// Update wave AI
		ge.CurrentWave.Update(allChars, deltaTime)

		// Process combat
		ge.ProcessCombat(ge.CurrentWave, deltaTime)
	}

	// Remove dead entities
	ge.AllCharacters = filterAlive(ge.AllCharacters)
}

func (ge *GameEngine) ProcessCombat(
	wave *combat.EnemyWave,
	deltaTime float64,
) {
	// Check for player damage
	for _, enemy := range wave.Enemies {
		if !enemy.Health.IsAlive() {
			continue
		}

		controller := wave.AIControllers[enemy.ID]
		if controller.CurrentState == combat.StateAttacking {
			// Check if player is in range
			dist := physics.Distance(enemy.Transform.Position, ge.Player.Transform.Position)
			if dist < 70.0 {
				// Damage already applied in controller
			}
		}
	}
}

// SpawnWave spawns a new wave
func (ge *GameEngine) SpawnWave(difficulty float64, enemyCount int) {
	wave := combat.NewEnemyWave(1, 1, difficulty)

	// Define base enemy stats
	baseEnemy := &entities.Character{
		Health: entities.Health{Current: 50, Max: 50},
		Stats: entities.Stats{
			AttackPower:   10,
			MovementSpeed: 200.0,
		},
		Collider: entities.Collider{Radius: 20.0},
	}

	// Spawn enemies with varied roles
	for i := 0; i < enemyCount; i++ {
		role := combat.MobRole(i % 3) // Cycle through roles
		wave.SpawnEnemies(1, baseEnemy, role, 600.0+float64(i*100), 300.0)
	}

	ge.CurrentWave = wave
}

func filterAlive(characters []*entities.Character) []*entities.Character {
	var alive []*entities.Character
	for _, char := range characters {
		if char.Health.IsAlive() {
			alive = append(alive, char)
		}
	}
	return alive
}
