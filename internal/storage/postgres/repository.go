package postgres

import (
	"context"
	"fmt"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	//"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	//"github.com/google/uuid"
	"taskforge/internal/task"
)

type Repository struct{
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository{
	return &Repository{
		pool: pool,
	}
}

func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error){
	pool, err := pgxpool.New(ctx,databaseURL)
	if err != nil {
		return nil, fmt.Errorf("pool create error: %w", err)
	}

	if err := pool.Ping(ctx); err!=nil{
		pool.Close()
		return nil, fmt.Errorf("pool ping error: %w", err)
	}
	return pool, nil
}

func (r *Repository) Post(ctx context.Context, tsk task.PostInput) (task.Task, error){
	query := `
		INSERT INTO public.tasks (report_type, parameters, status)
		VALUES ($1, $2, $3)
		RETURNING id, report_type, parameters, status, result, error, attempts, created_at, started_at, finished_at, lease_until, lease_token
	`
	posted, err := scanTask(r.pool.QueryRow(ctx, query,
		tsk.ReportType,
		tsk.Parameters,
		"pending",
		))
	if err!= nil{
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505"{
			return task.Task{}, task.ErrTaskAlreadyExist
		}
		return task.Task{}, fmt.Errorf("post task error in postgres: %w", err)
	}
	return posted, nil
}

func (r *Repository) Update(ctx context.Context, tsk task.Task) (task.Task, error){
	query := `
	UPDATE public.tasks
	SET
		report_type = $2,
		parameters  = $3,
		status      = $4,
		result      = $5,
		error       = $6,
		attempts    = $7,
		created_at  = $8,
		started_at  = $9,
		finished_at = $10,
		lease_until = $11,
		lease_token = $12
	WHERE id = $1
		AND lease_until = $11
		AND lease_token = $12
		AND lease_until > clock_timestamp()
	RETURNING id, report_type, parameters, status, result, error, attempts, created_at, started_at, finished_at, lease_until, lease_token
`

	updated, err := scanTask(r.pool.QueryRow(ctx, query,
		tsk.ID,
		tsk.Report_type,
		tsk.Parameters,
		tsk.Status,
		tsk.Result,
		tsk.Error,
		tsk.Attempts,
		tsk.Created_at,
		tsk.Started_at,
		tsk.Finished_at,
		tsk.Lease_until,
		tsk.Lease_token,
		))
	if err!= nil{
		return task.Task{}, fmt.Errorf("update task error in postgres: %w", err)
	}
	return updated, nil
}

func (r *Repository) ReportTask(ctx context.Context) (task.Task,error){
	query := `
		WITH next_task AS (
			SELECT id
			FROM tasks
			WHERE (status = 'pending' AND attempts < 100) OR (status = 'running' AND lease_until < now() AND attempts < 100)
			ORDER BY created_at ASC, id ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE tasks
		SET status = 'running',
			started_at = now(),
			lease_token = gen_random_uuid(),
			attempts = attempts + 1,
			lease_until = now() + interval '30 seconds'
		FROM next_task
		WHERE tasks.id = next_task.id
		RETURNING tasks.*;
	`
	t, err := scanTask(r.pool.QueryRow(ctx, query))
	if err!= nil{
		if errors.Is(err, pgx.ErrNoRows){
			return task.Task{}, task.ErrNoFindTaskPending
		}
		return task.Task{}, fmt.Errorf("get task error in postgres: %w", err)
	}
	return t, nil
}

func (r *Repository) Get(ctx context.Context, ID string) (task.Task, error){
	query := `
		SELECT id, report_type, parameters, status, result, error, attempts, created_at, started_at, finished_at, lease_until, lease_token
		FROM public.tasks
		WHERE id = $1
	`
	t, err := scanTask(r.pool.QueryRow(ctx, query, ID))
	if err!= nil{
		if errors.Is(err, pgx.ErrNoRows){
			return task.Task{}, task.ErrTaskNotFound
		}
		return task.Task{}, fmt.Errorf("get task error in postgres: %w", err)
	}
	return t, nil
}

func scanTask(row pgx.Row) (task.Task, error){
	var t task.Task
	err := row.Scan(
		&t.ID,
		&t.Report_type,
		&t.Parameters,
		&t.Status,
		&t.Result,
		&t.Error,
		&t.Attempts,
		&t.Created_at,
		&t.Started_at,
		&t.Finished_at,
		&t.Lease_until,
		&t.Lease_token,
	)
	if err!=nil{
		return task.Task{},err
	}
	return t,nil
}