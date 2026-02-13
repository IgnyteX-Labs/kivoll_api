package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/IgnyteX-Labs/kivoll_api/internal/db"
	"github.com/google/uuid"
)

type Job struct {
	ID        uuid.UUID       `json:"id"`
	Type      string          `json:"type"`
	Status    string          `json:"status"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type Event struct {
	ID        int64           `json:"id"`
	JobID     uuid.UUID       `json:"job_id"`
	Type      string          `json:"type"`
	Message   string          `json:"message,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type Service struct {
	store  *db.JobStore
	exec   Executor
	broker *Broker
	clock  func() time.Time
}

func NewService(store *db.JobStore, exec Executor, broker *Broker) *Service {
	if exec == nil {
		exec = NoopExecutor{}
	}
	if broker == nil {
		broker = NewBroker()
	}
	return &Service{
		store:  store,
		exec:   exec,
		broker: broker,
		clock:  time.Now,
	}
}

func (s *Service) Create(ctx context.Context, jobType string, payload json.RawMessage) (Job, error) {
	if jobType == "" {
		return Job{}, errors.New("job type is required")
	}

	job, err := s.store.Create(ctx, jobType, payload)
	if err != nil {
		return Job{}, err
	}

	event, err := s.store.AddEvent(ctx, job.ID, "queued", "job queued", payload)
	if err != nil {
		return Job{}, err
	}
	s.broker.Publish(job.ID, toEvent(event))

	go s.dispatch(job)

	return toJob(job), nil
}

func (s *Service) dispatch(job db.Job) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.exec.Execute(ctx, toJob(job)); err != nil {
		s.handleDispatchFailure(job.ID, err)
		return
	}

	updated, err := s.store.UpdateStatus(ctx, job.ID, "dispatched")
	if err != nil {
		return
	}

	event, err := s.store.AddEvent(ctx, job.ID, "dispatched", "job dispatched", nil)
	if err != nil {
		return
	}
	_ = updated
	_ = event
	s.broker.Publish(job.ID, toEvent(event))
}

func (s *Service) handleDispatchFailure(jobID uuid.UUID, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, _ = s.store.UpdateStatus(ctx, jobID, "failed")
	event, eventErr := s.store.AddEvent(ctx, jobID, "failed", err.Error(), nil)
	if eventErr == nil {
		s.broker.Publish(jobID, toEvent(event))
	}
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (Job, error) {
	job, err := s.store.Get(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return Job{}, db.ErrNotFound("job", id)
		}
		return Job{}, err
	}
	return toJob(job), nil
}

func (s *Service) AddEvent(ctx context.Context, jobID uuid.UUID, eventType, message, status string, payload json.RawMessage) (Event, error) {
	if eventType == "" {
		return Event{}, errors.New("event type is required")
	}

	if status != "" {
		if _, err := s.store.UpdateStatus(ctx, jobID, status); err != nil {
			return Event{}, err
		}
	}

	event, err := s.store.AddEvent(ctx, jobID, eventType, message, payload)
	if err != nil {
		return Event{}, err
	}
	converted := toEvent(event)
	s.broker.Publish(jobID, converted)
	return converted, nil
}

func (s *Service) ListEvents(ctx context.Context, jobID uuid.UUID) ([]Event, error) {
	events, err := s.store.ListEvents(ctx, jobID)
	if err != nil {
		return nil, err
	}
	result := make([]Event, 0, len(events))
	for _, event := range events {
		result = append(result, toEvent(event))
	}
	return result, nil
}

func (s *Service) Subscribe(jobID uuid.UUID) (uuid.UUID, <-chan Event) {
	return s.broker.Subscribe(jobID, 16)
}

func (s *Service) Unsubscribe(jobID, subID uuid.UUID) {
	s.broker.Unsubscribe(jobID, subID)
}

func toJob(job db.Job) Job {
	return Job{
		ID:        job.ID,
		Type:      job.Type,
		Status:    job.Status,
		Payload:   job.Payload,
		CreatedAt: job.CreatedAt,
		UpdatedAt: job.UpdatedAt,
	}
}

func toEvent(event db.JobEvent) Event {
	return Event{
		ID:        event.ID,
		JobID:     event.JobID,
		Type:      event.Type,
		Message:   event.Message,
		Payload:   event.Payload,
		CreatedAt: event.CreatedAt,
	}
}

func (s *Service) ValidateJobID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid job id")
	}
	return parsed, nil
}
