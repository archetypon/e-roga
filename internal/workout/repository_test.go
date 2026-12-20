package workout

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/archetypon/e-roga/internal/database"
	"gorm.io/gorm"
)

//go:embed testdata/*.sql
var repositoryFixtures embed.FS

var db *gorm.DB

func newTestRepository() {
	var err error
	db, err = database.Open()

	if err != nil {
		log.Fatal(fmt.Errorf("open database: %w", err))
	}

	models := []any{
		&Workout{},
		&WorkoutSet{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		log.Fatal(fmt.Errorf("auto-migrate database schema: %w", err))
	}

}

func closeTestRepository() {
	sqlDB, _ := db.DB()
	if err := sqlDB.Close(); err != nil {
		log.Fatal(fmt.Errorf("close database connection: %w", err))
	}
}

func loadRepositoryFixtures() {
	for _, path := range []string{
		"testdata/0001_workouts.sql",
		"testdata/0002_workout_sets.sql",
	} {
		fixture, err := repositoryFixtures.ReadFile(path)
		if err != nil {
			log.Fatal(fmt.Errorf("read fixture %s: %v", path, err))
		}
		if err := db.Exec(string(fixture)).Error; err != nil {
			log.Fatal(fmt.Errorf("load fixture %s: %v", path, err))
		}
	}
}

func setup() {
	newTestRepository()
	loadRepositoryFixtures()
}

func tearDown() {
	closeTestRepository()
}

func TestMain(t *testing.M) {
	setup()
	code := t.Run()
	tearDown()
	os.Exit(code)
}

func beginTestTx(t *testing.T) (*gorm.DB, Repository) {
	t.Helper()

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin test transaction: %v", tx.Error)
	}

	t.Cleanup(func() {
		if err := tx.Rollback().Error; err != nil && !errors.Is(err, sql.ErrTxDone) {
			t.Errorf("rollback test transaction: %v", err)
		}
	})

	return tx, NewRepository(tx)
}

func TestCreate(t *testing.T) {

	tx, repo := beginTestTx(t)

	workout := &Workout{
		ID:    uuid.New(),
		User:  "alice",
		Title: "Created",
		Date:  time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		Sets: []WorkoutSet{
			{
				ID:        uuid.New(),
				Title:     "Squat",
				SetNumber: 1,
				Reps:      5,
				UoMType:   WeightedExercise,
				Load:      80,
			},
		},
	}

	if err := repo.Create(context.Background(), workout); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var stored Workout
	if err := tx.Preload("Sets").First(&stored, "id = ?", workout.ID).Error; err != nil {
		t.Fatalf("load created workout: %v", err)
	}
	if stored.User != workout.User || stored.Title != workout.Title {
		t.Errorf("stored workout = (%q, %q), want (%q, %q)", stored.User, stored.Title, workout.User, workout.Title)
	}
	if len(stored.Sets) != 1 {
		t.Fatalf("stored sets count = %d, want 1", len(stored.Sets))
	}
	if stored.Sets[0].WorkoutID != workout.ID {
		t.Errorf("set workout ID = %v, want %v", stored.Sets[0].WorkoutID, workout.ID)
	}

	tx.Rollback()

}

func TestGetByID(t *testing.T) {
	tx, repo := beginTestTx(t)
	var fixture Workout
	if err := tx.First(&fixture, "title = ?", "Newer").Error; err != nil {
		t.Fatalf("load workout fixture: %v", err)
	}
	got, err := repo.GetByID(context.Background(), fixture.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ID != fixture.ID || got.User != "alice" || got.Title != "Newer" {
		t.Errorf("GetByID() = %#v, want fixture %v for alice", got, fixture.ID)
	}
	if len(got.Sets) != 1 || got.Sets[0].Title != "Squat" {
		t.Errorf("GetByID() sets = %#v, want fixture set preloaded", got.Sets)
	}
	tx.Rollback()
}

func TestGetByIDNotFound(t *testing.T) {
	tx, repo := beginTestTx(t)
	_, err := repo.GetByID(context.Background(), uuid.New())
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("GetByID() error = %v, want %v", err, gorm.ErrRecordNotFound)
	}
	tx.Rollback()
}

func TestListByUserAndDate(t *testing.T) {
	tx, repo := beginTestTx(t)
	date := time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC)
	workouts, err := repo.ListUserWorkoutsByDate(context.Background(), "alice", date, time.Time{})
	if err != nil {
		t.Fatalf("ListUserWorkoutsByDate() error = %v", err)
	}
	if len(workouts) != 1 {
		t.Fatalf("ListUserWorkoutsByDate() count = %d, want 1", len(workouts))
	}
	if workouts[0].Title != "Newer" {
		t.Errorf("ListUserWorkoutsByDate() title = %q, want Newer", workouts[0].Title)
	}
	if workouts[0].User != "alice" {
		t.Errorf("ListUserWorkoutsByDate() returned user %q, want alice", workouts[0].User)
	}
	if len(workouts[0].Sets) != 1 {
		t.Errorf("ListUserWorkoutsByDate() set count = %d, want 1", len(workouts[0].Sets))
	}

	none, err := repo.ListUserWorkoutsByDate(context.Background(), "alice", time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC), time.Time{})
	if err != nil {
		t.Fatalf("ListUserWorkoutsByDate() for date with no workouts error = %v", err)
	}
	if len(none) != 0 {
		t.Errorf("ListUserWorkoutsByDate() for date with no workouts returned %d records, want 0", len(none))
	}
	tx.Rollback()
}

func TestListByUserWithinDateRange(t *testing.T) {
	tx, repo := beginTestTx(t)
	afterRange := Workout{
		ID:    uuid.New(),
		User:  "alice",
		Title: "After range",
		Date:  time.Date(2026, time.January, 4, 0, 0, 0, 0, time.UTC),
	}
	if err := tx.Create(&afterRange).Error; err != nil {
		t.Fatalf("create workout outside date range: %v", err)
	}

	date := time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC)
	workouts, err := repo.ListUserWorkoutsByDate(context.Background(), "alice", date, date)
	if err != nil {
		t.Fatalf("ListUserWorkoutsByDate() error = %v", err)
	}
	if len(workouts) != 1 {
		t.Fatalf("ListUserWorkoutsByDate() count = %d, want 1", len(workouts))
	}
	if workouts[0].Title != "Newer" {
		t.Errorf("ListUserWorkoutsByDate() title = %q, want Newer", workouts[0].Title)
	}
	tx.Rollback()
}
