package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/subosito/gotenv"
)

type (
	// Config -.
	Config struct {
		App
		Log
		Postgres
		Redis Redis
		HTTP
		JWT
	}

	// App -.
	App struct {
		Name    string `env-required:"true"   env:"APP_NAME"`
		Version string `env-required:"true" env:"APP_VERSION"`
		Mode    string `env-required:"true" env:"APP_MODE"`
	}

	// Log -.
	Log struct {
		Level string `env-required:"true" env:"LOG_LEVEL"`
	}

	// Postgres -.
	Postgres struct {
		Host     string `env-required:"true" env:"DB_HOST"`
		Port     string `env-required:"true" env:"DB_PORT"`
		User     string `env-required:"true" env:"DB_USER"`
		Password string `env-required:"true" env:"DB_PASSWORD"`
		Name     string `env-required:"true" env:"DB_NAME"`
		SSLMode  string `env:"DB_SSLMODE" env-default:"verify-full"`
		PoolMax  int    `env:"DB_POOL_MAX" env-default:"10"`
	}

	// Redis -.
	Redis struct {
		Enabled  bool   `env:"REDIS_ENABLED" env-default:"true"`
		Addr     string `env:"REDIS_ADDR"`
		Password string `env:"REDIS_PASSWORD"`
	}

	// HTTP -.
	HTTP struct {
		// Port -.
		Port string `env-required:"true" env:"API_PORT"`
		// Cors -.
		CORSEnabled          bool     `env:"CORS_ENABLED" env-default:"true"`
		CORSAllowOrigins     []string `env:"CORS_ALLOW_ORIGINS"`
		CORSAllowMethods     []string `env:"CORS_ALLOW_METHODS" env-default:"GET,POST,PUT,PATCH,DELETE,OPTIONS"`
		CORSAllowHeaders     []string `env:"CORS_ALLOW_HEADERS" env-default:"Content-Type,Authorization,X-CSRF-Token,X-Requested-With"`
		CORSExposeHeaders    []string `env:"CORS_EXPOSE_HEADERS" env-default:"Content-Length,X-CSRF-Token"`
		CORSAllowCredentials bool     `env:"CORS_ALLOW_CREDENTIALS" env-default:"false"`
		CORSMaxAge           int      `env:"CORS_MAX_AGE" env-default:"86400"` // 24 hours
		// Rate Limiting -.
		RateLimitEnabled  bool   `env:"RATE_LIMIT_ENABLED" env-default:"true"`
		RateLimitRequests int    `env:"RATE_LIMIT_REQUESTS" env-default:"100"`
		RateLimitPeriod   string `env:"RATE_LIMIT_PERIOD" env-default:"1m"`
		// CSRF -.
		CSRFEnabled        bool     `env:"CSRF_ENABLED" env-default:"false"`
		CSRFSecret         string   `env:"CSRF_SECRET" env-required:"true"`
		BodyLimit          int64    `env:"HTTP_BODY_LIMIT" env-default:"1048576"`
		CSRFTrustedOrigins []string `env:"CSRF_TRUSTED_ORIGINS"`
		CSRFSecure         bool     `env:"CSRF_SECURE" env-default:"true"`
	}

	// JWT -.
	JWT struct {
		SecretKey       string `env-required:"true" env:"JWT_SECRET"`
		Issuer          string `env:"JWT_ISSUER" env-default:"go-onion-boilerplate"`
		TokenExpiration int    `env:"JWT_TOKEN_EXPIRATION" env-default:"1"` // in hours
	}
)

// NewConfig returns app config.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	if root, err := findRoot(); err == nil {
		envPath := filepath.Join(root, ".env")
		_ = gotenv.Load(envPath)
	}

	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func findRoot() (string, error) {
	if _, file, _, ok := runtime.Caller(0); ok {
		if root, err := findRootFromDir(filepath.Dir(file)); err == nil {
			return root, nil
		}
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	return findRootFromDir(wd)
}

func findRootFromDir(startDir string) (string, error) {
	dir := startDir
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("project root not found (go.mod)")
		}
		dir = parent
	}
}

func (c Config) validate() error {
	if c.Redis.Enabled && strings.TrimSpace(c.Redis.Addr) == "" {
		return fmt.Errorf("REDIS_ADDR required when REDIS_ENABLED=true")
	}
	if c.RateLimitEnabled {
		period, err := time.ParseDuration(c.RateLimitPeriod)
		if err != nil || period <= 0 || c.RateLimitRequests <= 0 {
			return fmt.Errorf("invalid RATE_LIMIT_REQUESTS or RATE_LIMIT_PERIOD")
		}
	}

	for key, secret := range map[string]string{"JWT_SECRET": c.SecretKey, "CSRF_SECRET": c.CSRFSecret} {
		distinct := map[byte]bool{}
		for _, b := range []byte(secret) {
			distinct[b] = true
		}
		if len(strings.TrimSpace(secret)) < 32 || len(distinct) < 8 || strings.Contains(strings.ToLower(secret), "change-me") {
			return fmt.Errorf("%s requires at least 32 random bytes", key)
		}
	}
	if c.SecretKey == c.CSRFSecret {
		return fmt.Errorf("JWT_SECRET and CSRF_SECRET must differ")
	}
	if c.BodyLimit <= 0 || strings.TrimSpace(c.Issuer) == "" || c.TokenExpiration <= 0 {
		return fmt.Errorf("invalid HTTP_BODY_LIMIT, JWT_ISSUER or JWT_TOKEN_EXPIRATION")
	}
	for _, list := range [][]string{c.CORSAllowOrigins, c.CSRFTrustedOrigins} {
		for _, origin := range list {
			u, err := url.Parse(origin)
			if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || origin != u.Scheme+"://"+u.Host || strings.Contains(origin, "*") {
				return fmt.Errorf("invalid trusted origin %q", origin)
			}
		}
	}
	switch c.SSLMode {
	case "verify-full", "verify-ca", "require":
	case "disable":
		if c.Mode != "development" && c.Mode != "test" {
			return fmt.Errorf("DB_SSLMODE=disable requires development or test mode")
		}
	default:
		return fmt.Errorf("invalid DB_SSLMODE")
	}
	if c.CSRFEnabled && !c.CSRFSecure && c.Mode == "production" {
		return fmt.Errorf("CSRF_SECURE required in production")
	}
	return nil
}
