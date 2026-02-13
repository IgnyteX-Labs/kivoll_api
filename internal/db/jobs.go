package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Job struct {
	ID        uuid.UUID       `json:"id"`
	Type      string          `json:"type"`
	Status    string          `json:"status"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type JobEvent struct {
	ID        int64           `json:"id"`
	JobID     uuid.UUID       `json:"job_id"`
	Type      string          `json:"type"`
	Message   string          `json:"message,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type JobStore struct {
	pool *pgxpool.Pool
}

func NewJobStore(pool *pgxpool.Pool) *JobStore {
	return &JobStore{pool: pool}
}

func (s *JobStore) Create(
	ctx context.Context,
	jobType string,
	payload json.RawMessage,
) (Job, error) {
	id := uuid.New()
	var job Job
	err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs (id, type, status, payload, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, type, status, payload, created_at, updated_at
	`, id, jobType, "queued", payload).Scan(
		&job.ID, &job.Type, &job.Status, &job.Payload, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return Job{}, err
	}
	return job, nil
}

func (s *JobStore) Get(ctx context.Context, id uuid.UUID) (Job, error) {
	var job Job
	err := s.pool.QueryRow(ctx, `
		SELECT id, type, status, payload, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`, id).Scan(&job.ID, &job.Type, &job.Status, &job.Payload, &job.CreatedAt, &job.UpdatedAt)
	if err != nil {
		return Job{}, err
	}
	return job, nil
}

func (s *JobStore) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (Job, error) {
	var job Job
	err := s.pool.QueryRow(ctx, `
		UPDATE jobs
		SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, type, status, payload, created_at, updated_at
	`, id, status).Scan(
		&job.ID, &job.Type, &job.Status, &job.Payload, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return Job{}, err
	}
	return job, nil
}

func (s *JobStore) AddEvent(
	ctx context.Context,
	jobID uuid.UUID,
	eventType, message string,
	payload json.RawMessage,
) (JobEvent, error) {
	var event JobEvent
	err := s.pool.QueryRow(ctx, `
		INSERT INTO job_events (job_id, event_type, message, payload, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, job_id, event_type, message, payload, created_at
	`, jobID, eventType, message, payload).Scan(
		&event.ID, &event.JobID, &event.Type, &event.Message, &event.Payload, &event.CreatedAt,
	)
	if err != nil {
		return JobEvent{}, err
	}
	return event, nil
}

func (s *JobStore) ListEvents(ctx context.Context, jobID uuid.UUID) ([]JobEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, job_id, event_type, message, payload, created_at
		FROM job_events
		WHERE job_id = $1
		ORDER BY id ASC
	`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]JobEvent, 0)
	for rows.Next() {
		var event JobEvent
		if err := rows.Scan(&event.ID, &event.JobID, &event.Type, &event.Message, &event.Payload, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return events, nil
}

func (s *JobStore) CountByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT status, COUNT(*)
		FROM jobs
		GROUP BY status
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[status] = count
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return counts, nil
}

func IsNotFound(err error) bool {
	return err != nil && err == pgx.ErrNoRows
}

type NotFoundError struct {
	Entity string
	ID     any
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("%s %v not found", e.Entity, e.ID)
}

func ErrNotFound(entity string, id any) error {
	return NotFoundError{Entity: entity, ID: id}
}

func IsNotFoundError(err error) bool {
	_, ok := err.(NotFoundError)
	return ok
}
