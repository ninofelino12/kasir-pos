package db

import (
	"database/sql"
	"fmt"
	"os"
	sync "sync"

	_ "github.com/lib/pq"
)

var (
	dbInstance *sql.DB
	once       sync.Once
)

func GetDB() (*sql.DB, error) {
	var err error
	once.Do(func() {
		connStr := os.Getenv("DATABASE_URL")
		if connStr == "" {
			err = fmt.Errorf("DATABASE_URL environment variable is not set")
			return
		}

		dbInstance, err = sql.Open("postgres", connStr)
		if err != nil {
			return
		}

		dbInstance.SetMaxOpenConns(10)
		dbInstance.SetMaxIdleConns(5)

		err = dbInstance.Ping()
	})

	if err != nil {
		// Reset once if failed so it can retry
		once = sync.Once{}
		return nil, err
	}

	return dbInstance, nil
}
