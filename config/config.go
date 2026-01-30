package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env                  string   `json:"env"`
	Port                 string   `json:"port"`
	JWTSecret            string   `json:"jwt_secret"`
	JWTTokenDurationMins int      `json:"jwt_token_duration_minutes"`
	DBPaths              []string `json:"db_paths"`
	RateLimitReq         int      `json:"rate_limit_req"` // Requests per second
	RateLimitBur         int      `json:"rate_limit_bur"` // Burst size
	LogFile              string   `json:"log_file"`
	LogMaxSize           int      `json:"log_max_size_mb"`
	LogMaxBackups        int      `json:"log_max_backups"`
	LogMaxAge            int      `json:"log_max_age_days"`
	LogCompress          bool     `json:"log_compress"`
	MasterKey            string   `json:"master_key"`
	LogLevel             string   `json:"log_level"`
	UserQuota            int64    `json:"user_quota"`
}

var _cfg *Config

func init() {
	// 1. Load Configuration
	cfg, err := loadConfig()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}
	_cfg = cfg
}

// loadConfig loads the configuration from config.json and environment variables
func loadConfig() (*Config, error) {
	// Load .env first (contain override or sensitive defaults)
	_ = godotenv.Load()

	// Default Config
	cfg := &Config{
		Port:                 "8080",
		JWTSecret:            "default-secret-do-not-use-in-prod",
		JWTTokenDurationMins: 60,
		RateLimitReq:         5,
		RateLimitBur:         10,
		DBPaths:              []string{"data/shard1.db", "data/shard2.db", "data/shard3.db"},
		LogFile:              "logs/app.log",
		LogMaxSize:           10,
		LogMaxBackups:        5,
		LogMaxAge:            30,
		LogCompress:          true,
		MasterKey:            "super-secret-master-key-32-chars-",
		LogLevel:             "info",
		UserQuota:            1048576, // Default 1MB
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
	if masterKey := os.Getenv("MASTER_KEY"); masterKey != "" {
		cfg.MasterKey = masterKey
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.LogLevel = logLevel
	}
	if quota := os.Getenv("USER_QUOTA"); quota != "" {
		if val, err := strconv.ParseInt(quota, 10, 64); err == nil {
			cfg.UserQuota = val
		}
	}
	if req := os.Getenv("JWT_TOKEN_DURATION_MINUTES"); req != "" {
		if val, err := strconv.Atoi(req); err == nil {
			cfg.JWTTokenDurationMins = val
		}
	}
	if req := os.Getenv("RATE_LIMIT_REQ"); req != "" {
		if val, err := strconv.Atoi(req); err == nil {
			cfg.RateLimitReq = val
		}
	}
	if req := os.Getenv("RATE_LIMIT_BUR"); req != "" {
		if val, err := strconv.Atoi(req); err == nil {
			cfg.RateLimitBur = val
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

func GetConfig() Config {
	return *_cfg
}
