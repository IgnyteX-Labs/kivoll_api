package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/IgnyteX-Labs/kivoll_api/internal/db"
	"github.com/IgnyteX-Labs/kivoll_api/internal/jobs"
	"github.com/IgnyteX-Labs/kivoll_api/internal/overview"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handlers struct {
	jobs           *jobs.Service
	kletterzentrum *db.KletterzentrumOccupancyStore
	predict        *db.PredictionStore
	overview       *overview.Service
}

func NewHandlers(
	jobService *jobs.Service,
	kletterzentrum *db.KletterzentrumOccupancyStore,
	prediction *db.PredictionStore,
	overviewService *overview.Service,
) *Handlers {
	return &Handlers{
		jobs:           jobService,
		kletterzentrum: kletterzentrum,
		predict:        prediction,
		overview:       overviewService,
	}
}

// Health godoc
//
//	@Summary	Health check
//	@Tags		system
//	@Produce	json
//	@Success	200	{object}	HealthResponse
//	@Router		/health [get]
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// CreateJob godoc
//
//	@Summary		Create a new job
//	@Description	Create a job that will be dispatched to the external executor.
//	@Tags			jobs
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateJobRequest	true	"Job request"
//	@Success		201		{object}	jobs.Job
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/jobs [post]
type createJobRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func (h *Handlers) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req createJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	job, err := h.jobs.Create(r.Context(), req.Type, req.Payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, job)
}

// GetJob godoc
//
//	@Summary	Get a job by ID
//	@Tags		jobs
//	@Produce	json
//	@Param		id	path		string	true	"Job ID"
//	@Success	200	{object}	jobs.Job
//	@Failure	400	{object}	ErrorResponse
//	@Failure	404	{object}	ErrorResponse
//	@Failure	500	{object}	ErrorResponse
//	@Router		/jobs/{id} [get]
func (h *Handlers) GetJob(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	job, err := h.jobs.Get(r.Context(), id)
	if err != nil {
		if db.IsNotFoundError(err) {
			writeError(w, http.StatusNotFound, "job not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch job")
		return
	}
	writeJSON(w, http.StatusOK, job)
}

// CreateJobEvent godoc
//
//	@Summary		Append a job event
//	@Description	Append an event and optionally update job status.
//	@Tags			jobs
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"Job ID"
//	@Param			request	body		CreateJobEventRequest	true	"Event request"
//	@Success		201		{object}	jobs.Event
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/jobs/{id}/events [post]
type createEventRequest struct {
	Type    string          `json:"type"`
	Message string          `json:"message,omitempty"`
	Status  string          `json:"status,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func (h *Handlers) CreateJobEvent(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	event, err := h.jobs.AddEvent(r.Context(), id, req.Type, req.Message, req.Status, req.Payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, event)
}

// JobEvents godoc
//
//	@Summary		Stream job events
//	@Description	Streams job events as server-sent events (SSE).
//	@Tags			jobs
//	@Produce		text/event-stream
//	@Param			id	path		string	true	"Job ID"
//	@Success		200	{string}	string	"SSE stream"
//	@Failure		400	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/jobs/{id}/events [get]
func (h *Handlers) JobEvents(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	events, err := h.jobs.ListEvents(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load events")
		return
	}

	for _, event := range events {
		writeSSE(w, "job_event", event)
	}
	flusher.Flush()

	subID, ch := h.jobs.Subscribe(id)
	defer h.jobs.Unsubscribe(id, subID)

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-ch:
			writeSSE(w, "job_event", event)
			flusher.Flush()
		case <-ticker.C:
			_, _ = w.Write([]byte(": keep-alive\n\n"))
			flusher.Flush()
		}
	}
}

// SystemOverview godoc
//
//	@Summary	Get system overview
//	@Tags		overview
//	@Produce	json
//	@Success	200	{object}	overview.Overview
//	@Failure	503	{object}	ErrorResponse
//	@Failure	500	{object}	ErrorResponse
//	@Router		/overview [get]
func (h *Handlers) SystemOverview(w http.ResponseWriter, r *http.Request) {
	if h.overview == nil {
		writeError(w, http.StatusServiceUnavailable, "overview not configured")
		return
	}

	ov, err := h.overview.Get(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load overview")
		return
	}

	writeJSON(w, http.StatusOK, ov)
}

// KletterzentrumHistory godoc
//
//	@Summary	Get kletterzentrum history
//	@Tags		kletterzentrum
//	@Produce	json
//	@Param		start	query		string	true	"Start time (RFC3339)"
//	@Param		end		query		string	true	"End time (RFC3339)"
//	@Param		limit	query		int		false	"Max records"	default(500)
//	@Success	200		{array}		db.KletterzentrumRecord
//	@Failure	400		{object}	ErrorResponse
//	@Failure	503		{object}	ErrorResponse
//	@Failure	500		{object}	ErrorResponse
//	@Router		/data/kletterzentrum [get]
func (h *Handlers) KletterzentrumHistory(w http.ResponseWriter, r *http.Request) {
	if h.kletterzentrum == nil {
		writeError(w, http.StatusServiceUnavailable, "kletterzentrum not configured")
		return
	}

	start, end, limit, err := parseTimeRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	records, err := h.kletterzentrum.List(r.Context(), start, end, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load kletterzentrum")
		return
	}

	writeJSON(w, http.StatusOK, records)
}

// LatestPrediction godoc
//
//	@Summary	Get the latest prediction
//	@Tags		predictions
//	@Produce	json
//	@Param		kind	query		string	false	"Prediction kind"
//	@Success	200		{object}	db.Prediction
//	@Failure	503		{object}	ErrorResponse
//	@Failure	500		{object}	ErrorResponse
//	@Router		/data/predictions [get]
func (h *Handlers) LatestPrediction(w http.ResponseWriter, r *http.Request) {
	if h.predict == nil {
		writeError(w, http.StatusServiceUnavailable, "predictions not configured")
		return
	}

	kind := r.URL.Query().Get("kind")
	prediction, err := h.predict.Latest(r.Context(), kind)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load prediction")
		return
	}

	writeJSON(w, http.StatusOK, prediction)
}

func parseUUIDParam(r *http.Request, key string) (uuid.UUID, error) {
	value := chi.URLParam(r, key)
	if value == "" {
		return uuid.Nil, errors.New("missing id")
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, errors.New("invalid id")
	}
	return parsed, nil
}

func parseTimeRange(r *http.Request) (time.Time, time.Time, int, error) {
	query := r.URL.Query()
	startStr := query.Get("start")
	endStr := query.Get("end")
	limitStr := query.Get("limit")

	if startStr == "" || endStr == "" {
		return time.Time{}, time.Time{}, 0, errors.New("start and end are required")
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return time.Time{}, time.Time{}, 0, errors.New("invalid start time")
	}
	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return time.Time{}, time.Time{}, 0, errors.New("invalid end time")
	}

	limit := 500
	if limitStr != "" {
		parsed, err := strconv.Atoi(limitStr)
		if err != nil || parsed <= 0 {
			return time.Time{}, time.Time{}, 0, errors.New("invalid limit")
		}
		limit = parsed
	}

	return start, end, limit, nil
}
