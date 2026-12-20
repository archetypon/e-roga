package workout

import (
	"context"
	"time"
	"uuid"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, w *Workout) error
	GetByID(ctx context.Context, id uuid.UUID) (*Workout, error)
	ListUserWorkoutsByDate(ctx context.Context, user string, from time.Time, to time.Time) ([]Workout, error)
	Update(ctx context.Context, w *Workout) error
	Delete(ctx context.Context, id uuid.UUID) error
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

func (r *gormRepository) Update(ctx context.Context, w *Workout) error {
	var existing Workout
	if err := r.db.WithContext(ctx).First(&existing, "id = ?", w.ID).Error; err != nil {
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("workout_id = ?", w.ID).Delete(&WorkoutSet{}).Error; err != nil {
			return err
		}
		if err := tx.Omit("Sets").Save(w).Error; err != nil {
			return err
		}
		if len(w.Sets) == 0 {
			return nil
		}
		for i := range w.Sets {
			w.Sets[i].WorkoutID = w.ID
		}
		return tx.Create(&w.Sets).Error
	})
}

func (r *gormRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&Workout{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *gormRepository) ListUserWorkoutsByDate(ctx context.Context, user string, from time.Time, to time.Time) ([]Workout, error) {
	var workouts []Workout
	query := r.db.WithContext(ctx).
		Preload("Sets").
		Where("user = ?", user).
		Order("date ASC")
	if !from.IsZero() {
		query.Where("date >= ?", from)
	}
	if !to.IsZero() {
		query.Where("date <= ?", to)
	}
	err := query.Find(&workouts).Error
	if err != nil {
		return nil, err
	}
	return workouts, nil
}
