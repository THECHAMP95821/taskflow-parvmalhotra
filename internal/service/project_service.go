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

func (s *ProjectService) GetUserProjects(ctx context.Context, userID string, page, limit int) ([]domain.Project, error) {
	return s.repo.ListByUser(ctx, userID, page, limit)
}

func (s *ProjectService) UpdateProject(ctx context.Context, projectID string, userID string, name *string, description *string) (*domain.Project, error) {
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.ErrProjectNotFound
	}

	if project.OwnerID.String() != userID {
		return nil, domain.ErrUnauthorized
	}

	if name != nil {
		project.Name = *name
	}
	if description != nil {
		project.Description = description
	}

	if err := s.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *ProjectService) DeleteProject(ctx context.Context, projectID, userID string) error {
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return domain.ErrProjectNotFound
	}

	if project.OwnerID.String() != userID {
		return domain.ErrUnauthorized
	}

	return s.repo.Delete(ctx, projectID)
}

func (s *ProjectService) GetProjectStats(ctx context.Context, projectID string, userID string) (*domain.ProjectStats, error) {
	_, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.ErrProjectNotFound
	}

	return s.repo.GetProjectStats(ctx, projectID)
}
