package db

import (
	"fmt"
	"time"

	"github.com/alamin-alshaharia/go_todo/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

func Connect(cfg *config.Config) error {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Dbname,
	)

	var err error
	DB, err = sqlx.Connect("pgx", connStr)
	if err != nil {
		return err
	}

	DB.Ping()
	DB.SetMaxOpenConns(25)
	DB.SetConnMaxLifetime(5 * time.Minute)

	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}
