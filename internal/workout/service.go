package workout

import (
	"context"
	"strings"
	"time"
	"uuid"
)

type CreateWorkoutInput struct {
	User  string
	Title string
	Notes string
	Date  time.Time
	Sets  []WorkoutSet
}

type UpdateWorkoutInput struct {
	User  string
	Title string
	Notes string
	Date  time.Time
	Sets  []WorkoutSet
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateWorkout(ctx context.Context, input CreateWorkoutInput) (*Workout, error) {

	w := &Workout{
		ID:    uuid.New(),
		User:  input.User,
		Title: strings.TrimSpace(input.Title),
		Notes: strings.TrimSpace(input.Notes),
		Date:  input.Date,
		Sets:  input.Sets,
	}

	if err := w.validate(); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, w); err != nil {
		return nil, err
	}

	return w, nil
}

func (s *Service) GetWorkout(ctx context.Context, id uuid.UUID) (*Workout, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListUserWorkouts(ctx context.Context, user string) ([]Workout, error) {
	return s.repo.ListByUser(ctx, user)
}

func (s *Service) UpdateWorkout(ctx context.Context, id uuid.UUID, input UpdateWorkoutInput) (*Workout, error) {
	w := &Workout{
		ID:    id,
		User:  input.User,
		Title: strings.TrimSpace(input.Title),
		Notes: strings.TrimSpace(input.Notes),
		Date:  input.Date,
		Sets:  input.Sets,
	}

	if err := w.validate(); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) DeleteWorkout(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
