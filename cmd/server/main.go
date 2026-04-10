package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/config"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/handler"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/repository"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.LoadConfig()

	dbPool, err := repository.NewPostgresPool(cfg.DBConnStr)
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	userRepo := repository.NewUserRepository(dbPool)
	projectRepo := repository.NewProjectRepository(dbPool)
	taskRepo := repository.NewTaskRepository(dbPool) // Added TaskRepo

	authSvc := service.NewAuthService(userRepo, cfg)
	projectSvc := service.NewProjectService(projectRepo)
	taskSvc := service.NewTaskService(taskRepo, projectRepo) // Added TaskSvc (depends on both repos)

	userH := handler.NewUserHandler(authSvc)
	projectH := handler.NewProjectHandler(projectSvc)
	taskH := handler.NewTaskHandler(taskSvc) // Added TaskHandler

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	handler.RegisterRoutes(r, cfg, userH, projectH, taskH)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server crash", "error", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("🚀 TaskFlow server is live on port %s\n", cfg.Port)

	// Shutdown handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Forced shutdown", "error", err)
	}
	slog.Info("Server exited.")
}
