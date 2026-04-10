package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/domain"
)

type PostgresProjectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) domain.ProjectRepository {
	return &PostgresProjectRepository{db: db}
}

func (r *PostgresProjectRepository) Create(ctx context.Context, p *domain.Project) error {
	query := `INSERT INTO projects (name, description, owner_id) VALUES ($1, $2, $3) RETURNING id, created_at`
	return r.db.QueryRow(ctx, query, p.Name, p.Description, p.OwnerID).Scan(&p.ID, &p.CreatedAt)
}

func (r *PostgresProjectRepository) ListByUser(ctx context.Context, userID string) ([]domain.Project, error) {
	// Senior SQL: Find projects owned by user OR where user is assigned a task
	query := `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		LEFT JOIN tasks t ON p.id = t.project_id
		WHERE p.owner_id = $1 OR t.assignee_id = $1
		ORDER BY p.created_at DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []domain.Project
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *PostgresProjectRepository) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	p := &domain.Project{}
	query := `SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`
	err := r.db.QueryRow(ctx, query, id).Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PostgresProjectRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	return err
}

func (r *PostgresProjectRepository) Update(ctx context.Context, p *domain.Project) error {
	query := `
		UPDATE projects 
		SET name = $1, description = $2 
		WHERE id = $3`

	result, err := r.db.Exec(ctx, query, p.Name, p.Description, p.ID)
	if err != nil {
		return err
	}

	// Check if the project actually existed to be updated
	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound // We should define this in domain/errors.go
	}

	return nil
}
