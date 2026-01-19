package postgresql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"webServerGoSubscription/internal/config"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

type DB struct {
	*sql.DB
}

func NewDB(cfg *config.Config, lgr *logrus.Logger) (*bun.DB, error) {
	sqldb, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		lgr.Log(lgr.Level, "Error opening database connection:", err)
		return nil, fmt.Errorf("error opening database connection: %w", err)
	}

	if err := sqldb.PingContext(context.Background()); err != nil {
		lgr.Log(lgr.Level, "Error pinging database connection: ", err)
		return nil, fmt.Errorf("error pinging database connection: %w", err)
	}

	db := bun.NewDB(sqldb, pgdialect.New())

	if err := runMigration(cfg.DSN); err != nil {
		lgr.Log(lgr.Level, "Error runMigration: ", err)
		return nil, fmt.Errorf("error runMigration: %w", err)
	}

	lgr.Log(lgr.Level, "DB success")
	return db, nil
}

func runMigration(dsn string) error {
	m, err := migrate.New(
		"file://migrations",
		dsn,
	)
	if err != nil {
		return err
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("No migrations required")
		} else {
			return err
		}
	} else {
		log.Println("Migrations applied")
	}

	log.Println("Checking migrations end")

	return nil
}
