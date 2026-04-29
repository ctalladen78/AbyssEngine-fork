package combat

import (
	"math"

	"github.com/OpenDiablo2/AbyssEngine/internal/physics"
)

// TacticalPositioner helps mobs maintain tactical formations
type TacticalPositioner struct {
	FormationType   FormationType
	SpacingDistance float64
	FormationCenter physics.Vec2
}

type FormationType int

const (
	FormationAggressive FormationType = iota
	FormationDefensive
	FormationCircular
	FormationLineAttack
)

// GetIdealPosition calculates ideal position for mob in formation
func (tp *TacticalPositioner) GetIdealPosition(
	mobIndex int,
	totalMobs int,
	targetPos physics.Vec2,
) physics.Vec2 {
	switch tp.FormationType {
	case FormationAggressive:
		return tp.aggressiveFormation(mobIndex, totalMobs, targetPos)
	case FormationDefensive:
		return tp.defensiveFormation(mobIndex, totalMobs, targetPos)
	case FormationCircular:
		return tp.circularFormation(mobIndex, totalMobs, targetPos)
	case FormationLineAttack:
		return tp.lineFormation(mobIndex, totalMobs, targetPos)
	default:
		return targetPos
	}
}

// aggressiveFormation - All attack from front - chaotic but aggressive
func (tp *TacticalPositioner) aggressiveFormation(
	index int,
	total int,
	target physics.Vec2,
) physics.Vec2 {
	// Spread in front of target
	spread := float64(total) * tp.SpacingDistance / 2.0
	offsetX := (float64(index) - float64(total)/2.0) * tp.SpacingDistance

	return physics.Vec2{
		X: target.X + offsetX - spread,
		Y: target.Y - 60.0,
	}
}

// defensiveFormation - Defensive arc - spread out, harder to hit group
func (tp *TacticalPositioner) defensiveFormation(
	index int,
	total int,
	target physics.Vec2,
) physics.Vec2 {
	angle := float64(index) * (2.0 * math.Pi / float64(total))
	distance := 100.0

	return physics.Vec2{
		X: target.X + math.Cos(angle)*distance,
		Y: target.Y + math.Sin(angle)*distance,
	}
}

// circularFormation - Circle around target
func (tp *TacticalPositioner) circularFormation(
	index int,
	total int,
	target physics.Vec2,
) physics.Vec2 {
	angle := float64(index) * (2.0 * math.Pi / float64(total))
	distance := 120.0

	return physics.Vec2{
		X: target.X + math.Cos(angle)*distance,
		Y: target.Y + math.Sin(angle)*distance,
	}
}

// lineFormation - Line up for coordinated charge
func (tp *TacticalPositioner) lineFormation(
	index int,
	total int,
	target physics.Vec2,
) physics.Vec2 {
	offset := float64(index-total/2) * tp.SpacingDistance

	return physics.Vec2{
		X: target.X + offset,
		Y: target.Y - 150.0,
	}
}

// DistanceToIdeal calculates distance to ideal position
func (tp *TacticalPositioner) DistanceToIdeal(
	currentPos physics.Vec2,
	idealPos physics.Vec2,
) float64 {
	return physics.Distance(currentPos, idealPos)
}
