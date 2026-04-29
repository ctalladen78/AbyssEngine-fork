package entities

import "github.com/OpenDiablo2/AbyssEngine/internal/physics"

// Character represents an entity in the game world
type Character struct {
	ID           int
	IsPlayer     bool
	Health       Health
	Stats        Stats
	Transform    Transform
	Velocity     Velocity
	Collider     Collider
	CombatState  CombatState
}

// Health represents the health of a character
type Health struct {
	Current int
	Max     int
}

func (h *Health) IsAlive() bool {
	return h.Current > 0
}

func (h *Health) TakeDamage(damage int) {
	h.Current -= damage
	if h.Current < 0 {
		h.Current = 0
	}
}

// Stats represents character statistics
type Stats struct {
	AttackPower   int
	MovementSpeed float64
}

// Transform represents character position and rotation
type Transform struct {
	Position physics.Vec2
}

// Velocity represents character movement speed and direction
type Velocity struct {
	Linear physics.Vec2
}

// Collider represents character collision box
type Collider struct {
	Radius float64
}

// CombatState represents the current combat status
type CombatState struct {
	// Add fields as needed by the engine
}
