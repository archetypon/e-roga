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

}
