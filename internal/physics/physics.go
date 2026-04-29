package physics

import "math"

// Vec2 represents a 2D vector
type Vec2 struct {
	X, Y float64
}

// Distance calculates the Euclidean distance between two vectors
func Distance(v1, v2 Vec2) float64 {
	dx := v1.X - v2.X
	dy := v1.Y - v2.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// PhysicsSystem handles movement physics
type PhysicsSystem struct{}

func NewPhysicsSystem() *PhysicsSystem {
	return &PhysicsSystem{}
}

// In the provided code, PhysicsSystem.Update(char, deltaTime) was used.
// To avoid circular dependency (physics -> entities -> physics), we use an interface or pass properties.
// Given the provided code, it's easier to just pass what's needed or define an interface.

type Moveable interface {
    GetTransform() *Vec2
    GetVelocity() *Vec2
}

func (ps *PhysicsSystem) Update(pos *Vec2, vel *Vec2, deltaTime float64) {
	pos.X += vel.X * deltaTime
	pos.Y += vel.Y * deltaTime

    // Simple friction/damping
    vel.X *= math.Pow(0.9, deltaTime)
    vel.Y *= math.Pow(0.9, deltaTime)
}
