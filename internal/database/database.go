package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/archetypon/e-roga/internal/workout"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type databaseStrategy interface {
	dialector() (gorm.Dialector, error)
	configurePool(*sql.DB)
}

type postgresStrategy struct{}

func (postgresStrategy) dialector() (gorm.Dialector, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL must be set for APP_PROFILE=prod")
	}
	return postgres.Open(dsn), nil
}

func (postgresStrategy) configurePool(db *sql.DB) {
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(5 * time.Minute)
	db.SetConnMaxLifetime(time.Hour)
}

type sqliteMemoryStrategy struct{}

func (sqliteMemoryStrategy) dialector() (gorm.Dialector, error) {
	return sqlite.Open(":memory:"), nil
}

func (sqliteMemoryStrategy) configurePool(db *sql.DB) {
	// SQLite's in-memory database belongs to one connection.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
}

var databaseStrategies = map[string]databaseStrategy{
	"prod": postgresStrategy{},
	"test": sqliteMemoryStrategy{},
}

func Open() (*gorm.DB, error) {
	profile := strings.TrimSpace(os.Getenv("APP_PROFILE"))
	if profile == "" {
		profile = "test"
	}

	strategy, ok := databaseStrategies[profile]
	if !ok {
		return nil, fmt.Errorf("unsupported APP_PROFILE %q: expected prod or test", profile)
	}
	dialector, err := strategy.dialector()
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize %s database connection: %w", profile, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get %s database connection pool: %w", profile, err)
	}
	strategy.configurePool(sqlDB)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close failed connection: %w", closeErr))
		}
		return nil, fmt.Errorf("connect to %s database: %w", profile, err)
	}

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	models := []any{
		&workout.Workout{},
		&workout.WorkoutSet{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("auto-migrate database schema: %w", err)
	}
	return nil
}
