package db

import (
	"database/sql"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	rawDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}

	rawDB.SetMaxIdleConns(5)
	rawDB.SetMaxOpenConns(20)
	rawDB.SetConnMaxLifetime(30 * time.Minute)

	if err := waitForPing(rawDB, 30*time.Second); err != nil {
		return nil, err
	}

	return db, nil
}

func waitForPing(sqlDB *sql.DB, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if err := sqlDB.Ping(); err == nil {
			return nil
		} else if time.Now().After(deadline) {
			return fmt.Errorf("ping postgres: %w", err)
		}

		time.Sleep(500 * time.Millisecond)
	}
}
