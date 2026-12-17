package platform

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTP  HTTPConfig  `envPrefix:"HTTP_"`
	DB    DBConfig    `envPrefix:"DB_"`
	Admin AdminConfig `envPrefix:"ADMIN_"`
}

type HTTPConfig struct {
	Port              int `env:"PORT" envDefault:"8080"`
	ReadHeaderTimeout int `env:"READ_HEADER_TIMEOUT_SECONDS" envDefault:"1"`
	ReadTimeout       int `env:"READ_TIMEOUT_SECONDS" envDefault:"1"`
	WriteTimeout      int `env:"WRITE_TIMEOUT_SECONDS" envDefault:"1"`
	IdleTimeout       int `env:"IDLE_TIMEOUT_SECONDS" envDefault:"1"`
}

type DBConfig struct {
	Host               string `env:"HOST" envDefault:"localhost"`
	Port               int    `env:"PORT" envDefault:"5432"`
	User               string `env:"USER" envDefault:"postgres"`
	Password           string `env:"PASSWORD" envDefault:""`
	Name               string `env:"NAME" envDefault:"fintrack"`
	SSLMode            string `env:"SSLMODE" envDefault:"disable"`
	SQLTimeout         int    `env:"SQL_TIMEOUT_SECONDS" envDefault:"1"`
	Lifetime           int    `env:"LIFETIME" envDefault:"2"`
	MaxOpenConnections int    `env:"MAX_OPEN_CONNS" envDefault:"2"`
	MaxIdleConnections int    `env:"MAX_IDLE_CONNS" envDefault:"2"`
}

type AdminConfig struct {
	Key string `env:"KEY" envDefault:""`
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	config := &Config{}
	if err := env.Parse(config); err != nil {
		return nil, err
	}

	return config, nil
}

func OpenDB(ctx context.Context, cfg *DBConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.MaxOpenConnections)
	db.SetMaxIdleConns(cfg.MaxIdleConnections)
	db.SetConnMaxLifetime(time.Duration(cfg.Lifetime) * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func (c *DBConfig) DSN() string {
	port := strconv.Itoa(c.Port)
	return "postgres://" + c.User + ":" + c.Password +
		"@" + c.Host + ":" + port + "/" + c.Name + "?sslmode=" + c.SSLMode
}
