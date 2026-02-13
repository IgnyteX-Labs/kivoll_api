package api

// CreateJobRequest is used for swagger documentation.
type CreateJobRequest struct {
	Type    string                 `json:"type"              example:"collect_metrics"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

// CreateJobEventRequest is used for swagger documentation.
type CreateJobEventRequest struct {
	Type    string                 `json:"type"              example:"started"`
	Message string                 `json:"message,omitempty" example:"Job started"`
	Status  string                 `json:"status,omitempty"  example:"running"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

// ErrorResponse is used for swagger documentation.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

// HealthResponse is used for swagger documentation.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}
