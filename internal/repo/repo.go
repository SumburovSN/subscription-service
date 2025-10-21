package repo

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type DB struct {
	*sqlx.DB
}

func NewPostgres(dsn string) (*DB, error) {
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, err
	}
	// optional ping
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &DB{db}, nil
}

// helper: convert month/year to an int key for ordering YYY Y and M as YYYYMM
func MonthKey(year, month int) int {
	return year*100 + month
}
