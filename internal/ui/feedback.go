package ui

import (
	"time"

	"github.com/OpenDiablo2/AbyssEngine/internal/physics"
)

// CombatFeedback visual feedback system
type CombatFeedback struct {
	DamageNumbers    map[int]*DamageNumber
	EffectParticles  map[int]*ParticleEffect
	AttackIndicators map[int]*AttackIndicator
}

type DamageNumber struct {
	Value     int
	Position  physics.Vec2
	CreatedAt time.Time
	Duration  float64
}

type ParticleEffect struct {
	Position  physics.Vec2
	Type      string // "blood", "impact", "wind-up"
	Duration  float64
	CreatedAt time.Time
}

type AttackIndicator struct {
	MobID     int
	Intensity float64 // 0-1 for wind-up progress
	CreatedAt time.Time
}

func (cf *CombatFeedback) OnAttackWindup(mobPos physics.Vec2, mobID int) {
	cf.AttackIndicators[mobID] = &AttackIndicator{
		MobID:     mobID,
		Intensity: 0.0,
		CreatedAt: time.Now(),
	}

	// Visual effect: glow, sound cue, particle effect
}

func (cf *CombatFeedback) OnAttackHit(damage int, targetPos physics.Vec2) {
	// Spawn damage number
	cf.DamageNumbers[len(cf.DamageNumbers)] = &DamageNumber{
		Value:     damage,
		Position:  targetPos,
		CreatedAt: time.Now(),
		Duration:  1.0,
	}

	// Spawn particle effect
	cf.EffectParticles[len(cf.EffectParticles)] = &ParticleEffect{
		Position:  targetPos,
		Type:      "blood",
		Duration:  0.5,
		CreatedAt: time.Now(),
	}
}

func (cf *CombatFeedback) Render(renderer interface{}) {
	// Render damage numbers
	for _, dmg := range cf.DamageNumbers {
		// Draw number at position with fade
		opacity := 1.0 - (time.Since(dmg.CreatedAt).Seconds() / dmg.Duration)
		if opacity > 0 {
			// renderDamageNumber(renderer, dmg.Value, dmg.Position, opacity)
		}
	}

	// Render attack indicators
	for _, _ = range cf.AttackIndicators {
		// Draw visual telegraph above mob
		// renderAttackTelegraph(renderer, indicator)
	}
}
