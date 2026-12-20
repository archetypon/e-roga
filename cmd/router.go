package cmd

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/archetypon/e-roga/internal/workout"
	"github.com/gin-gonic/gin"
)

type IRouteBuilder interface {
	setWorkoutrouter(*workout.Handler)
	build() *gin.Engine
}

type RouterBuilder struct {
	router *gin.Engine
	v1api  gin.RouterGroup
}

func NewRouterBuilder() *RouterBuilder {
	router := gin.Default()
	return &RouterBuilder{
		router: router,
		v1api:  *router.Group("/api/v1"),
	}
}

func (routeBuilder *RouterBuilder) SetWorkoutRouter(handler *workout.Handler) {

	api := routeBuilder.v1api
	{
		workouts := api.Group("/workouts")
		workouts.POST("", handler.Create)
		workouts.GET("/:id", handler.GetByID)
		workouts.PUT("/:id", handler.Update)
		workouts.PATCH("/:id", handler.Update)
		workouts.DELETE("/:id", handler.Delete)
	}
	userWorkouts := api.Group("/users/:userId/workouts")
	userWorkouts.GET("", handler.ListByUser)

}

func (routeBuilder *RouterBuilder) SetStaticRouter() {
	routeBuilder.setStaticRouter("./web/dist")
}

func (routeBuilder *RouterBuilder) setStaticRouter(staticRoot string) {
	staticFiles := gin.Dir(staticRoot, false)
	fileServer := http.FileServer(staticFiles)
	routeBuilder.router.NoRoute(func(c *gin.Context) {
		requestPath := c.Request.URL.Path
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		if requestPath == "/api" || strings.HasPrefix(requestPath, "/api/") {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		file, err := staticFiles.Open(requestPath)
		if err == nil {
			if closeErr := file.Close(); closeErr != nil {
				c.AbortWithStatus(http.StatusInternalServerError)
				return
			}
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		if !strings.Contains(c.GetHeader("Accept"), "text/html") ||
			strings.HasPrefix(requestPath, "/assets/") || filepath.Ext(requestPath) != "" {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		c.File(filepath.Join(staticRoot, "index.html"))
	})
}

func (r *RouterBuilder) Build() *gin.Engine {
	return r.router
}
