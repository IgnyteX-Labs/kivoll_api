package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubAuthenticator struct {
	info   AuthInfo
	err    error
	called bool
	token  string
}

func (s *stubAuthenticator) Authenticate(ctx context.Context, token string) (AuthInfo, error) {
	s.called = true
	s.token = token
	return s.info, s.err
}

func TestAuthMiddleware_MissingAuthorization(t *testing.T) {
	auth := &stubAuthenticator{}
	handler := AuthMiddleware(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
	if auth.called {
		t.Fatal("authenticator should not be called")
	}
}

func TestAuthMiddleware_InvalidScheme(t *testing.T) {
	auth := &stubAuthenticator{}
	handler := AuthMiddleware(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Basic abc")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
	if auth.called {
		t.Fatal("authenticator should not be called")
	}
}

func TestAuthMiddleware_Unauthorized(t *testing.T) {
	auth := &stubAuthenticator{err: ErrUnauthorized}
	handler := AuthMiddleware(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
	if !auth.called {
		t.Fatal("authenticator should be called")
	}
}

func TestAuthMiddleware_UpstreamError(t *testing.T) {
	auth := &stubAuthenticator{err: errors.New("boom")}
	handler := AuthMiddleware(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestAuthMiddleware_Success(t *testing.T) {
	auth := &stubAuthenticator{
		info: AuthInfo{
			Subject:  "user-123",
			Username: "alice",
			Scopes:   []string{"read"},
		},
	}
	handler := AuthMiddleware(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, ok := AuthInfoFromContext(r.Context())
		if !ok {
			t.Fatal("expected auth info in context")
		}
		if info.Subject != "user-123" || info.Username != "alice" {
			t.Fatalf("unexpected auth info: %+v", info)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer token-value")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !auth.called {
		t.Fatal("authenticator should be called")
	}
	if auth.token != "token-value" {
		t.Fatalf("expected token to be passed through, got %q", auth.token)
	}
}
