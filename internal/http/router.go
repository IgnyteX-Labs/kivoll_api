package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RouterFeatures struct {
	EnableAuthMiddleware     bool
	EnableDataKletterzentrum bool
	EnableDataPredictions    bool
	EnableJobs               bool
}

func NewRouterFeatures(
	enableAuthMiddleware bool,
	enableDataKletterzentrum bool,
	enableDataPredictions bool,
	enableJobs bool,
) *RouterFeatures {
	return &RouterFeatures{
		EnableJobs:               enableJobs,
		EnableAuthMiddleware:     enableAuthMiddleware,
		EnableDataKletterzentrum: enableDataKletterzentrum,
		EnableDataPredictions:    enableDataPredictions,
	}
}

func NewRouter(
	h *Handlers,
	authenticator Authenticator,
	routerFeatures *RouterFeatures,
) http.Handler {
	r := chi.NewRouter()

	r.Use(Recoverer)
	r.Use(RequestLogger)

	r.Get("/health", h.Health)
	r.Get("/overview", h.SystemOverview)
	r.Group(func(r chi.Router) {
		if routerFeatures.EnableAuthMiddleware {
			r.Use(AuthMiddleware(authenticator))
		}

		r.Route("/data", func(r chi.Router) {
			addIfFeatureFlagEnabled(
				r,
				routerFeatures.EnableDataKletterzentrum,
				"/kletterzentrum",
				h.KletterzentrumHistory,
			)
			addIfFeatureFlagEnabled(
				r,
				routerFeatures.EnableDataPredictions,
				"/predictions",
				h.LatestPrediction,
			)
		})
		if routerFeatures.EnableJobs {
			r.Route("/jobs", func(r chi.Router) {
				r.Post("/", h.CreateJob)
				r.Get("/{id}", h.GetJob)
				r.Get("/{id}/events", h.JobEvents)
				r.Post("/{id}/events", h.CreateJobEvent)
			})
		}
	})

	return r
}

func addIfFeatureFlagEnabled(r chi.Router, featureFlag bool, pattern string, h http.HandlerFunc) {
	if featureFlag {
		r.Get(pattern, h)
	} else {
		r.Get(pattern, func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Feature not enabled.", http.StatusNotImplemented)
		})
	}
}
