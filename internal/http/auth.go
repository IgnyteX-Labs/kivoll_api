package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrUnauthorized = errors.New("unauthorized")

type AuthInfo struct {
	Subject  string
	Username string
	Scopes   []string
}

type authInfoKey struct{}

func WithAuthInfo(ctx context.Context, info AuthInfo) context.Context {
	return context.WithValue(ctx, authInfoKey{}, info)
}

func AuthInfoFromContext(ctx context.Context) (AuthInfo, bool) {
	info, ok := ctx.Value(authInfoKey{}).(AuthInfo)
	return info, ok
}

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (AuthInfo, error)
}

type AuthentikClient struct {
	HTTPClient       *http.Client
	IntrospectionURL string
	ClientID         string
	ClientSecret     string
}

func NewAuthentikClient(introspectionURL, clientID, clientSecret string) *AuthentikClient {
	return &AuthentikClient{
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		IntrospectionURL: introspectionURL,
		ClientID:         clientID,
		ClientSecret:     clientSecret,
	}
}

type authentikIntrospectionResponse struct {
	Active   bool   `json:"active"`
	Subject  string `json:"sub"`
	Username string `json:"username"`
	Scope    string `json:"scope"`
	Exp      int64  `json:"exp"`
}

func (c *AuthentikClient) Authenticate(ctx context.Context, token string) (AuthInfo, error) {
	if c == nil {
		return AuthInfo{}, fmt.Errorf("authentik client is nil")
	}
	if token == "" {
		return AuthInfo{}, ErrUnauthorized
	}
	form := url.Values{}
	form.Set("token", token)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.IntrospectionURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return AuthInfo{}, fmt.Errorf("authentik introspection request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.ClientID, c.ClientSecret)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return AuthInfo{}, fmt.Errorf("authentik introspection request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AuthInfo{}, fmt.Errorf("authentik introspection status: %s", resp.Status)
	}

	var payload authentikIntrospectionResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return AuthInfo{}, fmt.Errorf("authentik introspection decode: %w", err)
	}

	if !payload.Active {
		return AuthInfo{}, ErrUnauthorized
	}
	if payload.Exp > 0 && time.Unix(payload.Exp, 0).Before(time.Now()) {
		return AuthInfo{}, ErrUnauthorized
	}

	return AuthInfo{
		Subject:  payload.Subject,
		Username: payload.Username,
		Scopes:   strings.Fields(payload.Scope),
	}, nil
}
