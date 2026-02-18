package repository

import (
	"context"
	"errors"
	"todo-backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func (r *PostgresRepo) CreateTodo(ctx context.Context, t *model.Todo) error {
	sql := `INSERT INTO todos (Id,Title, Description, Is_Done, Is_Archive) VALUES ($1,$2,$3,$4,$5,$6)`

	if t.ID == "" {
		return errors.New("Id Must Be Provided")
	}

	_, err := r.pool.Exec(ctx, sql, t.ID, t.Title, t.Description, t.IsDone, t.IsArchive)
	return err
}

func (r *PostgresRepo) GetTodo(ctx context.Context, id string) (*model.Todo, error) {
	sql := `SELECT Id,Title,Description,Is_Done,Is_Archive FROM todos WHERE Id =$1`

	if id == "" {
		return nil, errors.New("Id Must Be Provided")
	}
	t := &model.Todo{}
	err := r.pool.QueryRow(ctx, sql, id).Scan(&t.ID, &t.Title, &t.Description, &t.IsDone, &t.IsArchive)
	if err != nil {
		return nil, err
	}
	return t, nil

}

func (r *PostgresRepo) ListTodo(ctx context.Context) ([]*model.Todo, error) {
	sql := `SELECT Id, Title, Description, Is_Done, Is_Archive FROM todos`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	var res []*model.Todo
	for rows.Next() {
		t := &model.Todo{}
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.IsDone, &t.IsArchive); err != nil {
			return nil, err
		}
		res = append(res, t)
	}
	return res, nil
}

func (r *PostgresRepo) UpdateTodo(ctx context.Context, t *model.Todo) error {
	sql := `UPDATE todos SET Title=$2, Description=$3, Is_Done=$4, Is_Archive =$5 WHERE Id=$1`

	_, err := r.pool.Exec(ctx, sql, t.ID, t.Title, t.Description, t.IsDone, t.IsArchive)
	return err
}

func (r *PostgresRepo) DeleteTodo(ctx context.Context, id string) error {
	sql := `DELETE FROM todos WHERE id=$1`
	_, err := r.pool.Exec(ctx, sql, id)
	return err
}
