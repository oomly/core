//go:build integration

package testenv

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"oomly/internal/config"
	"oomly/internal/db"
	httpserver "oomly/internal/transport/http"
	"oomly/internal/usecase/calendars"
	"oomly/internal/usecase/users"
	"oomly/pkg/apierror"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NewServer starts the application HTTP handler on a local test server.
func NewServer(t *testing.T, database *db.DB) *httptest.Server {
	t.Helper()
	var calendarUseCase *calendars.UseCase
	var useCase *users.UseCase
	var readiness func(context.Context) error
	if database != nil {
		calendarUseCase = calendars.New(database)
		useCase = users.New(database)
		readiness = database.Ping
	}
	cfg := &config.Config{
		Env:    config.EnvProduction,
		Server: config.Server{Timeout: 5 * time.Second, IdleTimeout: 10 * time.Second},
	}
	server := httptest.NewServer(httpserver.NewServer(cfg, useCase, calendarUseCase, readiness).Handler())
	server.Client().Timeout = 10 * time.Second
	t.Cleanup(server.Close)
	return server
}

// Response contains the status, headers, and body captured by Request.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Request sends a test request and checks that the server generated a request ID.
func Request(t *testing.T, server *httptest.Server, method, path, body, contentType string) Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Request-ID", "client-supplied-id")
	res, err := server.Client().Do(req)
	require.NoError(t, err)
	defer func() { assert.NoError(t, res.Body.Close()) }()
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	_, err = uuid.Parse(res.Header.Get("X-Request-ID"))
	require.NoError(t, err, "server must replace the client-supplied request ID")
	return Response{Status: res.StatusCode, Header: res.Header, Body: data}
}

// Resource checks a successful JSON response and returns its data.
func Resource[T any](t *testing.T, res Response, status int) T {
	t.Helper()
	require.Equal(t, status, res.Status, "%s", res.Body)
	require.Contains(t, res.Header.Get("Content-Type"), "application/json")
	var envelope struct {
		Kind      string `json:"kind"`
		RequestID string `json:"request_id"`
		Data      T      `json:"data"`
	}
	require.NoError(t, json.Unmarshal(res.Body, &envelope))
	require.Equal(t, "resource", envelope.Kind)
	require.Equal(t, res.Header.Get("X-Request-ID"), envelope.RequestID)
	return envelope.Data
}

// CheckError checks the status and JSON envelope of an API error.
func CheckError(t *testing.T, res Response, status int, code apierror.Code) {
	t.Helper()
	require.Equal(t, status, res.Status, "%s", res.Body)
	require.Contains(t, res.Header.Get("Content-Type"), "application/json")
	var envelope struct {
		Kind      string `json:"kind"`
		RequestID string `json:"request_id"`
		Error     struct {
			Code    apierror.Code `json:"code"`
			Message string        `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal(res.Body, &envelope))
	require.Equal(t, "error", envelope.Kind)
	require.Equal(t, res.Header.Get("X-Request-ID"), envelope.RequestID)
	require.Equal(t, code, envelope.Error.Code)
	require.NotEmpty(t, envelope.Error.Message)
}
