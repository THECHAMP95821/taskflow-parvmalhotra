package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/domain"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/service"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(s *service.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

type CreateTaskRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	AssigneeID  string  `json:"assignee_id"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *TaskHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(string)
	projectID := c.Param("id")

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), req.Title, req.Description, projectID, req.AssigneeID, userID)
	if err != nil {
		if err == domain.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"error": "only project owners can create tasks"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *TaskHandler) List(c *gin.Context) {
	projectID := c.Param("id")

	// Extraction of Query Parameters for filtering
	status := c.Query("status")
	assignee := c.Query("assignee")

	tasks, err := h.service.GetProjectTasks(c.Request.Context(), projectID, status, assignee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	userID := c.MustGet("user_id").(string)
	taskID := c.Param("id")

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	err := h.service.UpdateTaskStatus(c.Request.Context(), taskID, req.Status, userID)
	if err != nil {
		if err == domain.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized to update this task"})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "status updated successfully"})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	userID := c.MustGet("user_id").(string)
	taskID := c.Param("id")

	if err := h.service.DeleteTask(c.Request.Context(), taskID, userID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "only project owners can delete tasks"})
		return
	}

	c.Status(http.StatusNoContent)
}
