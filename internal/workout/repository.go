package workout

import (
	"context"
	"uuid"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, w *Workout) error
	GetByID(ctx context.Context, id uuid.UUID) (*Workout, error)
	ListByUser(ctx context.Context, user string) ([]Workout, error)
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(ctx context.Context, w *Workout) error {
	return r.db.WithContext(ctx).Create(w).Error
}

func (r *gormRepository) GetByID(ctx context.Context, id uuid.UUID) (*Workout, error) {
	var w Workout
	err := r.db.WithContext(ctx).
		Preload("Sets").
		First(&w, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *gormRepository) ListByUser(ctx context.Context, user string) ([]Workout, error) {
	var workouts []Workout
	err := r.db.WithContext(ctx).
		Preload("Sets").
		Where("user = ?", user).
		Order("date DESC").
		Find(&workouts).Error
	if err != nil {
		return nil, err
	}
	return workouts, nil
}
