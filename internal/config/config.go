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
        
        // Authentication configuration
        JWTSecret           string        `yaml:"jwt_secret"`
        AccessTokenTTL      time.Duration `yaml:"access_token_ttl"`
        RefreshTokenTTL     time.Duration `yaml:"refresh_token_ttl"`
        AuthRequired        bool          `yaml:"auth_required"`
        DefaultAdminEmail   string        `yaml:"default_admin_email"`
        DefaultAdminPass    string        `yaml:"default_admin_password"`
        
        // Rate limiting configuration
        RateLimitEnabled    bool          `yaml:"rate_limit_enabled"`
        GlobalRequestsPerMin int          `yaml:"global_requests_per_min"`
        GlobalBurstSize     int           `yaml:"global_burst_size"`
        UserRequestsPerMin  int           `yaml:"user_requests_per_min"`
        UserBurstSize       int           `yaml:"user_burst_size"`
        IPRequestsPerMin    int           `yaml:"ip_requests_per_min"`
        IPBurstSize         int           `yaml:"ip_burst_size"`
        RateLimitWindow     time.Duration `yaml:"rate_limit_window"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
        // Default configuration
        cfg := &Config{
                Port:         5000,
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
                
                // Authentication defaults
                JWTSecret:         "your-secret-key-change-in-production",
                AccessTokenTTL:    15 * time.Minute,
                RefreshTokenTTL:   24 * time.Hour * 7, // 7 days
                AuthRequired:      false, // Allow unauthenticated access for MVP
                DefaultAdminEmail: "admin@coopres.local",
                DefaultAdminPass:  "admin123",
                
                // Rate limiting defaults
                RateLimitEnabled:     true,
                GlobalRequestsPerMin: 1000,
                GlobalBurstSize:      100,
                UserRequestsPerMin:   100,
                UserBurstSize:        20,
                IPRequestsPerMin:     60,
                IPBurstSize:          10,
                RateLimitWindow:      1 * time.Minute,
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
        
        // Authentication configuration
        if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
                cfg.JWTSecret = jwtSecret
        }
        
        if accessTTL := os.Getenv("ACCESS_TOKEN_TTL"); accessTTL != "" {
                if duration, err := time.ParseDuration(accessTTL); err == nil {
                        cfg.AccessTokenTTL = duration
                }
        }
        
        if refreshTTL := os.Getenv("REFRESH_TOKEN_TTL"); refreshTTL != "" {
                if duration, err := time.ParseDuration(refreshTTL); err == nil {
                        cfg.RefreshTokenTTL = duration
                }
        }
        
        if authRequired := os.Getenv("AUTH_REQUIRED"); authRequired != "" {
                if required, err := strconv.ParseBool(authRequired); err == nil {
                        cfg.AuthRequired = required
                }
        }
        
        if adminEmail := os.Getenv("DEFAULT_ADMIN_EMAIL"); adminEmail != "" {
                cfg.DefaultAdminEmail = adminEmail
        }
        
        if adminPass := os.Getenv("DEFAULT_ADMIN_PASSWORD"); adminPass != "" {
                cfg.DefaultAdminPass = adminPass
        }
        
        // Rate limiting configuration
        if rateLimitEnabled := os.Getenv("RATE_LIMIT_ENABLED"); rateLimitEnabled != "" {
                if enabled, err := strconv.ParseBool(rateLimitEnabled); err == nil {
                        cfg.RateLimitEnabled = enabled
                }
        }
        
        if globalRequests := os.Getenv("GLOBAL_REQUESTS_PER_MIN"); globalRequests != "" {
                if requests, err := strconv.Atoi(globalRequests); err == nil {
                        cfg.GlobalRequestsPerMin = requests
                }
        }
        
        if userRequests := os.Getenv("USER_REQUESTS_PER_MIN"); userRequests != "" {
                if requests, err := strconv.Atoi(userRequests); err == nil {
                        cfg.UserRequestsPerMin = requests
                }
        }
        
        if ipRequests := os.Getenv("IP_REQUESTS_PER_MIN"); ipRequests != "" {
                if requests, err := strconv.Atoi(ipRequests); err == nil {
                        cfg.IPRequestsPerMin = requests
                }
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
