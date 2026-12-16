package http_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"grow-together/internal/config"
	apphttp "grow-together/internal/transport/http"
	"grow-together/pkg/apierror"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestRateLimitUsesPeerIPAndExemptsOperationalRoutes(t *testing.T) {
	handler := apphttp.NewServer(&config.Config{}, nil).Handler()
	limited := false
	for i := range 40 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/echo", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", i+1))
		req.Header.Set("X-Real-IP", fmt.Sprintf("203.0.113.%d", i+1))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			assertAPIError(t, rec, http.StatusTooManyRequests, apierror.CodeRateLimit)
			limited = true
			break
		}
		require.Equal(t, http.StatusOK, rec.Code)
	}
	require.True(t, limited)

	for _, path := range []string{"/liveness", "/readiness", "/metrics", "/readiness/"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusOK, rec.Code, path)
	}
}

func TestHTTPErrorResponsesAndMetrics(t *testing.T) {
	handler := apphttp.NewServer(&config.Config{}, nil).Handler()
	router, ok := handler.(*echo.Echo)
	require.True(t, ok)
	router.GET("/panic", func(echo.Context) error { panic("test panic") })
	router.GET("/committed", func(c echo.Context) error {
		if err := c.NoContent(http.StatusAccepted); err != nil {
			return err
		}
		return echo.ErrInternalServerError
	})

	for _, tc := range []struct {
		name, method, path, body string
		status                   int
		code                     apierror.Code
		stream                   bool
	}{
		{name: "unknown route", method: http.MethodGet, path: "/missing", status: 404, code: apierror.CodeNotFound},
		{name: "method not allowed", method: http.MethodGet, path: "/api/v1/echo", status: 405, code: apierror.CodeMethodNotAllowed},
		{name: "large body", method: http.MethodPost, path: "/api/v1/echo", body: largeJSON(), status: 413, code: apierror.CodePayloadTooLarge},
		{name: "large streamed body", method: http.MethodPost, path: "/api/v1/echo", body: largeJSON(), status: 413, code: apierror.CodePayloadTooLarge, stream: true},
		{name: "panic", method: http.MethodGet, path: "/panic", status: 500, code: apierror.CodeInternal},
		{name: "committed response", method: http.MethodGet, path: "/committed", status: 202},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := requestsWithStatus(t, tc.status)
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.stream {
				req.ContentLength = -1
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code)
			if tc.code != "" {
				assertAPIError(t, rec, tc.status, tc.code)
			}
			require.Equal(t, before+1, requestsWithStatus(t, tc.status))
		})
	}
}

func TestJSONContentTypeAndBody(t *testing.T) {
	handler := apphttp.NewServer(&config.Config{}, nil).Handler()
	for _, tc := range []struct {
		contentType, body string
		status            int
	}{
		{"application/json; charset=utf-8", "{}", 200},
		{"text/plain", "{}", 415},
		{"application/json; invalid", "{}", 415},
		{"", "{}", 415},
		{"application/json", "{} {}", 400},
		{"application/json", "null", 400},
		{"application/json", "", 400},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/echo", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.contentType)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		require.Equal(t, tc.status, rec.Code, "%q: %q", tc.contentType, tc.body)
		require.Equal(t, tc.contentType, req.Header.Get("Content-Type"))
	}
}

func TestDevelopmentCORS(t *testing.T) {
	handler := apphttp.NewServer(&config.Config{Env: config.EnvDevelopment}, nil).Handler()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/echo", nil)
	req.Header.Set("Origin", "https://example.test")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	require.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))
}

func requestsWithStatus(t *testing.T, status int) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	require.NoError(t, err)
	var count float64
	for _, family := range families {
		if family.GetName() != "http_requests_total" {
			continue
		}
		for _, metric := range family.GetMetric() {
			for _, label := range metric.GetLabel() {
				if label.GetName() == "status" && label.GetValue() == strconv.Itoa(status) {
					count += metric.GetCounter().GetValue()
				}
			}
		}
	}
	return count
}

func largeJSON() string {
	return `{"data":"` + strings.Repeat("x", 4<<20) + `"}`
}
