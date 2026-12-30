package platform

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

const minAdminKeyLength = 32

type Config struct {
	HTTP  HTTPConfig  `envPrefix:"HTTP_"`
	DB    DBConfig    `envPrefix:"DB_"`
	Admin AdminConfig `envPrefix:"ADMIN_"`
}

type HTTPConfig struct {
	Port              int      `env:"PORT" envDefault:"8080"`
	ReadHeaderTimeout int      `env:"READ_HEADER_TIMEOUT_SECONDS" envDefault:"5"`
	ReadTimeout       int      `env:"READ_TIMEOUT_SECONDS" envDefault:"10"`
	WriteTimeout      int      `env:"WRITE_TIMEOUT_SECONDS" envDefault:"15"`
	IdleTimeout       int      `env:"IDLE_TIMEOUT_SECONDS" envDefault:"60"`
	ShutdownTimeout   int      `env:"SHUTDOWN_TIMEOUT_SECONDS" envDefault:"10"`
	AllowedOrigins    []string `env:"ALLOWED_ORIGINS"`
	ClientIPHeader    string   `env:"CLIENT_IP_HEADER"`
}

type DBConfig struct {
	Host               string `env:"HOST"`
	Port               int    `env:"PORT"`
	User               string `env:"USER"`
	Password           string `env:"PASSWORD"`
	Name               string `env:"NAME" envDefault:"fintrack"`
	SSLMode            string `env:"SSLMODE" envDefault:"disable"`
	SQLTimeout         int    `env:"SQL_TIMEOUT_SECONDS" envDefault:"5"`
	ConnectTimeout     int    `env:"CONNECT_TIMEOUT" envDefault:"5"`
	Lifetime           int    `env:"LIFETIME" envDefault:"15"`
	MaxOpenConnections int    `env:"MAX_OPEN_CONS" envDefault:"10"`
	MaxIdleConnections int    `env:"MAX_IDLE_CONS" envDefault:"5"`
}

type AdminConfig struct {
	Key string `env:"KEY"`
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	config := &Config{}
	if err := env.Parse(config); err != nil {
		return nil, fmt.Errorf("parse .env: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return config, nil
}

func (c *Config) Validate() error {
	var errs []error

	if strings.TrimSpace(c.DB.Host) == "" {
		errs = append(errs, errors.New("DB_HOST is required"))
	}
	if c.DB.Port <= 0 || c.DB.Port > 65535 {
		errs = append(errs, fmt.Errorf("DB_PORT must be between 1 and 65535, got %d", c.DB.Port))
	}
	if c.DB.SQLTimeout <= 0 {
		errs = append(errs, fmt.Errorf("DB_SQL_TIMEOUT_SECONDS must be positive, got %d", c.DB.SQLTimeout))
	}
	if strings.TrimSpace(c.DB.User) == "" {
		errs = append(errs, errors.New("DB_USER is required"))
	}
	if strings.TrimSpace(c.DB.Password) == "" {
		errs = append(errs, errors.New("DB_PASSWORD is required"))
	}
	if strings.TrimSpace(c.DB.Name) == "" {
		errs = append(errs, errors.New("DB_NAME is required"))
	}

	adminKey := strings.TrimSpace(c.Admin.Key)
	if adminKey == "" {
		errs = append(errs, errors.New("ADMIN_KEY is required"))
	}
	if len(adminKey) < minAdminKeyLength {
		errs = append(errs, fmt.Errorf("ADMIN_KEY must be at least %d characters", minAdminKeyLength))
	}

	if c.HTTP.Port <= 0 || c.HTTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("HTTP_PORT must be between 1 and 65535, got %d", c.HTTP.Port))
	}

	return errors.Join(errs...)
}
