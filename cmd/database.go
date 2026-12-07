package cmd

import (
	"database/sql"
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

	return db, sqlDB, nil
}
