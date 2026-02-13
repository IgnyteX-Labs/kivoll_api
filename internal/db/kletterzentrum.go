package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type KletterzentrumRecord struct {
	FetchedAt    time.Time `json:"fetched_at"`
	Overall      int       `json:"overall"`
	Seil         int       `json:"seil"`
	Boulder      int       `json:"boulder"`
	OpenSectors  int       `json:"open_sectors"`
	TotalSectors int       `json:"total_sectors"`
}

type KletterzentrumOccupancyStore struct {
	pool *pgxpool.Pool
}

func NewKletterzentrumOccupancyStore(pool *pgxpool.Pool) *KletterzentrumOccupancyStore {
	return &KletterzentrumOccupancyStore{pool: pool}
}

func (s *KletterzentrumOccupancyStore) List(
	ctx context.Context,
	start, end time.Time,
	limit int,
) ([]KletterzentrumRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT fetched_at, overall, seil, boulder, open_sectors, total_sectors
		FROM kletterzentrum_data
		WHERE fetched_at >= $1 AND fetched_at <= $2
		ORDER BY fetched_at ASC
		LIMIT $3
	`, start.Unix(), end.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]KletterzentrumRecord, 0)
	for rows.Next() {
		var record KletterzentrumRecord
		var fetchedAt int64
		if err := rows.Scan(&fetchedAt, &record.Overall, &record.Seil, &record.Boulder, &record.OpenSectors, &record.TotalSectors); err != nil {
			return nil, err
		}
		record.FetchedAt = time.Unix(fetchedAt, 0)
		records = append(records, record)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return records, nil
}

func (s *KletterzentrumOccupancyStore) Latest(ctx context.Context) (*KletterzentrumRecord, error) {
	var record KletterzentrumRecord
	var fetchedAt int64
	err := s.pool.QueryRow(ctx, `
		SELECT fetched_at, overall, seil, boulder, open_sectors, total_sectors
		FROM kletterzentrum_data
		ORDER BY fetched_at DESC
		LIMIT 1
	`).Scan(&fetchedAt, &record.Overall, &record.Seil, &record.Boulder, &record.OpenSectors, &record.TotalSectors)
	if err != nil {
		return nil, err
	}
	record.FetchedAt = time.Unix(fetchedAt, 0)
	return &record, nil
}
