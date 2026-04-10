package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/config"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/middleware"
)

// RegisterRoutes organizes all the endpoints for the application
func RegisterRoutes(r *gin.Engine, cfg *config.Config, userH *UserHandler, projectH *ProjectHandler, taskH *TaskHandler) {
	// Public Health Check
	r.GET("/health", func(c *gin.Context) {
		c.Status(200)
	})

	// Auth Group (Public)
	auth := r.Group("/auth")
	{
		auth.POST("/register", userH.Register)
		auth.POST("/login", userH.Login)
	}

	// API Group (Protected)
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg))
	{
		// Projects
		p := api.Group("/projects")
		{
			p.POST("", projectH.Create)
			p.GET("", projectH.List)
			p.PUT("/:id", projectH.Update)
			p.DELETE("/:id", projectH.Delete)

			// Tasks (Nested under a project)
			p.POST("/:id/tasks", taskH.Create)
			p.GET("/:id/tasks", taskH.List)
		}

		// Direct Task actions
		t := api.Group("/tasks")
		{
			t.PATCH("/:id/status", taskH.UpdateStatus)
			t.DELETE("/:id", taskH.Delete)
		}
	}
}
