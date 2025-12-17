package security

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type SecurityConfig struct {
	RateLimiting RateLimitingConfig `json:"rate_limiting"`
	HTTPS        HTTPSConfig        `json:"https"`
	Sessions     SessionConfig      `json:"sessions"`
	DDoS         DDoSConfig         `json:"ddos"`
}

type RateLimitingConfig struct {
	Enabled bool `json:"enabled"`

	IPLimits IPLimitsConfig `json:"ip_limits"`

	UserLimits UserLimitsConfig `json:"user_limits"`

	LoginLimits LoginLimitsConfig `json:"login_limits"`

	Cleanup CleanupConfig `json:"cleanup"`
}

type IPLimitsConfig struct {
	RequestsPerMinute int           `json:"requests_per_minute"`
	RequestsPerHour   int           `json:"requests_per_hour"`
	BlockDuration     time.Duration `json:"block_duration"`
	BurstSize         int           `json:"burst_size"`
}

type UserLimitsConfig struct {
	RequestsPerMinute int           `json:"requests_per_minute"`
	RequestsPerHour   int           `json:"requests_per_hour"`
	BlockDuration     time.Duration `json:"block_duration"`
	BurstSize         int           `json:"burst_size"`
}

type LoginLimitsConfig struct {
	AttemptsPerMinute int           `json:"attempts_per_minute"`
	AttemptsPerHour   int           `json:"attempts_per_hour"`
	BlockDuration     time.Duration `json:"block_duration"`
	MaxFailedAttempts int           `json:"max_failed_attempts"`
}

type CleanupConfig struct {
	Interval   time.Duration `json:"interval"`
	MaxAge     time.Duration `json:"max_age"`
	MaxEntries int           `json:"max_entries"`
	Enabled    bool          `json:"enabled"`
}

type HTTPSConfig struct {
	Enabled               bool   `json:"enabled"`
	RedirectHTTP          bool   `json:"redirect_http"`
	HSTSMaxAge            int    `json:"hsts_max_age"`
	HSTSIncludeSubDomains bool   `json:"hsts_include_subdomains"`
	HSTSPreload           bool   `json:"hsts_preload"`
	CertificatePath       string `json:"certificate_path"`
	PrivateKeyPath        string `json:"private_key_path"`
}

type SessionConfig struct {
	SecureOnly         bool          `json:"secure_only"`
	HTTPOnly           bool          `json:"http_only"`
	SameSite           string        `json:"same_site"`
	MaxAge             time.Duration `json:"max_age"`
	CleanupInterval    time.Duration `json:"cleanup_interval"`
	MaxSessionsPerUser int           `json:"max_sessions_per_user"`
}

type DDoSConfig struct {
	Enabled           bool  `json:"enabled"`
	MaxRequestSize    int64 `json:"max_request_size"`
	MaxQueryParams    int   `json:"max_query_params"`
	MaxHeaders        int   `json:"max_headers"`
	BlockSuspiciousUA bool  `json:"block_suspicious_ua"`
	BlockEmptyUA      bool  `json:"block_empty_ua"`
}

func DefaultSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		RateLimiting: RateLimitingConfig{
			Enabled: true,
			IPLimits: IPLimitsConfig{
				RequestsPerMinute: 60,
				RequestsPerHour:   1000,
				BlockDuration:     5 * time.Minute,
				BurstSize:         10,
			},
			UserLimits: UserLimitsConfig{
				RequestsPerMinute: 30,
				RequestsPerHour:   500,
				BlockDuration:     10 * time.Minute,
				BurstSize:         5,
			},
			LoginLimits: LoginLimitsConfig{
				AttemptsPerMinute: 5,
				AttemptsPerHour:   20,
				BlockDuration:     15 * time.Minute,
				MaxFailedAttempts: 3,
			},
			Cleanup: CleanupConfig{
				Interval:   5 * time.Minute,
				MaxAge:     1 * time.Hour,
				MaxEntries: 10000,
				Enabled:    true,
			},
		},
		HTTPS: HTTPSConfig{
			Enabled:               true,
			RedirectHTTP:          true,
			HSTSMaxAge:            31536000,
			HSTSIncludeSubDomains: true,
			HSTSPreload:           true,
			CertificatePath:       "ssl/cert.pem",
			PrivateKeyPath:        "ssl/key.pem",
		},
		Sessions: SessionConfig{
			SecureOnly:         true,
			HTTPOnly:           true,
			SameSite:           "Strict",
			MaxAge:             24 * time.Hour,
			CleanupInterval:    1 * time.Hour,
			MaxSessionsPerUser: 5,
		},
		DDoS: DDoSConfig{
			Enabled:           true,
			MaxRequestSize:    10 * 1024 * 1024,
			MaxQueryParams:    50,
			MaxHeaders:        20,
			BlockSuspiciousUA: true,
			BlockEmptyUA:      true,
		},
	}
}

func ProductionSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		RateLimiting: RateLimitingConfig{
			Enabled: true,
			IPLimits: IPLimitsConfig{
				RequestsPerMinute: 30,
				RequestsPerHour:   500,
				BlockDuration:     10 * time.Minute,
				BurstSize:         5,
			},
			UserLimits: UserLimitsConfig{
				RequestsPerMinute: 20,
				RequestsPerHour:   300,
				BlockDuration:     15 * time.Minute,
				BurstSize:         3,
			},
			LoginLimits: LoginLimitsConfig{
				AttemptsPerMinute: 3,
				AttemptsPerHour:   10,
				BlockDuration:     30 * time.Minute,
				MaxFailedAttempts: 2,
			},
			Cleanup: CleanupConfig{
				Interval:   2 * time.Minute,
				MaxAge:     30 * time.Minute,
				MaxEntries: 5000,
				Enabled:    true,
			},
		},
		HTTPS: HTTPSConfig{
			Enabled:               true,
			RedirectHTTP:          true,
			HSTSMaxAge:            31536000,
			HSTSIncludeSubDomains: true,
			HSTSPreload:           true,
			CertificatePath:       "/etc/nginx/ssl/cert.pem",
			PrivateKeyPath:        "/etc/nginx/ssl/key.pem",
		},
		Sessions: SessionConfig{
			SecureOnly:         true,
			HTTPOnly:           true,
			SameSite:           "Strict",
			MaxAge:             12 * time.Hour,
			CleanupInterval:    30 * time.Minute,
			MaxSessionsPerUser: 3,
		},
		DDoS: DDoSConfig{
			Enabled:           true,
			MaxRequestSize:    5 * 1024 * 1024,
			MaxQueryParams:    30,
			MaxHeaders:        15,
			BlockSuspiciousUA: true,
			BlockEmptyUA:      true,
		},
	}
}

func LoadSecurityConfig(filename string) (*SecurityConfig, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return DefaultSecurityConfig(), nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var config SecurityConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %v", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %v", err)
	}

	return &config, nil
}

func SaveSecurityConfig(config *SecurityConfig, filename string) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %v", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}

	return nil
}

func (c *SecurityConfig) Validate() error {
	if c.RateLimiting.Enabled {
		if c.RateLimiting.IPLimits.RequestsPerMinute <= 0 {
			return fmt.Errorf("IP requests per minute must be positive")
		}
		if c.RateLimiting.UserLimits.RequestsPerMinute <= 0 {
			return fmt.Errorf("user requests per minute must be positive")
		}
		if c.RateLimiting.LoginLimits.AttemptsPerMinute <= 0 {
			return fmt.Errorf("login attempts per minute must be positive")
		}
	}

	if c.HTTPS.Enabled {
		if c.HTTPS.CertificatePath == "" {
			return fmt.Errorf("HTTPS certificate path is required")
		}
		if c.HTTPS.PrivateKeyPath == "" {
			return fmt.Errorf("HTTPS private key path is required")
		}
	}

	if c.Sessions.MaxAge <= 0 {
		return fmt.Errorf("session max age must be positive")
	}
	if c.Sessions.MaxSessionsPerUser <= 0 {
		return fmt.Errorf("max sessions per user must be positive")
	}

	if c.DDoS.Enabled {
		if c.DDoS.MaxRequestSize <= 0 {
			return fmt.Errorf("max request size must be positive")
		}
		if c.DDoS.MaxQueryParams <= 0 {
			return fmt.Errorf("max query params must be positive")
		}
	}

	return nil
}

func GetEnvironmentConfig(env string) *SecurityConfig {
	switch env {
	case "production":
		return ProductionSecurityConfig()
	case "development":
		return DefaultSecurityConfig()
	default:
		return DefaultSecurityConfig()
	}
}

func (c *SecurityConfig) UpdateRateLimitingConfig(newConfig RateLimitingConfig) error {
	if newConfig.IPLimits.RequestsPerMinute <= 0 {
		return fmt.Errorf("IP requests per minute must be positive")
	}
	if newConfig.UserLimits.RequestsPerMinute <= 0 {
		return fmt.Errorf("user requests per minute must be positive")
	}
	if newConfig.LoginLimits.AttemptsPerMinute <= 0 {
		return fmt.Errorf("login attempts per minute must be positive")
	}

	c.RateLimiting = newConfig

	return nil
}

func (c *SecurityConfig) GetRateLimitStatus() map[string]interface{} {
	return map[string]interface{}{
		"enabled": c.RateLimiting.Enabled,
		"ip_limits": map[string]interface{}{
			"requests_per_minute": c.RateLimiting.IPLimits.RequestsPerMinute,
			"requests_per_hour":   c.RateLimiting.IPLimits.RequestsPerHour,
			"block_duration":      c.RateLimiting.IPLimits.BlockDuration.String(),
		},
		"user_limits": map[string]interface{}{
			"requests_per_minute": c.RateLimiting.UserLimits.RequestsPerMinute,
			"requests_per_hour":   c.RateLimiting.UserLimits.RequestsPerHour,
			"block_duration":      c.RateLimiting.UserLimits.BlockDuration.String(),
		},
		"login_limits": map[string]interface{}{
			"attempts_per_minute": c.RateLimiting.LoginLimits.AttemptsPerMinute,
			"attempts_per_hour":   c.RateLimiting.LoginLimits.AttemptsPerHour,
			"block_duration":      c.RateLimiting.LoginLimits.BlockDuration.String(),
		},
	}
}
