package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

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
		INSERT INTO tasks (title, description, status, project_id, assignee_id, creator_id) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		RETURNING id, created_at`

	return r.db.QueryRow(ctx, query,
		t.Title, t.Description, t.Status, t.ProjectID, t.AssigneeID, t.CreatorID,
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

func (r *PostgresTaskRepository) ListByProject(ctx context.Context, projectID string, status string, assignee string, page, limit int) ([]domain.Task, error) {
	offset := (page - 1) * limit

	query := `
        SELECT id, title, description, status, priority, due_date, project_id, assignee_id, creator_id, created_at 
        FROM tasks 
        WHERE project_id = $1::uuid`

	args := []interface{}{projectID}
	argID := 2

	// 2. Add Optional WHERE filters
	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argID)
		args = append(args, status)
		argID++
	}

	if assignee != "" {
		query += fmt.Sprintf(" AND assignee_id::text = $%d", argID)
		args = append(args, assignee)
		argID++
	}

	// 3. Add ORDER BY (Must be before LIMIT)
	query += " ORDER BY created_at ASC"

	// 4. Add LIMIT and OFFSET (At the very end)
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argID, argID+1)
	args = append(args, limit, offset)

	// 5. Execute
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	var tasks []domain.Task
	for rows.Next() {
		var t domain.Task
		err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.DueDate, &t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func (r *PostgresTaskRepository) Update(ctx context.Context, id string, req domain.UpdateTaskRequest) (*domain.Task, error) {
	var setClauses []string
	var args []interface{}
	argID := 1

	addField := func(columnName string, value interface{}) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", columnName, argID))
		args = append(args, value)
		argID++
	}

	if req.Title != nil {
		addField("title", *req.Title)
	}
	if req.Description != nil {
		addField("description", *req.Description)
	}
	if req.Status != nil {
		addField("status", *req.Status)
	}
	if req.Priority != nil {
		addField("priority", *req.Priority)
	}
	if req.DueDate != nil {
		addField("due_date", *req.DueDate)
	}
	if req.AssigneeID != nil {
		addField("assignee_id", *req.AssigneeID)
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	query := fmt.Sprintf(`
        UPDATE tasks 
        SET %s 
        WHERE id = $%d 
        RETURNING id, title, description, status, priority, due_date, project_id, assignee_id, creator_id, created_at`,
		strings.Join(setClauses, ", "),
		argID,
	)
	args = append(args, id)

	updatedTask := &domain.Task{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Status,
		&updatedTask.Priority, &updatedTask.DueDate, &updatedTask.ProjectID,
		&updatedTask.AssigneeID, &updatedTask.CreatorID, &updatedTask.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrTaskNotFound
		}
		return nil, err
	}

	return updatedTask, nil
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
