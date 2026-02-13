package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Executor interface {
	Execute(ctx context.Context, job Job) error
}

type NoopExecutor struct{}

func (e NoopExecutor) Execute(ctx context.Context, job Job) error {
	return nil
}

type HTTPExecutor struct {
	URL        string
	AuthToken  string
	HTTPClient *http.Client
}

type httpPayload struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func (e HTTPExecutor) Execute(ctx context.Context, job Job) error {
	if e.URL == "" {
		return nil
	}
	client := e.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	body, err := json.Marshal(httpPayload{
		ID:      job.ID.String(),
		Type:    job.Type,
		Payload: job.Payload,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if e.AuthToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", e.AuthToken))
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("executor returned status %d", resp.StatusCode)
	}
	return nil
}
