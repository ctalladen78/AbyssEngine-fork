package main

import (
	"fmt"

	"github.com/OpenDiablo2/AbyssEngine/internal/combat"
	"github.com/OpenDiablo2/AbyssEngine/internal/difficulty"
	"github.com/OpenDiablo2/AbyssEngine/internal/entities"
	"github.com/OpenDiablo2/AbyssEngine/internal/physics"
)

func main() {
	ExampleCombat()
}

func ExampleCombat() {
	// Create player
	player := &entities.Character{
		ID:       0,
		IsPlayer: true,
		Health:   entities.Health{Current: 100, Max: 100},
		Stats:    entities.Stats{AttackPower: 15, MovementSpeed: 250.0},
		Transform: entities.Transform{
			Position: physics.Vec2{X: 400, Y: 300},
		},
		Collider: entities.Collider{Radius: 20.0},
	}

	// Create enemy wave (Normal difficulty)
	diffProfile := difficulty.NewDifficultyProfile(5)
	wave := combat.NewEnemyWave(1, 1, diffProfile.EnemyStatMultiplier)
	diffProfile.ApplyToWave(wave)

	// Spawn enemies
	baseEnemy := &entities.Character{
		Health: entities.Health{Current: 50, Max: 50},
		Stats:  entities.Stats{AttackPower: 10, MovementSpeed: 200.0},
		Collider: entities.Collider{Radius: 20.0},
	}

	// Spawn with different roles
	wave.SpawnEnemies(1, baseEnemy, combat.RoleTanker, 600.0, 300.0)
	wave.SpawnEnemies(2, baseEnemy, combat.RoleFlanker, 650.0, 300.0)

	// Combat simulation
	for frame := 0; frame < 600; frame++ { // 10 seconds at 60 FPS
		deltaTime := 1.0 / 60.0

		// Update wave
		allChars := append([]*entities.Character{player}, collectEnemyChars(wave)...)
		wave.Update(allChars, deltaTime)

		// Update physics
		phys := physics.NewPhysicsSystem()
		for _, char := range allChars {
			phys.Update(&char.Transform.Position, &char.Velocity.Linear, deltaTime)
		}

		// Check wave status
		if frame%60 == 0 {
			status := wave.Director.GetStatus()
			fmt.Printf("Frame %d: Active Attacks: %d, Tokens: %d, Enemies: %d\n",
				frame, status.ActiveAttacks, status.AvailableTokens, len(wave.Enemies))
		}

		// Check if wave is cleared
		if !wave.IsActive {
			fmt.Printf("Wave defeated in %.1f seconds\n", float64(frame)*deltaTime)
			break
		}
	}
}

func collectEnemyChars(wave *combat.EnemyWave) []*entities.Character {
	var chars []*entities.Character
	for _, enemy := range wave.Enemies {
		chars = append(chars, enemy)
	}
	return chars
}
