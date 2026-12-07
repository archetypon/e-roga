package cmd

import (
	"fmt"

	"github.com/archetypon/e-roga/internal/workout"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	models := []any{
		&workout.Workout{},
		&workout.WorkoutSet{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("auto-migrate database schema: %w", err)
	}
	return nil
}
