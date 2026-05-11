package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/subosito/gotenv"
)

type (
	// Config -.
	Config struct {
		App
		Log
		Postgres
		Redis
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
		PoolMax  int    `env:"DB_POOL_MAX" env-default:"10"`
	}

	// Redis -.
	Redis struct {
		Addr     string `env-required:"true" env:"REDIS_ADDR"`
		Password string `env-required:"true" env:"REDIS_PASSWORD"`
	}

	// HTTP -.
	HTTP struct {
		// Port -.
		Port string `env-required:"true" env:"API_PORT"`
		// Cors -.
		CORSEnabled          bool     `env:"CORS_ENABLED" env-default:"true"`
		CORSAllowOrigins     []string `env:"CORS_ALLOW_ORIGINS" env-default:"*"`
		CORSAllowMethods     []string `env:"CORS_ALLOW_METHODS" env-default:"GET,POST,PUT,PATCH,DELETE,OPTIONS"`
		CORSAllowHeaders     []string `env:"CORS_ALLOW_HEADERS" env-default:"Content-Type,Authorization,X-CSRF-Token,X-Requested-With"`
		CORSExposeHeaders    []string `env:"CORS_EXPOSE_HEADERS" env-default:"Content-Length,X-CSRF-Token"`
		CORSAllowCredentials bool     `env:"CORS_ALLOW_CREDENTIALS" env-default:"true"`
		CORSMaxAge           int      `env:"CORS_MAX_AGE" env-default:"86400"` // 24 hours
		// Rate Limiting -.
		RateLimitEnabled  bool   `env:"RATE_LIMIT_ENABLED" env-default:"true"`
		RateLimitRequests int    `env:"RATE_LIMIT_REQUESTS" env-default:"100"`
		RateLimitPeriod   string `env:"RATE_LIMIT_PERIOD" env-default:"1m"`
		// CSRF -.
		CSRFEnabled bool   `env:"CSRF_ENABLED" env-default:"true"`
		CSRFSecret  string `env:"CSRF_SECRET" env-default:"32-byte-long-csrf-secret-key!!!"`
		CSRFSecure  bool   `env:"CSRF_SECURE" env-default:"false"`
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
