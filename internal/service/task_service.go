package service

import (
	"context"
	"errors"
	"time"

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

func (s *TaskService) CreateTask(ctx context.Context, title string, desc *string, projectID, assigneeID, userID string, dueDate *time.Time, priority domain.TaskPriority) (*domain.Task, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.ErrProjectNotFound
	}

	if project.OwnerID.String() != userID {
		return nil, domain.ErrUnauthorized
	}

	pUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, err
	}

	cUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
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
		Description: desc,
		Status:      domain.StatusTodo,
		ProjectID:   pUUID,
		AssigneeID:  aUUID,
		CreatorID:   cUUID,
		Priority:    priority,
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) GetProjectTasks(ctx context.Context, projectID, status, assignee string, page, limit int) ([]domain.Task, error) {
	return s.taskRepo.ListByProject(ctx, projectID, status, assignee, page, limit)
}

func (s *TaskService) UpdateTask(ctx context.Context, taskID string, req domain.UpdateTaskRequest, userID string) (*domain.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, domain.ErrTaskNotFound
	}

	project, err := s.projectRepo.GetByID(ctx, task.ProjectID.String())
	if err != nil {
		return nil, domain.ErrProjectNotFound
	}

	isOwner := project.OwnerID.String() == userID
	isAssignee := task.AssigneeID != nil && task.AssigneeID.String() == userID

	if !isOwner && !isAssignee {
		return nil, domain.ErrUnauthorized
	}

	return s.taskRepo.Update(ctx, taskID, req)
}

func (s *TaskService) DeleteTask(ctx context.Context, taskID, userID string) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return domain.ErrTaskNotFound
	}

	project, err := s.projectRepo.GetByID(ctx, task.ProjectID.String())
	if err != nil {
		return domain.ErrProjectNotFound
	}

	if project.OwnerID.String() != userID && task.CreatorID.String() != userID {
		return domain.ErrUnauthorized
	}

	return s.taskRepo.Delete(ctx, taskID)
}
