package database

import "testing"

func TestAutoMigrateCreatesWorkoutTables(t *testing.T) {
	t.Setenv("APP_PROFILE", "test")
	t.Setenv("DATABASE_URL", "")

	db, err := Open()
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate() error = %v", err)
	}
	for _, table := range []string{"workouts", "workout_sets"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("AutoMigrate() did not create %q table", table)
		}
	}
}
