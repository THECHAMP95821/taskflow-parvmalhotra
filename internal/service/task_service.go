package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/domain"
)

type TaskService struct {
	taskRepo    domain.TaskRepository
	projectRepo domain.ProjectRepository
}

func NewTaskService(tr domain.TaskRepository, pr domain.ProjectRepository) *TaskService {
	return &TaskService{
		taskRepo:    tr,
		projectRepo: pr,
	}
}

// CreateTask now accepts desc as *string to match the domain.Task struct
func (s *TaskService) CreateTask(ctx context.Context, title string, desc *string, projectID, assigneeID, userID string) (*domain.Task, error) {
	// 1. Security Check: Only the project owner can add tasks
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.ErrProjectNotFound
	}

	if project.OwnerID.String() != userID {
		return nil, domain.ErrUnauthorized
	}

	// 2. Prepare Task Object
	pUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, err
	}

	var aUUID *uuid.UUID
	if assigneeID != "" {
		parsed, err := uuid.Parse(assigneeID)
		if err == nil {
			aUUID = &parsed
		}
	}

	task := &domain.Task{
		Title:       title,
		Description: desc,              // Matches *string type
		Status:      domain.StatusTodo, // Default
		ProjectID:   pUUID,
		AssigneeID:  aUUID,
	}

	// 3. Save to Repository
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) GetProjectTasks(ctx context.Context, projectID, status, assignee string) ([]domain.Task, error) {
	// We pass the filters directly to the repo
	return s.taskRepo.ListByProject(ctx, projectID, status, assignee)
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, taskID, status, userID string) error {
	// 1. Fetch Task to find associated project
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return domain.ErrTaskNotFound
	}

	// 2. Fetch Project to check ownership
	project, err := s.projectRepo.GetByID(ctx, task.ProjectID.String())
	if err != nil {
		return domain.ErrProjectNotFound
	}

	// 3. Logic: Only owner or assignee can change status
	isOwner := project.OwnerID.String() == userID
	isAssignee := task.AssigneeID != nil && task.AssigneeID.String() == userID

	if !isOwner && !isAssignee {
		return domain.ErrUnauthorized
	}

	return s.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatus(status))
}

func (s *TaskService) DeleteTask(ctx context.Context, taskID, userID string) error {
	// 1. Fetch Task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return domain.ErrTaskNotFound
	}

	// 2. Fetch Project
	project, err := s.projectRepo.GetByID(ctx, task.ProjectID.String())
	if err != nil {
		return domain.ErrProjectNotFound
	}

	// 3. Authorization: Only owner can delete tasks from their project
	if project.OwnerID.String() != userID {
		return nil // Or return domain.ErrUnauthorized
	}

	return s.taskRepo.Delete(ctx, taskID)
}
