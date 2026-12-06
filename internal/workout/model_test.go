package workout

import (
	"errors"
	"testing"
	"time"
	"uuid"
)

func TestWorkoutValidate(t *testing.T) {
	validSet := WorkoutSet{
		ID:        uuid.New(),
		SetNumber: 1,
		Reps:      5,
		Load:      80,
	}

	tests := []struct {
		name    string
		workout Workout
		wantErr error
	}{
		{
			name: "valid workout",
			workout: Workout{
				Title: "Upper body",
				Date:  time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
				Sets:  []WorkoutSet{validSet},
			},
		},
		{
			name:    "missing title",
			workout: Workout{Date: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
			wantErr: ErrInvalidTitle,
		},
		{
			name:    "missing date",
			workout: Workout{Title: "Upper body"},
			wantErr: ErrNoData,
		},
		{
			name: "invalid set",
			workout: Workout{
				Title: "Upper body",
				Date:  time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
				Sets: []WorkoutSet{{
					ID:   uuid.New(),
					Reps: 0,
					Load: 80,
				}},
			},
			wantErr: ErrInvalidSet,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.workout.validate()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestWorkoutSetValidate(t *testing.T) {
	validID := uuid.New()

	tests := []struct {
		name    string
		set     WorkoutSet
		wantErr error
	}{
		{
			name: "valid set",
			set:  WorkoutSet{ID: validID, SetNumber: 1, Reps: 5, Load: 80},
		},
		{
			name:    "zero set number",
			set:     WorkoutSet{ID: validID, SetNumber: 0, Reps: 5, Load: 80},
			wantErr: ErrInvalidSet,
		},
		{
			name:    "zero reps",
			set:     WorkoutSet{ID: validID, Reps: 0, Load: 80},
			wantErr: ErrInvalidSet,
		},
		{
			name:    "negative load",
			set:     WorkoutSet{ID: validID, Reps: 5, Load: -1},
			wantErr: ErrInvalidSet,
		},
		{
			name:    "nil ID",
			set:     WorkoutSet{ID: uuid.Nil(), Reps: 5, Load: 80},
			wantErr: ErrInvalidSet,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.set.validate()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
