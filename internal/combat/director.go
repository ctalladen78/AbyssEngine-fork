package combat

import (
	"time"
)

// Combat Director manages coordinated attacks
type CombatDirector struct {
	// Token system
	MaxAttackTokens int
	AvailableTokens int
	TokenHolders    map[int]bool // mobID -> has token
	TokenRequests   map[int]bool // mobID -> requested token

	// Attack tracking
	ActiveAttacksByMob map[int]time.Time // mobID -> when attack started
	AttackCooldowns    map[int]time.Time // mobID -> when can attack again

	// Difficulty scaling
	MaxSimultaneousAttacks int
	TokenRefreshRate       float64 // Tokens per second
	LastTokenRefresh       time.Time

	// Statistics
	AttackCount    int
	LastAttackTime time.Time
	AttackInterval float64 // Ideal spacing between attacks
}

func NewCombatDirector(maxTokens int) *CombatDirector {
	return &CombatDirector{
		MaxAttackTokens:        maxTokens,
		AvailableTokens:        maxTokens,
		TokenHolders:           make(map[int]bool),
		TokenRequests:          make(map[int]bool),
		ActiveAttacksByMob:     make(map[int]time.Time),
		AttackCooldowns:        make(map[int]time.Time),
		MaxSimultaneousAttacks: maxTokens,
		TokenRefreshRate:       2.0, // 2 tokens per second
		LastTokenRefresh:       time.Now(),
		AttackInterval:         0.3, // 300ms between attacks
	}
}

// Request an attack token
func (cd *CombatDirector) RequestToken(mobID int) bool {
	if cd.TokenHolders[mobID] {
		return true // Already has token
	}

	if cd.AvailableTokens > 0 {
		cd.AvailableTokens--
		cd.TokenHolders[mobID] = true
		cd.TokenRequests[mobID] = false
		return true
	}

	// Queue request
	cd.TokenRequests[mobID] = true
	return false
}

// Release an attack token
func (cd *CombatDirector) ReleaseToken(mobID int) {
	if cd.TokenHolders[mobID] {
		delete(cd.TokenHolders, mobID)
		cd.AvailableTokens++
	}
}

// Check if mob can attack right now
func (cd *CombatDirector) CanAttack(mobID int, teamID int) bool {
	// Has token
	if !cd.TokenHolders[mobID] {
		return false
	}

	// Check cooldown
	if cooldown, exists := cd.AttackCooldowns[mobID]; exists {
		if time.Since(cooldown) < time.Duration(1000/cd.TokenRefreshRate)*time.Millisecond {
			return false
		}
	}

	// Check global attack rhythm (spread out attacks)
	if time.Since(cd.LastAttackTime) < time.Duration(cd.AttackInterval*1000)*time.Millisecond {
		// Only allow if we have spare tokens
		if countActiveAttacks(cd.ActiveAttacksByMob) >= cd.MaxSimultaneousAttacks {
			return false
		}
	}

	return true
}

// Register a hit occurred
func (cd *CombatDirector) RegisterHit(mobID int) {
	now := time.Now()
	cd.ActiveAttacksByMob[mobID] = now
	cd.LastAttackTime = now
	cd.AttackCount++
	cd.AttackCooldowns[mobID] = now
	cd.ReleaseToken(mobID)
}

// Update director state (refresh tokens, handle expired attacks)
func (cd *CombatDirector) Update(deltaTime float64) {
	now := time.Now()
	timeSinceRefresh := now.Sub(cd.LastTokenRefresh).Seconds()

	// Refresh tokens over time
	if timeSinceRefresh >= 1.0/cd.TokenRefreshRate {
		tokensToAdd := int(timeSinceRefresh * cd.TokenRefreshRate)
		cd.AvailableTokens = min(cd.AvailableTokens+tokensToAdd, cd.MaxAttackTokens)
		cd.LastTokenRefresh = now
	}

	// Clean up old attack data
	attackTimeout := 1.0 * time.Second
	for mobID, attackTime := range cd.ActiveAttacksByMob {
		if now.Sub(attackTime) > attackTimeout {
			delete(cd.ActiveAttacksByMob, mobID)
		}
	}

	// Handle queued requests
	for mobID, requested := range cd.TokenRequests {
		if requested && cd.AvailableTokens > 0 {
			cd.RequestToken(mobID)
		}
	}
}

// Get current statistics
func (cd *CombatDirector) GetStatus() DirectorStatus {
	return DirectorStatus{
		AvailableTokens: cd.AvailableTokens,
		ActiveAttacks:   countActiveAttacks(cd.ActiveAttacksByMob),
		MaxSimultaneous: cd.MaxSimultaneousAttacks,
		TotalAttacks:    cd.AttackCount,
		TokenHolders:    len(cd.TokenHolders),
	}
}

type DirectorStatus struct {
	AvailableTokens int
	ActiveAttacks   int
	MaxSimultaneous int
	TotalAttacks    int
	TokenHolders    int
}

func countActiveAttacks(attacks map[int]time.Time) int {
	return len(attacks)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
