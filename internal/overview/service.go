package overview

import (
	"context"
	"time"

	"github.com/IgnyteX-Labs/kivoll_api/internal/db"
)

type Overview struct {
	Version              string                   `json:"version"`
	Commit               string                   `json:"commit"`
	BuildDate            string                   `json:"build_date"`
	GeneratedAt          time.Time                `json:"generated_at"`
	JobsByStatus         map[string]int           `json:"jobs_by_status"`
	LatestKletterzentrum *db.KletterzentrumRecord `json:"latest_kletterzentrum,omitempty"`
	LatestPrediction     *db.Prediction           `json:"latest_prediction,omitempty"`
}

type Service struct {
	jobs              *db.JobStore
	kletterzentrum    *db.KletterzentrumOccupancyStore
	prediction        *db.PredictionStore
	version           string
	commit            string
	buildDate         string
	enablePredictions bool
}

func NewService(
	jobs *db.JobStore,
	kletterzentrum *db.KletterzentrumOccupancyStore,
	prediction *db.PredictionStore,
	version string,
	commit string,
	buildDate string,
	enablePredictions bool,
) *Service {
	return &Service{
		jobs:              jobs,
		kletterzentrum:    kletterzentrum,
		prediction:        prediction,
		version:           version,
		commit:            commit,
		buildDate:         buildDate,
		enablePredictions: enablePredictions,
	}
}

func (s *Service) Get(ctx context.Context) (Overview, error) {
	counts, err := s.jobs.CountByStatus(ctx)
	if err != nil {
		return Overview{}, err
	}

	var latestKletterzentrum *db.KletterzentrumRecord
	if s.kletterzentrum != nil {
		latestKletterzentrum, _ = s.kletterzentrum.Latest(ctx)
	}

	var latestPrediction *db.Prediction
	if s.enablePredictions {
		if s.prediction != nil {
			latestPrediction, _ = s.prediction.Latest(ctx, "")
		}
	} else {
		latestPrediction = &db.Prediction{
			Kind:         "feature_disabled",
			Value:        0,
			PredictedFor: time.Now(),
			CreatedAt:    time.Now(),
		}
	}

	return Overview{
		Version:              s.version,
		GeneratedAt:          time.Now().UTC(),
		JobsByStatus:         counts,
		LatestKletterzentrum: latestKletterzentrum,
		LatestPrediction:     latestPrediction,
	}, nil
}
