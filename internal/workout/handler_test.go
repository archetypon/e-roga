package workout

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type handlerTestRepository struct {
	createFn                 func(context.Context, *Workout) error
	getByIDFn                func(context.Context, uuid.UUID) (*Workout, error)
	listByUserFn             func(context.Context, string) ([]Workout, error)
	listUserWorkoutsByDateFn func(context.Context, string, time.Time, time.Time) ([]Workout, error)
	updateFn                 func(context.Context, *Workout) error
	deleteFn                 func(context.Context, uuid.UUID) error
}

func (r *handlerTestRepository) ListUserWorkoutsByDate(ctx context.Context, user string, from time.Time, to time.Time) ([]Workout, error) {
	if r.listUserWorkoutsByDateFn != nil {
		return r.listUserWorkoutsByDateFn(ctx, user, from, to)
	}
	return nil, nil
}

func (r *handlerTestRepository) Create(ctx context.Context, workout *Workout) error {
	if r.createFn != nil {
		return r.createFn(ctx, workout)
	}
	return nil
}

func (r *handlerTestRepository) GetByID(ctx context.Context, id uuid.UUID) (*Workout, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, id)
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *handlerTestRepository) ListByUser(ctx context.Context, user string) ([]Workout, error) {
	if r.listByUserFn != nil {
		return r.listByUserFn(ctx, user)
	}
	return nil, nil
}

func (r *handlerTestRepository) Update(ctx context.Context, workout *Workout) error {
	if r.updateFn != nil {
		return r.updateFn(ctx, workout)
	}
	return nil
}

func (r *handlerTestRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if r.deleteFn != nil {
		return r.deleteFn(ctx, id)
	}
	return nil
}

func newHandlerTestContext(method, target string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request
	return context, recorder
}

func TestHandlerCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	workoutDate := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	var captured *Workout

	repo := &handlerTestRepository{
		createFn: func(_ context.Context, workout *Workout) error {
			captured = workout
			return nil
		},
	}
	handler := NewHandler(NewService(repo))
	body := []byte(`{"user":"alice","title":" Upper body ","notes":" strong ","date":"2026-01-02T00:00:00Z","sets":[{"set_number":1,"reps":5,"uom_type":"weighted","uom":"kg","load":"80","rest":0,"notes":"first"}]}`)
	context, recorder := newHandlerTestContext(http.MethodPost, "/workouts", body)

	handler.Create(context)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Create() status = %d, want %d; body = %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if captured == nil {
		t.Fatal("Create() did not call repository")
	}
	if captured.User != "alice" || captured.Title != "Upper body" || captured.Notes != "strong" || !captured.Date.Equal(workoutDate) {
		t.Errorf("Create() workout = %#v, want trimmed mapped workout", captured)
	}
	if len(captured.Sets) != 1 {
		t.Fatalf("Create() set count = %d, want 1", len(captured.Sets))
	}
	set := captured.Sets[0]
	if set.SetNumber != 1 || set.Reps != 5 || set.UoMType != WeightedExercise || set.Load != 8000 || set.Notes != "first" {
		t.Errorf("Create() set = %#v, want mapped request set", set)
	}

	var response Workout
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode Create() response: %v", err)
	}
	if response.ID != captured.ID {
		t.Errorf("Create() response ID = %v, want %v", response.ID, captured.ID)
	}
}

func TestHandlerCreateBadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(NewService(&handlerTestRepository{}))
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{"user":`},
		{name: "missing required fields", body: `{"user":"alice"}`},
		{name: "invalid set", body: `{"user":"alice","title":"Upper","date":"2026-01-02T00:00:00Z","sets":[{"id":"` + uuid.New().String() + `","set_number":0,"reps":0,"uom":"weighted","load":-1}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, recorder := newHandlerTestContext(http.MethodPost, "/workouts", []byte(tt.body))

			handler.Create(context)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("Create() status = %d, want %d; body = %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
			}
		})
	}
}

func TestHandlerCreateRepositoryError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &handlerTestRepository{
		createFn: func(context.Context, *Workout) error {
			return errors.New("database unavailable")
		},
	}
	handler := NewHandler(NewService(repo))
	body := []byte(`{"user":"alice","title":"Upper","date":"2026-01-02T00:00:00Z","sets":[]}`)
	context, recorder := newHandlerTestContext(http.MethodPost, "/workouts", body)

	handler.Create(context)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Create() status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestHandlerGetByID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	workoutID := uuid.New()
	expected := &Workout{ID: workoutID, User: "alice", Title: "Upper"}
	handler := NewHandler(NewService(&handlerTestRepository{
		getByIDFn: func(_ context.Context, id uuid.UUID) (*Workout, error) {
			if id != workoutID {
				t.Errorf("GetByID() id = %v, want %v", id, workoutID)
			}
			return expected, nil
		},
	}))
	context, recorder := newHandlerTestContext(http.MethodGet, "/workouts/"+workoutID.String(), nil)
	context.Params = gin.Params{{Key: "id", Value: workoutID.String()}}

	handler.GetByID(context)

	if recorder.Code != http.StatusOK {
		t.Errorf("GetByID() status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestHandlerGetByIDBadRequestAndNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(NewService(&handlerTestRepository{}))

	t.Run("invalid UUID", func(t *testing.T) {
		context, recorder := newHandlerTestContext(http.MethodGet, "/workouts/not-a-uuid", nil)
		context.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}

		handler.GetByID(context)

		if recorder.Code != http.StatusBadRequest {
			t.Errorf("GetByID() status = %d, want %d", recorder.Code, http.StatusBadRequest)
		}
	})

	t.Run("not found", func(t *testing.T) {
		id := uuid.New()
		context, recorder := newHandlerTestContext(http.MethodGet, "/workouts/"+id.String(), nil)
		context.Params = gin.Params{{Key: "id", Value: id.String()}}

		handler.GetByID(context)

		if recorder.Code != http.StatusNotFound {
			t.Errorf("GetByID() status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
	})
}

func TestHandlerListByUserAndDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expected := []Workout{{User: "alice", Title: "Upper"}}
	handler := NewHandler(NewService(&handlerTestRepository{
		listUserWorkoutsByDateFn: func(_ context.Context, user string, from time.Time, to time.Time) ([]Workout, error) {
			if user != "alice" {
				t.Errorf("ListByUser() user = %q, want alice", user)
			}
			wantDate := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
			if !from.Equal(wantDate) {
				t.Errorf("ListByUser() from date = %v, want %v", from, wantDate)
			}
			if !to.IsZero() {
				t.Errorf("ListByUser() to date = %v, want zero time", to)
			}
			return expected, nil
		},
	}))
	context, recorder := newHandlerTestContext(http.MethodGet, "/user/alice/workouts?fromDate=2026-01-02", nil)
	context.Params = gin.Params{{Key: "userId", Value: "alice"}}

	handler.ListByUser(context)

	if recorder.Code != http.StatusOK {
		t.Errorf("ListByUser() status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestHandlerListByUserAndDateRequiresUserAndDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(NewService(&handlerTestRepository{}))
	context, recorder := newHandlerTestContext(http.MethodGet, "/user//workouts", nil)

	handler.ListByUser(context)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("ListByUser() status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestHandlerUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	workoutID := uuid.New()
	var captured *Workout
	repo := &handlerTestRepository{
		updateFn: func(_ context.Context, workout *Workout) error {
			captured = workout
			return nil
		},
	}
	handler := NewHandler(NewService(repo))
	body := []byte(`{"user":"alice","title":" Updated ","notes":" revised ","date":"2026-01-02T00:00:00Z","sets":[{"set_number":1,"reps":5,"uom_type":"weighted","uom":"kg","load":"82.5","rest":0}]}`)
	context, recorder := newHandlerTestContext(http.MethodPut, "/workouts/"+workoutID.String(), body)
	context.Params = gin.Params{{Key: "id", Value: workoutID.String()}}

	handler.Update(context)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Update() status = %d, want %d; body = %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if captured == nil {
		t.Fatal("Update() did not call repository")
	}
	if captured.ID != workoutID || captured.Title != "Updated" || captured.Notes != "revised" {
		t.Errorf("Update() workout = %#v, want mapped update", captured)
	}
	if len(captured.Sets) != 1 || captured.Sets[0].Load != 8250 {
		t.Errorf("Update() sets = %#v, want mapped set", captured.Sets)
	}
}

func TestHandlerUpdateBadRequestAndNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(NewService(&handlerTestRepository{}))

	t.Run("invalid UUID", func(t *testing.T) {
		context, recorder := newHandlerTestContext(http.MethodPut, "/workouts/not-a-uuid", []byte(`{}`))
		context.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}
		handler.Update(context)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("Update() status = %d, want %d", recorder.Code, http.StatusBadRequest)
		}
	})

	t.Run("not found", func(t *testing.T) {
		id := uuid.New()
		repo := &handlerTestRepository{
			updateFn: func(context.Context, *Workout) error {
				return gorm.ErrRecordNotFound
			},
		}
		handler := NewHandler(NewService(repo))
		body := []byte(`{"user":"alice","title":"Updated","date":"2026-01-02T00:00:00Z","sets":[]}`)
		context, recorder := newHandlerTestContext(http.MethodPut, "/workouts/"+id.String(), body)
		context.Params = gin.Params{{Key: "id", Value: id.String()}}
		handler.Update(context)
		if recorder.Code != http.StatusNotFound {
			t.Errorf("Update() status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
	})
}

func TestHandlerDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)
	workoutID := uuid.New()
	repo := &handlerTestRepository{
		deleteFn: func(_ context.Context, id uuid.UUID) error {
			if id != workoutID {
				t.Errorf("Delete() id = %v, want %v", id, workoutID)
			}
			return nil
		},
	}
	handler := NewHandler(NewService(repo))
	context, recorder := newHandlerTestContext(http.MethodDelete, "/workouts/"+workoutID.String(), nil)
	context.Params = gin.Params{{Key: "id", Value: workoutID.String()}}

	handler.Delete(context)

	if recorder.Code != http.StatusNoContent {
		t.Errorf("Delete() status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

func TestHandlerDeleteBadRequestAndNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("invalid UUID", func(t *testing.T) {
		handler := NewHandler(NewService(&handlerTestRepository{}))
		context, recorder := newHandlerTestContext(http.MethodDelete, "/workouts/not-a-uuid", nil)
		context.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}
		handler.Delete(context)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("Delete() status = %d, want %d", recorder.Code, http.StatusBadRequest)
		}
	})

	t.Run("not found", func(t *testing.T) {
		id := uuid.New()
		repo := &handlerTestRepository{
			deleteFn: func(context.Context, uuid.UUID) error {
				return gorm.ErrRecordNotFound
			},
		}
		handler := NewHandler(NewService(repo))
		context, recorder := newHandlerTestContext(http.MethodDelete, "/workouts/"+id.String(), nil)
		context.Params = gin.Params{{Key: "id", Value: id.String()}}
		handler.Delete(context)
		if recorder.Code != http.StatusNotFound {
			t.Errorf("Delete() status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
	})
}

func TestHandlerHandleError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid title", err: ErrInvalidTitle, status: http.StatusBadRequest},
		{name: "invalid set", err: ErrInvalidSet, status: http.StatusBadRequest},
		{name: "no data", err: ErrNoData, status: http.StatusBadRequest},
		{name: "not found", err: gorm.ErrRecordNotFound, status: http.StatusNotFound},
		{name: "internal", err: errors.New("unexpected"), status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, recorder := newHandlerTestContext(http.MethodGet, "/", nil)

			NewHandler(nil).handleError(context, tt.err)

			if recorder.Code != tt.status {
				t.Errorf("handleError() status = %d, want %d", recorder.Code, tt.status)
			}
		})
	}
}
