package config

import (
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/pelletier/go-toml/v2"
)

// Config holds the application configuration
type Config struct {
	BotToken                  string  `toml:"bot_token"`
	AllowedUserIDs            []int64 `toml:"allowed_user_ids"`
	DataFile                  string  `toml:"data_file"`
	DefaultWakeTimeoutSec     int     `toml:"default_wake_timeout_seconds"`
	PingIntervalSeconds       int     `toml:"ping_interval_seconds"`
	MaxPingAttempts           int     `toml:"max_ping_attempts"`
	BackgroundPingIntervalSec int     `toml:"background_ping_interval_seconds"`
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		DataFile:                  "/etc/wol-bot/devices.json",
		DefaultWakeTimeoutSec:     30,
		PingIntervalSeconds:       5,
		MaxPingAttempts:           5,
		BackgroundPingIntervalSec: 300, // 5 minutes
	}
}

// Load loads configuration from the specified file path
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	// Read the config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("ERROR: Configuration file not found at %s", configPath)
			return nil, fmt.Errorf("configuration file not found at %s", configPath)
		}
		log.Printf("ERROR: Failed to read config file %s: %v", configPath, err)
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse TOML
	if err := toml.Unmarshal(data, cfg); err != nil {
		log.Printf("ERROR: Failed to parse config file %s: %v", configPath, err)
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Printf("ERROR: Configuration validation failed: %v", err)
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	log.Printf("INFO: Configuration validated successfully")

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.BotToken == "" {
		return fmt.Errorf("bot_token is required")
	}

	if len(c.AllowedUserIDs) == 0 {
		return fmt.Errorf("at least one allowed_user_id is required")
	}

	if c.DataFile == "" {
		return fmt.Errorf("data_file cannot be empty")
	}

	if c.DefaultWakeTimeoutSec < 0 {
		return fmt.Errorf("default_wake_timeout_seconds must be non-negative")
	}

	if c.PingIntervalSeconds < 1 {
		return fmt.Errorf("ping_interval_seconds must be at least 1")
	}

	if c.MaxPingAttempts < 1 {
		return fmt.Errorf("max_ping_attempts must be at least 1")
	}

	if c.BackgroundPingIntervalSec < 1 {
		return fmt.Errorf("background_ping_interval_seconds must be at least 1")
	}

	return nil
}

// IsUserAllowed checks if a user ID is in the allowed list
func (c *Config) IsUserAllowed(userID int64) bool {
	return slices.Contains(c.AllowedUserIDs, userID)
}
