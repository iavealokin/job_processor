package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type DB struct {
	*sql.DB
}

type Params struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func New(pp Params) (*DB, error) {
	if pp.Host == "" {
		return nil, errors.New("host is required")
	}
	if pp.Port == "" {
		return nil, errors.New("port is required")
	}
	if pp.User == "" {
		return nil, errors.New("username is required")
	}
	if pp.Password == "" {
		return nil, errors.New("password is required")
	}
	if pp.DBName == "" {
		return nil, errors.New("dbname is required")
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		pp.Host, pp.Port, pp.User, pp.Password, pp.DBName, pp.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// --- retry (wait for postgres to be ready) ---
	var pingErr error
	for i := 0; i < 15; i++ {
		pingErr = db.Ping()
		if pingErr == nil {
			break
		}
		fmt.Printf("Postgres not ready yet (attempt %d/15): %v\n", i+1, pingErr)
		time.Sleep(2 * time.Second)
	}
	if pingErr != nil {
		return nil, fmt.Errorf("db not ready after 15 attempts: %w", pingErr)
	}
	// ---------------------------------------------

	return &DB{DB: db}, nil
}
