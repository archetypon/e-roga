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
					Load: -80,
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
		{
			name:    "negative rest",
			set:     WorkoutSet{ID: validID, Reps: 5, Load: 80, Rest: -1},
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

func TestParseLoad(t *testing.T) {
	tests := []struct {
		name    string
		load    string
		uom     string
		want    int64
		wantErr error
	}{
		{name: "kilograms", load: "80", uom: "kg", want: 8000},
		{name: "decimal kilograms", load: "82.35", uom: "kg", want: 8235},
		{name: "pounds", load: "175.5", uom: "lb", want: 17550},
		{name: "percentage", load: "72.5", uom: "%", want: 7250},
		{name: "duration minutes and seconds", load: "PT1M30S", uom: "duration", want: 90},
		{name: "duration hours", load: "PT1H", uom: "duration", want: 3600},
		{name: "negative weight", load: "-1", uom: "kg", wantErr: ErrInvalidLoad},
		{name: "invalid weight", load: "heavy", uom: "kg", wantErr: ErrInvalidLoad},
		{name: "invalid duration", load: "1M30S", uom: "duration", wantErr: ErrInvalidLoad},
		{name: "empty duration", load: "PT", uom: "duration", wantErr: ErrInvalidLoad},
		{name: "unknown unit", load: "10", uom: "stone", wantErr: ErrInvalidUoM},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLoad(tt.load, tt.uom)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("parseLoad(%q, %q) error = %v, want %v", tt.load, tt.uom, err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("parseLoad(%q, %q) = %d, want %d", tt.load, tt.uom, got, tt.want)
			}
		})
	}
}
