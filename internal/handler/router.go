package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/config"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/middleware"
)

func RegisterRoutes(r *gin.Engine, cfg *config.Config, userH *UserHandler, projectH *ProjectHandler, taskH *TaskHandler) {
	r.GET("/health", func(c *gin.Context) {
		c.Status(200)
	})

	auth := r.Group("/auth")
	{
		auth.POST("/register", userH.Register)
		auth.POST("/login", userH.Login)
	}

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg))
	{
		// Projects
		p := api.Group("/projects")
		{
			p.POST("", projectH.Create)
			p.GET("", projectH.List)
			p.GET("/:id/stats", projectH.GetStats)
			p.PATCH("/:id", projectH.Update)
			p.DELETE("/:id", projectH.Delete)

			p.POST("/:id/tasks", taskH.Create)
			p.GET("/:id/tasks", taskH.List)
		}

		// Direct Task actions
		t := api.Group("/tasks")
		{
			t.PATCH("/:id", taskH.Update)
			t.DELETE("/:id", taskH.Delete)
		}
	}
}
