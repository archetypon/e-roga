package workout

import (
	"errors"
	"math"
	"strconv"
	"strings"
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
	ErrInvalidLoad  = errors.New("invalid load value")
	ErrInvalidUoM   = errors.New("invalid unit of measure")
)

type IWorkout interface {
	validate() error
}

type Workout struct {
	ID            uuid.UUID    `gorm:"primaryKey"`
	User          string       `gorm:"not null;index"`
	Title         string       `gorm:"not null"`
	WorkoutNumber uint16       `gorm:"not null;default:0"`
	Notes         string       `gorm:"type:text"`
	Date          time.Time    `gorm:"not null;index"`
	Sets          []WorkoutSet `gorm:"foreignKey:WorkoutID;constraint:OnDelete:CASCADE"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type WorkoutSet struct {
	ID        uuid.UUID     `gorm:"primaryKey"`
	WorkoutID uuid.UUID     `gorm:"not null;index"`
	Title     string        `gorm:"size:120;not null"`
	SetNumber uint8         `gorm:"not null;default:0"`
	Reps      uint16        `gorm:"not null"`
	UoMType   UoMType       `gorm:"size:100;not null"`
	UoM       string        `gorm:"size:20;not null"`
	Load      int64         `gorm:"type:bigint;not null"`
	Rest      time.Duration `gorm:"type:bigint;not null;default:0"`
	Notes     string        `gorm:"type:text"`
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
	if s.Rest < 0 || s.Reps <= 0 || s.Load < 0 || s.ID == uuid.Nil() {
		return ErrInvalidSet
	}
	return nil
}

func (s *WorkoutSetRequest) parse() (WorkoutSet, error) {

	load, err := parseLoad(s.Load, s.UoM)

	if err != nil {
		return WorkoutSet{}, err
	}

	return WorkoutSet{
		ID:        uuid.New(),
		SetNumber: s.SetNumber,
		Reps:      s.Reps,
		UoMType:   s.UoMType,
		UoM:       s.UoM,
		Load:      load,
		Rest:      s.Rest,
		Notes:     s.Notes,
	}, nil
}

func parseLoad(load string, uom string) (int64, error) {
	strategy := parseStrategies[uom]
	if strategy == nil {
		return 0, ErrInvalidUoM
	}
	return strategy.parse(load)
}

type iParseStrategy interface {
	parse(load string) (int64, error)
}

type weightParseStrategy struct{}

func (w weightParseStrategy) parse(load string) (int64, error) {
	return parseDecimalLoad(load)
}

type percentageParseStrategy struct{}

func (p percentageParseStrategy) parse(load string) (int64, error) {
	return parseDecimalLoad(load)
}

func parseDecimalLoad(load string) (int64, error) {
	decimalLoad, err := strconv.ParseFloat(strings.TrimSpace(load), 64)
	if err != nil {
		return 0, ErrInvalidLoad
	}
	if decimalLoad < 0 || math.IsNaN(decimalLoad) || math.IsInf(decimalLoad, 0) {
		return 0, ErrInvalidLoad
	}
	intLoad := int64(math.Round(decimalLoad * 100))
	return intLoad, nil
}

type durationParseStrategy struct{}

func (d durationParseStrategy) parse(load string) (int64, error) {
	_, timePart, found := strings.Cut(strings.TrimSpace(load), "T")
	if !found || timePart == "" {
		return 0, ErrInvalidLoad
	}
	timePart = strings.NewReplacer("H", "h", "M", "m", "S", "s").Replace(timePart)
	duration, err := time.ParseDuration(timePart)
	if err != nil {
		return 0, ErrInvalidLoad
	}
	if duration < 0 {
		return 0, ErrInvalidLoad
	}
	return int64(duration.Seconds()), nil
}

var parseStrategies = map[string]iParseStrategy{
	"kg":       weightParseStrategy{},
	"lb":       weightParseStrategy{},
	"%":        percentageParseStrategy{},
	"duration": durationParseStrategy{},
}
