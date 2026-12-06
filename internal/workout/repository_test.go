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

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

//go:embed testdata/*.sql
var repositoryFixtures embed.FS

var db *gorm.DB
var sqlDB *sql.DB

func newTestRepository() {
	var err error
	db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal(fmt.Errorf("open database: %w", err))
	}
	sqlDB, err = db.DB()
	if err != nil {
		log.Fatal(fmt.Errorf("get sql database: %w", err))
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := db.AutoMigrate(&Workout{}, &WorkoutSet{}); err != nil {
		log.Fatal(fmt.Errorf("automigrate: %w", err))
	}
}

func closeTestRepository() {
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
				UoM:       WeightedExercise,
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

func TestListByUser(t *testing.T) {
	tx, repo := beginTestTx(t)
	workouts, err := repo.ListByUser(context.Background(), "alice")
	if err != nil {
		t.Fatalf("ListByUser() error = %v", err)
	}
	if len(workouts) != 2 {
		t.Fatalf("ListByUser() count = %d, want 2", len(workouts))
	}
	if workouts[0].Title != "Newer" || workouts[1].Title != "Older" {
		t.Errorf("ListByUser() titles = [%q, %q], want [Newer, Older]", workouts[0].Title, workouts[1].Title)
	}
	for _, workout := range workouts {
		if workout.User != "alice" {
			t.Errorf("ListByUser() returned user %q, want alice", workout.User)
		}
		if len(workout.Sets) != 1 {
			t.Errorf("ListByUser() set count = %d, want 1", len(workout.Sets))
		}
	}

	none, err := repo.ListByUser(context.Background(), "nobody")
	if err != nil {
		t.Fatalf("ListByUser() for unknown user error = %v", err)
	}
	if len(none) != 0 {
		t.Errorf("ListByUser() for unknown user returned %d records, want 0", len(none))
	}
	tx.Rollback()
}
