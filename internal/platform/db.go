package platform

import (
	"context"
	"database/sql"
	"strconv"
	"time"
)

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
