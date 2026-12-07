package cmd

import (
	"github.com/archetypon/e-roga/internal/workout"
	"gorm.io/gorm"
)

func buildWorkoutHandler(db *gorm.DB) *workout.Handler {
	repo := workout.NewRepository(db)
	service := workout.NewService(repo)
	return workout.NewHandler(service)
}
