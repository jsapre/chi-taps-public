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
	LogLevel             string   `json:"log_level"`
	MasterKey            string   `json:"master_key"` // 32 chars
	UserQuota            int64    `json:"user_quota"`

	// AWS Configuration
	AWSRegion            string `json:"aws_region"`
	AWSAccessKeyID       string `json:"aws_access_key_id"`
	AWSSecretAccessKey   string `json:"aws_secret_access_key"`
	DynamoDBTableUsers   string `json:"dynamodb_table_users"`
	DynamoDBTableFolders string `json:"dynamodb_table_folders"`
	DynamoDBTableNotes   string `json:"dynamodb_table_notes"`
	S3BucketName         string `json:"s3_bucket_name"`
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
	cfg := &Config{}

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

	// AWS overrides
	if val := os.Getenv("AWS_REGION"); val != "" {
		cfg.AWSRegion = val
	}
	if val := os.Getenv("AWS_ACCESS_KEY_ID"); val != "" {
		cfg.AWSAccessKeyID = val
	}
	if val := os.Getenv("AWS_SECRET_ACCESS_KEY"); val != "" {
		cfg.AWSSecretAccessKey = val
	}
	if val := os.Getenv("DYNAMODB_TABLE_USERS"); val != "" {
		cfg.DynamoDBTableUsers = val
	}
	if val := os.Getenv("DYNAMODB_TABLE_FOLDERS"); val != "" {
		cfg.DynamoDBTableFolders = val
	}
	if val := os.Getenv("DYNAMODB_TABLE_NOTES"); val != "" {
		cfg.DynamoDBTableNotes = val
	}
	if val := os.Getenv("S3_BUCKET_NAME"); val != "" {
		cfg.S3BucketName = val
	}

	// Ensure data directory exists for DBPaths
	for _, path := range cfg.DBPaths {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory for db %s: %w", path, err)
		}
	}

	// Validate config
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func GetConfig() Config {
	return *_cfg
}

func (c *Config) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("env: PORT is required")
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("env: JWT_SECRET is required")
	}
	if c.MasterKey == "" {
		return fmt.Errorf("env: MASTER_KEY is required")
	}
	if c.UserQuota == 0 {
		return fmt.Errorf("env: USER_QUOTA is required")
	}
	if c.JWTTokenDurationMins == 0 {
		return fmt.Errorf("env: JWT_TOKEN_DURATION_MINUTES is required")
	}
	if c.RateLimitReq == 0 {
		return fmt.Errorf("env: RATE_LIMIT_REQ is required")
	}
	if c.RateLimitBur == 0 {
		return fmt.Errorf("env: RATE_LIMIT_BUR is required")
	}
	if c.LogFile == "" {
		return fmt.Errorf("config: log_file is required")
	}
	if c.LogMaxSize == 0 {
		return fmt.Errorf("config: log_max_size_mb is required")
	}
	if c.LogMaxBackups == 0 {
		return fmt.Errorf("config: log_max_backups is required")
	}
	if c.LogMaxAge == 0 {
		return fmt.Errorf("config: log_max_age_days is required")
	}
	if c.LogLevel == "" {
		return fmt.Errorf("config: log_level is required")
	}
	if len(c.DBPaths) == 0 && c.DynamoDBTableUsers == "" {
		return fmt.Errorf("config: db_paths or DynamoDB configuration is required")
	}

	// Validate AWS config if any DynamoDB table is set
	if c.DynamoDBTableUsers != "" {
		if c.AWSRegion == "" {
			return fmt.Errorf("config: AWS_REGION is required for DynamoDB")
		}
		if c.DynamoDBTableFolders == "" || c.DynamoDBTableNotes == "" {
			return fmt.Errorf("config: All DynamoDB tables (users, folders, notes) must be configured")
		}
		if c.S3BucketName == "" {
			return fmt.Errorf("config: S3_BUCKET_NAME is required")
		}
	}

	return nil
}
