package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Prediction struct {
	Kind         string    `json:"kind"`
	Value        float64   `json:"value"`
	PredictedFor time.Time `json:"predicted_for"`
	CreatedAt    time.Time `json:"created_at"`
}

type PredictionStore struct {
	pool *pgxpool.Pool
}

func NewPredictionStore(pool *pgxpool.Pool) *PredictionStore {
	return &PredictionStore{pool: pool}
}

func (s *PredictionStore) Latest(ctx context.Context, kind string) (*Prediction, error) {
	var pred Prediction
	if kind == "" {
		err := s.pool.QueryRow(ctx, `
			SELECT kind, value, predicted_for, created_at
			FROM predictions
			ORDER BY created_at DESC
			LIMIT 1
		`).Scan(&pred.Kind, &pred.Value, &pred.PredictedFor, &pred.CreatedAt)
		if err != nil {
			return nil, err
		}
		return &pred, nil
	}

	err := s.pool.QueryRow(ctx, `
		SELECT kind, value, predicted_for, created_at
		FROM predictions
		WHERE kind = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, kind).Scan(&pred.Kind, &pred.Value, &pred.PredictedFor, &pred.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &pred, nil
}
