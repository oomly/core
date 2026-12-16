package http_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"grow-together/internal/config"
	apphttp "grow-together/internal/transport/http"

	"github.com/stretchr/testify/assert"
)

func request(method, path string, body io.Reader) *http.Response {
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
	return recorder.Result()
}

func TestLiveness(t *testing.T) {
	resp := request(http.MethodGet, "/liveness", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestReadiness(t *testing.T) {
	resp := request(http.MethodGet, "/readiness", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestEchoHandler(t *testing.T) {
	body := `{"message":"hello"}`
	resp := request(http.MethodPost, "/api/v1/echo", strings.NewReader(body))
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
}

func TestEchoHandler_InvalidBody(t *testing.T) {
	resp := request(http.MethodPost, "/api/v1/echo", strings.NewReader("not json"))
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestNotFound(t *testing.T) {
	resp := request(http.MethodGet, "/nonexistent", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestRequestID(t *testing.T) {
	resp := request(http.MethodGet, "/liveness", nil)
	defer resp.Body.Close()

	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
}
