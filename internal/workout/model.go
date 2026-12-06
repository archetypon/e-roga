package workout

import (
	"errors"
	"time"
	"uuid"
)

type UoMType string

const (
	WeightedExercise UoMType = "weighted"
	TimedExercise    UoMType = "timed"
)

var (
	ErrInvalidTitle = errors.New("workout title is required")
	ErrInvalidSet   = errors.New("set reps and weight must be valid")
	ErrNoData       = errors.New("no data found")
)

type IWorkout interface {
	validate() error
}

type Workout struct {
	ID        uuid.UUID    `gorm:"primaryKey"`
	User      string       `gorm:"not null;index"`
	Title     string       `gorm:"not null"`
	Notes     string       `gorm:"type:text"`
	Date      time.Time    `gorm:"not null;index"`
	Sets      []WorkoutSet `gorm:"foreignKey:WorkoutID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type WorkoutSet struct {
	ID        uuid.UUID `gorm:"primaryKey"`
	WorkoutID uuid.UUID `gorm:"not null;index"`
	Title     string    `gorm:"size:120;not null"`
	SetNumber uint8     `gorm:"not null"`
	Reps      uint16    `gorm:"not null"`
	UoM       UoMType   `gorm:"size:100;not null"`
	Load      float32   `gorm:"type:numeric(6,2);not null"`
	Notes     string    `gorm:"type:text"`
	CreatedAt time.Time
}

func (w *Workout) validate() error {
	if w.Title == "" {
		return ErrInvalidTitle
	}
	if w.Date.IsZero() {
		return ErrNoData
	}
	for _, set := range w.Sets {
		if err := set.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (s *WorkoutSet) validate() error {
	if s.SetNumber <= 0 || s.Reps <= 0 || s.Load < 0 || s.ID == uuid.Nil() {
		return ErrInvalidSet
	}
	return nil
}
