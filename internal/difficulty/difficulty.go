package difficulty

import (
	"github.com/OpenDiablo2/AbyssEngine/internal/combat"
)

// DifficultyProfile settings that scale encounter difficulty
type DifficultyProfile struct {
	Level                  int // 1-10
	EnemyCountMultiplier   float64
	EnemyStatMultiplier    float64
	EnemyDamageMultiplier  float64
	PlayerDamageMultiplier float64 // Less damage taken

	// AI behavior
	AIMobility   float64
	AIAggression float64
	AIIntelligence float64

	// Combat mechanics
	MaxSimultaneousAttacks int
	TokenRefreshRate       float64
	TelegraphDuration      float64
}

func NewDifficultyProfile(level int) DifficultyProfile {
	switch level {
	case 1: // Tutorial
		return DifficultyProfile{
			Level:                  1,
			EnemyCountMultiplier:   0.5,
			EnemyStatMultiplier:    0.5,
			EnemyDamageMultiplier:  0.5,
			PlayerDamageMultiplier: 2.0,
			AIMobility:             0.3,
			AIAggression:           0.2,
			AIIntelligence:         0.1,
			MaxSimultaneousAttacks: 1,
			TokenRefreshRate:       1.0,
			TelegraphDuration:      1.0,
		}

	case 5: // Normal
		return DifficultyProfile{
			Level:                  5,
			EnemyCountMultiplier:   1.0,
			EnemyStatMultiplier:    1.0,
			EnemyDamageMultiplier:  1.0,
			PlayerDamageMultiplier: 1.0,
			AIMobility:             0.6,
			AIAggression:           0.6,
			AIIntelligence:         0.5,
			MaxSimultaneousAttacks: 3,
			TokenRefreshRate:       2.0,
			TelegraphDuration:      0.5,
		}

	case 10: // Nightmare
		return DifficultyProfile{
			Level:                  10,
			EnemyCountMultiplier:   2.0,
			EnemyStatMultiplier:    2.0,
			EnemyDamageMultiplier:  2.0,
			PlayerDamageMultiplier: 0.5,
			AIMobility:             1.0,
			AIAggression:           1.0,
			AIIntelligence:         0.9,
			MaxSimultaneousAttacks: 6,
			TokenRefreshRate:       4.0,
			TelegraphDuration:      0.2,
		}

	default:
		// Linear interpolation between profiles
		if level < 5 {
			easy := NewDifficultyProfile(1)
			normal := NewDifficultyProfile(5)
			ratio := float64(level-1) / 4.0
			return interpolate(easy, normal, ratio)
		} else {
			normal := NewDifficultyProfile(5)
			hard := NewDifficultyProfile(10)
			ratio := float64(level-5) / 5.0
			return interpolate(normal, hard, ratio)
		}
	}
}

func interpolate(a, b DifficultyProfile, ratio float64) DifficultyProfile {
	return DifficultyProfile{
		Level:                  a.Level + int(float64(b.Level-a.Level)*ratio),
		EnemyCountMultiplier:   a.EnemyCountMultiplier + (b.EnemyCountMultiplier-a.EnemyCountMultiplier)*ratio,
		EnemyStatMultiplier:    a.EnemyStatMultiplier + (b.EnemyStatMultiplier-a.EnemyStatMultiplier)*ratio,
		EnemyDamageMultiplier:  a.EnemyDamageMultiplier + (b.EnemyDamageMultiplier-a.EnemyDamageMultiplier)*ratio,
		PlayerDamageMultiplier: a.PlayerDamageMultiplier + (b.PlayerDamageMultiplier-a.PlayerDamageMultiplier)*ratio,
		AIMobility:             a.AIMobility + (b.AIMobility-a.AIMobility)*ratio,
		AIAggression:           a.AIAggression + (b.AIAggression-a.AIAggression)*ratio,
		AIIntelligence:         a.AIIntelligence + (b.AIIntelligence-a.AIIntelligence)*ratio,
		MaxSimultaneousAttacks: a.MaxSimultaneousAttacks + int(float64(b.MaxSimultaneousAttacks-a.MaxSimultaneousAttacks)*ratio),
		TokenRefreshRate:       a.TokenRefreshRate + (b.TokenRefreshRate-a.TokenRefreshRate)*ratio,
		TelegraphDuration:      a.TelegraphDuration + (b.TelegraphDuration-a.TelegraphDuration)*ratio,
	}
}

// ApplyToWave applies difficulty to wave
func (dp DifficultyProfile) ApplyToWave(wave *combat.EnemyWave) {
	wave.Difficulty = dp.EnemyStatMultiplier
	wave.Director.TokenRefreshRate = dp.TokenRefreshRate
	wave.Director.MaxSimultaneousAttacks = dp.MaxSimultaneousAttacks

	// Apply to all enemies
	for _, controller := range wave.AIControllers {
		controller.Aggression = dp.AIAggression
		controller.Intelligence = dp.AIIntelligence
		controller.AnticipationDuration *= (1.0 / dp.TelegraphDuration)
	}
}
