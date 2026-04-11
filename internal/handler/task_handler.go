package handler

import (
	"errors"
	"net/http"
	"strconv"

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

func (h *TaskHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(string)
	projectID := c.Param("id")

	var req domain.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	var priority domain.TaskPriority
	if req.Priority != nil {
		priority = domain.TaskPriority(*req.Priority)
	} else {
		priority = domain.PriorityLow
	}

	task, err := h.service.CreateTask(c.Request.Context(), req.Title, req.Description, projectID, req.AssigneeID, userID, req.DueDate, priority)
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

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	status := c.Query("status")
	assignee := c.Query("assignee")

	tasks, err := h.service.GetProjectTasks(c.Request.Context(), projectID, status, assignee, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  tasks,
		"page":  page,
		"limit": limit,
	})
}

func (h *TaskHandler) Update(c *gin.Context) {
	userID := c.MustGet("user_id").(string)
	taskID := c.Param("id")

	var req domain.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	task, err := h.service.UpdateTask(c.Request.Context(), taskID, req, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthorized) {
			c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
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
