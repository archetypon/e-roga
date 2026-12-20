package workout

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
)

type workoutNumberTestRepository struct {
	created *Workout
	updated *Workout
}

func (r *workoutNumberTestRepository) Create(_ context.Context, w *Workout) error {
	r.created = w
	return nil
}

func (r *workoutNumberTestRepository) GetByID(context.Context, uuid.UUID) (*Workout, error) {
	return nil, nil
}

func (r *workoutNumberTestRepository) ListUserWorkoutsByDate(context.Context, string, time.Time, time.Time) ([]Workout, error) {
	return nil, nil
}

func (r *workoutNumberTestRepository) Update(_ context.Context, w *Workout) error {
	r.updated = w
	return nil
}

func (r *workoutNumberTestRepository) Delete(context.Context, uuid.UUID) error {
	return nil
}

func TestWorkoutNumberFlowsThroughCreateHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &workoutNumberTestRepository{}
	router := gin.New()
	router.POST("/workouts", NewHandler(NewService(repository)).Create)

	request := httptest.NewRequest(http.MethodPost, "/workouts", strings.NewReader(
		`{"user":"alice","title":"Upper","date":"2026-01-02T00:00:00Z","workout_number":7}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("POST /workouts status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body)
	}
	if repository.created == nil || repository.created.WorkoutNumber != 7 {
		t.Fatalf("created WorkoutNumber = %v, want 7", repository.created)
	}

	var body struct {
		WorkoutNumber uint16
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.WorkoutNumber != 7 {
		t.Errorf("response WorkoutNumber = %d, want 7", body.WorkoutNumber)
	}
}

func TestWorkoutNumberFlowsThroughUpdateHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &workoutNumberTestRepository{}
	router := gin.New()
	router.PUT("/workouts/:id", NewHandler(NewService(repository)).Update)
	id := uuid.New()

	request := httptest.NewRequest(http.MethodPut, "/workouts/"+id.String(), strings.NewReader(
		`{"user":"alice","title":"Upper","date":"2026-01-02T00:00:00Z","workout_number":9}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("PUT /workouts/:id status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if repository.updated == nil || repository.updated.WorkoutNumber != 9 {
		t.Fatalf("updated WorkoutNumber = %v, want 9", repository.updated)
	}
}
