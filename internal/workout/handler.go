package workout

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type WorkoutRequest struct {
	User          string              `json:"user" binding:"required"`
	Title         string              `json:"title" binding:"required"`
	WorkoutNumber uint16              `json:"workout_number"`
	Notes         string              `json:"notes"`
	Date          time.Time           `json:"date"`
	Sets          []WorkoutSetRequest `json:"sets"`
}

type WorkoutSetRequest struct {
	ID        uuid.UUID     `json:"id"`
	SetNumber uint8         `json:"set_number"`
	Reps      uint16        `json:"reps" binding:"required"`
	UoMType   UoMType       `json:"uom_type" binding:"required"`
	UoM       string        `json:"uom" binding:"required"`
	Load      string        `json:"load" binding:"required"`
	Rest      time.Duration `json:"rest" binding:"required"`
	Notes     string        `json:"notes"`
}

func (h *Handler) Create(c *gin.Context) {
	var req WorkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sets := make([]WorkoutSet, len(req.Sets))
	for i, s := range req.Sets {
		workoutSet, err := s.parse()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		sets[i] = workoutSet
	}

	created, err := h.service.CreateWorkout(c.Request.Context(), CreateWorkoutInput{
		User:          req.User,
		Title:         req.Title,
		WorkoutNumber: req.WorkoutNumber,
		Notes:         req.Notes,
		Date:          req.Date,
		Sets:          sets,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid workout id"})
		return
	}

	found, err := h.service.GetWorkout(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, found)
}

func (h *Handler) ListByUser(c *gin.Context) {

	var from time.Time
	var to time.Time
	var err error = nil

	user := strings.TrimSpace(c.Param("userId"))
	if user == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid user path param is required"})
		return
	}

	fromDate := strings.TrimSpace(c.Query("fromDate"))
	if fromDate != "" {
		from, err = time.Parse(time.DateOnly, fromDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
			return
		}
	}

	toDate := strings.TrimSpace(c.Query("toDate"))
	if toDate != "" {
		to, err = time.Parse(time.DateOnly, toDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		}
	}

	workouts, err := h.service.ListUserWorkoutsByDate(c.Request.Context(), user, from, to)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, workouts)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid workout id"})
		return
	}

	var req WorkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sets := make([]WorkoutSet, len(req.Sets))
	for i, s := range req.Sets {
		workoutSet, err := s.parse()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		sets[i] = workoutSet
	}

	updated, err := h.service.UpdateWorkout(c.Request.Context(), id, UpdateWorkoutInput{
		User:          req.User,
		Title:         req.Title,
		WorkoutNumber: req.WorkoutNumber,
		Notes:         req.Notes,
		Date:          req.Date,
		Sets:          sets,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid workout id"})
		return
	}

	if err := h.service.DeleteWorkout(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow()
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidTitle), errors.Is(err, ErrInvalidSet), errors.Is(err, ErrNoData):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "workout not found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
