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

func (r *PostgresProjectRepository) ListByUser(ctx context.Context, userID string, page, limit int) ([]domain.Project, error) {
	offset := (page - 1) * limit
	query := `
       SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
       FROM projects p
       LEFT JOIN tasks t ON p.id = t.project_id
       WHERE p.owner_id = $1 OR t.assignee_id = $1
       ORDER BY p.created_at DESC
       LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, userID, limit, offset)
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

	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}

func (r *PostgresProjectRepository) GetProjectStats(ctx context.Context, projectID string) (*domain.ProjectStats, error) {
	stats := &domain.ProjectStats{
		StatusCounts:   make(map[string]int),
		AssigneeCounts: make(map[string]int),
	}

	statusQuery := `
		SELECT status, COUNT(*) 
		FROM tasks 
		WHERE project_id = $1::uuid 
		GROUP BY status`

	rows, err := r.db.Query(ctx, statusQuery, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats.StatusCounts[status] = count
	}

	assigneeQuery := `
		SELECT COALESCE(u.name, 'Unassigned'), COUNT(t.id) 
		FROM tasks t 
		LEFT JOIN users u ON t.assignee_id = u.id 
		WHERE t.project_id = $1::uuid 
		GROUP BY u.name`

	rows, err = r.db.Query(ctx, assigneeQuery, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var count int
		if err := rows.Scan(&name, &count); err != nil {
			return nil, err
		}
		stats.AssigneeCounts[name] = count
	}

	return stats, nil
}
