package security

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct {
	ipLimits map[string]*IPLimit
	ipMutex  sync.RWMutex

	userLimits map[string]*UserLimit
	userMutex  sync.RWMutex

	config *RateLimitConfig

	cleanupTicker *time.Ticker
	stopCleanup   chan bool
}

type IPLimit struct {
	Requests    int       `json:"requests"`
	WindowStart time.Time `json:"window_start"`
	Blocked     bool      `json:"blocked"`
	BlockUntil  time.Time `json:"block_until"`
}

type UserLimit struct {
	UserID      string    `json:"user_id"`
	Requests    int       `json:"requests"`
	WindowStart time.Time `json:"window_start"`
	Blocked     bool      `json:"blocked"`
	BlockUntil  time.Time `json:"block_until"`
}

type RateLimitConfig struct {
	IPRequestsPerMinute int           `json:"ip_requests_per_minute"`
	IPRequestsPerHour   int           `json:"ip_requests_per_hour"`
	IPBlockDuration     time.Duration `json:"ip_block_duration"`

	UserRequestsPerMinute int           `json:"user_requests_per_minute"`
	UserRequestsPerHour   int           `json:"user_requests_per_hour"`
	UserBlockDuration     time.Duration `json:"user_block_duration"`

	LoginAttemptsPerMinute int           `json:"login_attempts_per_minute"`
	LoginBlockDuration     time.Duration `json:"login_block_duration"`

	CleanupInterval time.Duration `json:"cleanup_interval"`
}

type RateLimitResult struct {
	Allowed    bool          `json:"allowed"`
	Reason     string        `json:"reason"`
	RetryAfter time.Duration `json:"retry_after"`
	Remaining  int           `json:"remaining"`
	ResetTime  time.Time     `json:"reset_time"`
}

func NewRateLimiter() *RateLimiter {
	config := &RateLimitConfig{
		IPRequestsPerMinute: 60,
		IPRequestsPerHour:   1000,
		IPBlockDuration:     5 * time.Minute,

		UserRequestsPerMinute: 30,
		UserRequestsPerHour:   500,
		UserBlockDuration:     10 * time.Minute,

		LoginAttemptsPerMinute: 5,
		LoginBlockDuration:     15 * time.Minute,

		CleanupInterval: 5 * time.Minute,
	}

	rl := &RateLimiter{
		ipLimits:   make(map[string]*IPLimit),
		userLimits: make(map[string]*UserLimit),
		config:     config,
	}

	rl.startCleanup()

	return rl
}

func NewProductionRateLimiter() *RateLimiter {
	config := &RateLimitConfig{
		IPRequestsPerMinute: 30,
		IPRequestsPerHour:   500,
		IPBlockDuration:     10 * time.Minute,

		UserRequestsPerMinute: 20,
		UserRequestsPerHour:   300,
		UserBlockDuration:     15 * time.Minute,

		LoginAttemptsPerMinute: 3,
		LoginBlockDuration:     30 * time.Minute,

		CleanupInterval: 2 * time.Minute,
	}

	rl := &RateLimiter{
		ipLimits:   make(map[string]*IPLimit),
		userLimits: make(map[string]*UserLimit),
		config:     config,
	}

	rl.startCleanup()

	return rl
}

func (rl *RateLimiter) CheckIPRateLimit(ip string) *RateLimitResult {
	rl.ipMutex.Lock()
	defer rl.ipMutex.Unlock()

	now := time.Now()

	limit, exists := rl.ipLimits[ip]
	if !exists {
		limit = &IPLimit{
			Requests:    1,
			WindowStart: now,
			Blocked:     false,
		}
		rl.ipLimits[ip] = limit
		return &RateLimitResult{
			Allowed:   true,
			Remaining: rl.config.IPRequestsPerMinute - 1,
			ResetTime: now.Add(time.Minute),
		}
	}

	if limit.Blocked && now.Before(limit.BlockUntil) {
		return &RateLimitResult{
			Allowed:    false,
			Reason:     "IP address is temporarily blocked",
			RetryAfter: time.Until(limit.BlockUntil),
		}
	}

	if now.Sub(limit.WindowStart) >= time.Minute {
		limit.Requests = 1
		limit.WindowStart = now
		limit.Blocked = false
	} else {
		limit.Requests++
	}

	if limit.Requests > rl.config.IPRequestsPerMinute {
		limit.Blocked = true
		limit.BlockUntil = now.Add(rl.config.IPBlockDuration)

		return &RateLimitResult{
			Allowed:    false,
			Reason:     "IP rate limit exceeded",
			RetryAfter: rl.config.IPBlockDuration,
		}
	}

	remaining := rl.config.IPRequestsPerMinute - limit.Requests
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: limit.WindowStart.Add(time.Minute),
	}
}

func (rl *RateLimiter) CheckUserRateLimit(userID string) *RateLimitResult {
	rl.userMutex.Lock()
	defer rl.userMutex.Unlock()

	now := time.Now()

	limit, exists := rl.userLimits[userID]
	if !exists {
		limit = &UserLimit{
			UserID:      userID,
			Requests:    1,
			WindowStart: now,
			Blocked:     false,
		}
		rl.userLimits[userID] = limit
		return &RateLimitResult{
			Allowed:   true,
			Remaining: rl.config.UserRequestsPerMinute - 1,
			ResetTime: now.Add(time.Minute),
		}
	}

	if limit.Blocked && now.Before(limit.BlockUntil) {
		return &RateLimitResult{
			Allowed:    false,
			Reason:     "User account is temporarily rate limited",
			RetryAfter: time.Until(limit.BlockUntil),
		}
	}

	if now.Sub(limit.WindowStart) >= time.Minute {
		limit.Requests = 1
		limit.WindowStart = now
		limit.Blocked = false
	} else {
		limit.Requests++
	}

	if limit.Requests > rl.config.UserRequestsPerMinute {
		limit.Blocked = true
		limit.BlockUntil = now.Add(rl.config.UserBlockDuration)

		return &RateLimitResult{
			Allowed:    false,
			Reason:     "User rate limit exceeded",
			RetryAfter: rl.config.UserBlockDuration,
		}
	}

	remaining := rl.config.UserRequestsPerMinute - limit.Requests
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: limit.WindowStart.Add(time.Minute),
	}
}

func (rl *RateLimiter) CheckLoginRateLimit(ip string, userID string) *RateLimitResult {
	ipResult := rl.CheckIPRateLimit(ip)
	if !ipResult.Allowed {
		return &RateLimitResult{
			Allowed:    false,
			Reason:     fmt.Sprintf("Login rate limit exceeded for IP: %s", ipResult.Reason),
			RetryAfter: ipResult.RetryAfter,
		}
	}

	if userID != "" {
		userResult := rl.CheckUserRateLimit(userID)
		if !userResult.Allowed {
			return &RateLimitResult{
				Allowed:    false,
				Reason:     fmt.Sprintf("Login rate limit exceeded for user: %s", userResult.Reason),
				RetryAfter: userResult.RetryAfter,
			}
		}
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: ipResult.Remaining,
		ResetTime: ipResult.ResetTime,
	}
}

func (rl *RateLimiter) GetIPRateLimitStatus(ip string) *RateLimitResult {
	rl.ipMutex.RLock()
	defer rl.ipMutex.RUnlock()

	limit, exists := rl.ipLimits[ip]
	if !exists {
		return &RateLimitResult{
			Allowed:   true,
			Remaining: rl.config.IPRequestsPerMinute,
			ResetTime: time.Now().Add(time.Minute),
		}
	}

	now := time.Now()

	if limit.Blocked && now.Before(limit.BlockUntil) {
		return &RateLimitResult{
			Allowed:    false,
			Reason:     "IP address is temporarily blocked",
			RetryAfter: time.Until(limit.BlockUntil),
		}
	}

	remaining := rl.config.IPRequestsPerMinute - limit.Requests
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: limit.WindowStart.Add(time.Minute),
	}
}

func (rl *RateLimiter) GetUserRateLimitStatus(userID string) *RateLimitResult {
	rl.userMutex.RLock()
	defer rl.userMutex.RUnlock()

	limit, exists := rl.userLimits[userID]
	if !exists {
		return &RateLimitResult{
			Allowed:   true,
			Remaining: rl.config.UserRequestsPerMinute,
			ResetTime: time.Now().Add(time.Minute),
		}
	}

	now := time.Now()

	if limit.Blocked && now.Before(limit.BlockUntil) {
		return &RateLimitResult{
			Allowed:    false,
			Reason:     "User account is temporarily rate limited",
			RetryAfter: time.Until(limit.BlockUntil),
		}
	}

	remaining := rl.config.UserRequestsPerMinute - limit.Requests
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: limit.WindowStart.Add(time.Minute),
	}
}

func (rl *RateLimiter) startCleanup() {
	rl.cleanupTicker = time.NewTicker(rl.config.CleanupInterval)
	rl.stopCleanup = make(chan bool)

	go func() {
		for {
			select {
			case <-rl.cleanupTicker.C:
				rl.cleanup()
			case <-rl.stopCleanup:
				rl.cleanupTicker.Stop()
				return
			}
		}
	}()
}

func (rl *RateLimiter) cleanup() {
	now := time.Now()
	cutoff := now.Add(-time.Hour)

	rl.ipMutex.Lock()
	for ip, limit := range rl.ipLimits {
		if limit.WindowStart.Before(cutoff) && !limit.Blocked {
			delete(rl.ipLimits, ip)
		}
	}
	rl.ipMutex.Unlock()

	rl.userMutex.Lock()
	for userID, limit := range rl.userLimits {
		if limit.WindowStart.Before(cutoff) && !limit.Blocked {
			delete(rl.userLimits, userID)
		}
	}
	rl.userMutex.Unlock()
}

func (rl *RateLimiter) Stop() {
	if rl.stopCleanup != nil {
		close(rl.stopCleanup)
	}
}

func (rl *RateLimiter) GetStats() map[string]interface{} {
	rl.ipMutex.RLock()
	ipCount := len(rl.ipLimits)
	rl.ipMutex.RUnlock()

	rl.userMutex.RLock()
	userCount := len(rl.userLimits)
	rl.userMutex.RUnlock()

	return map[string]interface{}{
		"active_ip_limits":   ipCount,
		"active_user_limits": userCount,
		"config":             rl.config,
	}
}
