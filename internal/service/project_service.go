package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/domain"
)

type ProjectService struct {
	repo domain.ProjectRepository
}

func NewProjectService(repo domain.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) CreateProject(ctx context.Context, name string, description *string, ownerID string) (*domain.Project, error) {
	ownerUUID, err := uuid.Parse(ownerID)
	if err != nil {
		return nil, err
	}

	project := &domain.Project{
		Name:        name,
		Description: description,
		OwnerID:     ownerUUID,
	}

	if err := s.repo.Create(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *ProjectService) GetUserProjects(ctx context.Context, userID string) ([]domain.Project, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *ProjectService) UpdateProject(ctx context.Context, projectID, userID, name string, description *string) (*domain.Project, error) {
	// 1. Fetch the project first to check ownership
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.ErrProjectNotFound
	}

	// 2. Ownership check: Only the owner can update
	if project.OwnerID.String() != userID {
		return nil, domain.ErrUnauthorized
	}

	// 3. Update fields
	project.Name = name
	project.Description = description

	if err := s.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *ProjectService) DeleteProject(ctx context.Context, projectID, userID string) error {
	// 1. Fetch the project first to check ownership
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return domain.ErrProjectNotFound
	}

	// 2. Ownership check: Only the owner can delete
	if project.OwnerID.String() != userID {
		return domain.ErrUnauthorized
	}

	return s.repo.Delete(ctx, projectID)
}
