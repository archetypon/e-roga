package cmd

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/archetypon/e-roga/internal/database"
	"gorm.io/gorm"
)

func initializeDatabase() (*gorm.DB, *sql.DB, error) {
	db, err := database.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("error opening database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get database connection pool: %w", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close database connection: %w", closeErr))
		}
		return nil, nil, err
	}

	return db, sqlDB, nil
}
