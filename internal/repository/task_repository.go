package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parvmalhotra/taskflow-parvmalhotra/internal/domain"
)

type PostgresTaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) domain.TaskRepository {
	return &PostgresTaskRepository{db: db}
}

func (r *PostgresTaskRepository) Create(ctx context.Context, t *domain.Task) error {
	query := `
		INSERT INTO tasks (title, description, status, project_id, assignee_id) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id, created_at`

	return r.db.QueryRow(ctx, query,
		t.Title, t.Description, t.Status, t.ProjectID, t.AssigneeID,
	).Scan(&t.ID, &t.CreatedAt)
}

func (r *PostgresTaskRepository) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	t := &domain.Task{}
	query := `SELECT id, title, description, status, project_id, assignee_id, created_at FROM tasks WHERE id = $1`
	err := r.db.QueryRow(ctx, query, id).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.ProjectID, &t.AssigneeID, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ListByProject implements optional filtering for status and assignee
func (r *PostgresTaskRepository) ListByProject(ctx context.Context, projectID string, status string, assignee string) ([]domain.Task, error) {
	query := `
		SELECT id, title, description, status, project_id, assignee_id, created_at 
		FROM tasks 
		WHERE project_id = $1 
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR assignee_id::text = $3)
		ORDER BY created_at ASC`

	rows, err := r.db.Query(ctx, query, projectID, status, assignee)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var tasks []domain.Task
	for rows.Next() {
		var t domain.Task
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.ProjectID, &t.AssigneeID, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (r *PostgresTaskRepository) Update(ctx context.Context, t *domain.Task) error {
	query := `
		UPDATE tasks 
		SET title = $1, description = $2, status = $3, assignee_id = $4 
		WHERE id = $5`

	result, err := r.db.Exec(ctx, query, t.Title, t.Description, t.Status, t.AssigneeID, t.ID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *PostgresTaskRepository) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus) error {
	query := `UPDATE tasks SET status = $1 WHERE id = $2`
	result, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *PostgresTaskRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}
