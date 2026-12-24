package platform

import (
	"context"
	"database/sql"
	"net/url"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const PGDuplicate = "23505"

var PGRestricted = []string{"23001", "23503"}

func OpenDB(ctx context.Context, cfg *DBConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.dsn())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.MaxOpenConnections)
	db.SetMaxIdleConns(cfg.MaxIdleConnections)
	db.SetConnMaxLifetime(time.Duration(cfg.Lifetime) * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.ConnectTimeout)*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// Таймзона соединения зафиксирована в UTC
// Бизнес-логика дат рассчитывается явно в Europe/Minsk на уровне приложения/SQL, а не через сессию БД.
func (c *DBConfig) dsn() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   c.Host + ":" + strconv.Itoa(c.Port),
		Path:   c.Name,
	}

	q := u.Query()
	q.Set("sslmode", c.SSLMode)
	q.Set("timezone", "UTC")
	u.RawQuery = q.Encode()

	return u.String()
}
