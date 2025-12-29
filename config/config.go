package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string   `json:"port"`
	JWTSecret    string   `json:"jwt_secret"`
	DBPaths      []string `json:"db_paths"`
	RateLimitReq int      `json:"rate_limit_req"` // Requests per second
	RateLimitBur int      `json:"rate_limit_bur"` // Burst size
}

func LoadConfig() (*Config, error) {
	// Load .env first (contain override or sensitive defaults)
	_ = godotenv.Load()

	// Default Config
	cfg := &Config{
		Port:         "8080",
		JWTSecret:    "default-secret-do-not-use-in-prod",
		RateLimitReq: 10,
		RateLimitBur: 20,
		DBPaths:      []string{"data/shard1.db", "data/shard2.db", "data/shard3.db"},
	}

	// Try to read config.json
	file, err := os.Open("config.json")
	if err == nil {
		defer file.Close()
		decoder := json.NewDecoder(file)
		if err := decoder.Decode(cfg); err != nil {
			return nil, fmt.Errorf("failed to decode config.json: %w", err)
		}
	}

	// Override specific fields with ENV variables if present
	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		cfg.JWTSecret = secret
	}
	if req := os.Getenv("RATE_LIMIT_REQ"); req != "" {
		if val, err := strconv.Atoi(req); err == nil {
			cfg.RateLimitReq = val
		}
	}

	// Ensure data directory exists for DBPaths
	for _, path := range cfg.DBPaths {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory for db %s: %w", path, err)
		}
	}

	return cfg, nil
}
