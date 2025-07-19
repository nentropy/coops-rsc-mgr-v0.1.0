package config

import (
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v2"
)

// Config holds the application configuration
type Config struct {
	// Server configuration
	Port         int           `yaml:"port"`
	Environment  string        `yaml:"environment"`
	LogLevel     string        `yaml:"log_level"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
	
	// Application configuration
	Version string `yaml:"version"`
	
	// External services
	OpenAIKey string `yaml:"openai_key"`
	
	// Analysis configuration
	AnalysisEnabled  bool          `yaml:"analysis_enabled"`
	AnalysisInterval time.Duration `yaml:"analysis_interval"`
	
	// Metrics configuration
	MetricsEnabled bool   `yaml:"metrics_enabled"`
	MetricsPath    string `yaml:"metrics_path"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	// Default configuration
	cfg := &Config{
		Port:         8000,
		Environment:  "development",
		LogLevel:     "info",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
		Version:      "1.0.0",
		
		// Analysis defaults
		AnalysisEnabled:  true,
		AnalysisInterval: 1 * time.Hour,
		
		// Metrics defaults
		MetricsEnabled: true,
		MetricsPath:    "/metrics",
	}
	
	// Load from YAML file if exists
	if err := loadFromFile(cfg, "configs/config.yaml"); err != nil {
		// Not a fatal error if config file doesn't exist
	}
	
	// Load environment-specific config
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = cfg.Environment
	}
	
	envConfigFile := "configs/" + env + ".yaml"
	if err := loadFromFile(cfg, envConfigFile); err != nil {
		// Not a fatal error if env-specific config doesn't exist
	}
	
	// Override with environment variables
	loadFromEnv(cfg)
	
	return cfg, nil
}

// loadFromFile loads configuration from a YAML file
func loadFromFile(cfg *Config, filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	
	return yaml.Unmarshal(data, cfg)
}

// loadFromEnv loads configuration from environment variables
func loadFromEnv(cfg *Config) {
	// Server configuration
	if port := os.Getenv("PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}
	
	if env := os.Getenv("ENVIRONMENT"); env != "" {
		cfg.Environment = env
	}
	
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.LogLevel = logLevel
	}
	
	if version := os.Getenv("VERSION"); version != "" {
		cfg.Version = version
	}
	
	// External services
	if openaiKey := os.Getenv("OPENAI_API_KEY"); openaiKey != "" {
		cfg.OpenAIKey = openaiKey
	}
	
	// Analysis configuration
	if analysisEnabled := os.Getenv("ANALYSIS_ENABLED"); analysisEnabled != "" {
		if enabled, err := strconv.ParseBool(analysisEnabled); err == nil {
			cfg.AnalysisEnabled = enabled
		}
	}
	
	if analysisInterval := os.Getenv("ANALYSIS_INTERVAL"); analysisInterval != "" {
		if interval, err := time.ParseDuration(analysisInterval); err == nil {
			cfg.AnalysisInterval = interval
		}
	}
	
	// Metrics configuration
	if metricsEnabled := os.Getenv("METRICS_ENABLED"); metricsEnabled != "" {
		if enabled, err := strconv.ParseBool(metricsEnabled); err == nil {
			cfg.MetricsEnabled = enabled
		}
	}
	
	if metricsPath := os.Getenv("METRICS_PATH"); metricsPath != "" {
		cfg.MetricsPath = metricsPath
	}
}

// IsProduction returns true if running in production environment
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// IsDevelopment returns true if running in development environment
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsAnalysisEnabled returns true if analysis features are enabled
func (c *Config) IsAnalysisEnabled() bool {
	return c.AnalysisEnabled && c.OpenAIKey != ""
}
