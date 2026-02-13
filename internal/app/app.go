package app

import (
	"context"
	"net/http"

	"github.com/IgnyteX-Labs/kivoll_api/internal/db"
	api "github.com/IgnyteX-Labs/kivoll_api/internal/http"
	"github.com/IgnyteX-Labs/kivoll_api/internal/jobs"
	"github.com/IgnyteX-Labs/kivoll_api/internal/overview"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Router http.Handler
	DB     *pgxpool.Pool
}

func New(ctx context.Context, cfg Config, featureConfig Features) (*App, error) {
	jobDbPool, err := db.New(ctx, cfg.PostgresURL, "jobs_db")
	if err != nil {
		return nil, err
	}
	jobStore := db.NewJobStore(jobDbPool)

	workerDbPool, err := db.New(ctx, cfg.PostgresURL, "worker_db")
	if err != nil {
		return nil, err
	}
	kletterzentrumStore := db.NewKletterzentrumOccupancyStore(workerDbPool)

	predictionDbPool, err := db.New(ctx, cfg.PostgresURL, "prediction_db")
	if err != nil {
		return nil, err
	}
	predictionStore := db.NewPredictionStore(predictionDbPool)

	executor := jobs.HTTPExecutor{
		URL:       cfg.JobExecutorURL,
		AuthToken: cfg.JobExecutorToken,
	}
	jobService := jobs.NewService(jobStore, executor, jobs.NewBroker())

	overviewService := overview.NewService(
		jobStore,
		kletterzentrumStore,
		predictionStore,
		cfg.Version,
		cfg.Commit,
		cfg.BuildDate,
		featureConfig.EnableOverviewPredictions,
	)

	handlers := api.NewHandlers(jobService,
		kletterzentrumStore, predictionStore, overviewService)

	authenticator := api.NewAuthentikClient(
		cfg.AuthentikIntrospectionURL,
		cfg.AuthentikClientID,
		cfg.AuthentikClientSecret,
	)

	routerConfig := api.NewRouterFeatures(
		featureConfig.EnableAuthMiddleware,
		featureConfig.EnableDataKletterzentrum,
		featureConfig.EnableDataPredictions,
		featureConfig.EnableJobs,
	)
	router := api.NewRouter(handlers, authenticator, routerConfig)

	return &App{
		Router: router,
		DB:     jobDbPool,
	}, nil
}
