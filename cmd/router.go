package cmd

import (
	"github.com/archetypon/e-roga/internal/workout"
	"github.com/gin-gonic/gin"
)

type IRouteBuilder interface {
	setWorkoutrouter(*workout.Handler)
	build() *gin.Engine
}

type RouterBuilder struct {
	router gin.Engine
	v1api  gin.RouterGroup
}

func newRouterBuilder() *RouterBuilder {
	return &RouterBuilder{
		router: *gin.Default(),
		v1api:  *gin.Default().Group("/api/v1"),
	}
}

func (routeBuilder *RouterBuilder) setWorkoutrouter(handler *workout.Handler) {

	api := routeBuilder.v1api
	{
		workouts := api.Group("/workouts")
		workouts.POST("", handler.Create)
		workouts.GET("/:id", handler.GetByID)
		workouts.GET("", handler.ListByUser)
		workouts.PUT("/:id", handler.Update)
		workouts.PATCH("/:id", handler.Update)
		workouts.DELETE("/:id", handler.Delete)
	}

}

func (r *RouterBuilder) build() *gin.Engine {
	return &r.router
}
