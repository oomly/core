package http_test

import (
	"grow-together/internal/config"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	apphttp "grow-together/internal/transport/http"

	"github.com/stretchr/testify/assert"
)

func request(method, path string, body io.Reader) *httptest.ResponseRecorder {
	cfg := &config.Config{
		Env: config.EnvLocal,
		Server: config.Server{
			Address:     ":0",
			Timeout:     4 * time.Second,
			IdleTimeout: 60 * time.Second,
		},
	}
	srv := apphttp.NewServer(cfg, nil)
	req := httptest.NewRequest(method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, req)
	return recorder
}

func TestLiveness(t *testing.T) {
	resp := request(http.MethodGet, "/liveness", nil)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestReadiness(t *testing.T) {
	resp := request(http.MethodGet, "/readiness", nil)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestEchoHandler(t *testing.T) {
	body := `{"message":"hello"}`
	resp := request(http.MethodPost, "/api/v1/echo", strings.NewReader(body))

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Header().Get("Content-Type"), "application/json")
}

func TestEchoHandler_InvalidBody(t *testing.T) {
	resp := request(http.MethodPost, "/api/v1/echo", strings.NewReader("not json"))

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestNotFound(t *testing.T) {
	resp := request(http.MethodGet, "/nonexistent", nil)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestRequestID(t *testing.T) {
	resp := request(http.MethodGet, "/liveness", nil)

	assert.NotEmpty(t, resp.Header().Get("X-Request-ID"))
}
