package cmd

import (
	"errors"
	"fmt"
)

func Execute() (result error) {
	db, sqlDB, err := initializeDatabase()
	if err != nil {
		return err
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close database connection: %w", err))
		}
	}()

	if err := Migrate(db); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close database connection: %w", closeErr))
		}
		return err
	}

	workoutHandler := buildWorkoutHandler(db)

	routerBuilder := newRouterBuilder()
	routerBuilder.setWorkoutrouter(workoutHandler)
	router := routerBuilder.build()

	return startServer(router)
}
