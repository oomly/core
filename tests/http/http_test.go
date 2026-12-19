//go:build integration

package http_test

import (
	"net/http"
	"oomly/pkg/apierror"
	"oomly/tests/internal/testenv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHTTPProtocol(t *testing.T) {
	t.Parallel()
	server := testenv.NewServer(t, nil)
	res := testenv.Request(t, server, http.MethodPost, "/api/v1/echo/", `{"message":"hello","nested":{"ok":true}}`, "application/json")
	data := testenv.Resource[map[string]any](t, res, http.StatusOK)
	require.Equal(t, "hello", data["message"])
	require.Equal(t, map[string]any{"ok": true}, data["nested"])
	testenv.CheckError(t, testenv.Request(t, server, http.MethodGet, "/unknown", "", ""), http.StatusNotFound, apierror.CodeNotFound)
	testenv.CheckError(t, testenv.Request(t, server, http.MethodGet, "/api/v1/echo", "", ""), http.StatusMethodNotAllowed, apierror.CodeMethodNotAllowed)
	testenv.CheckError(t, testenv.Request(t, server, http.MethodPost, "/api/v1/echo", `{} {}`, "application/json"), http.StatusBadRequest, apierror.CodeInvalidRequest)
	large := `{"message":"` + strings.Repeat("x", 4<<20) + `"}`
	testenv.CheckError(t, testenv.Request(t, server, http.MethodPost, "/api/v1/echo", large, "application/json"), http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)
}

func TestDatabaseAvailability(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	server := testenv.NewServer(t, database)
	for _, path := range []string{"/liveness", "/readiness"} {
		res := testenv.Request(t, server, http.MethodGet, path, "", "")
		require.Equal(t, http.StatusOK, res.Status)
		require.Equal(t, "ok", string(res.Body))
	}
	// Closing only this test's pool simulates a database failure without stopping
	// PostgreSQL or disturbing any other test's connections.
	database.Close()
	res := testenv.Request(t, server, http.MethodGet, "/readiness", "", "")
	require.Equal(t, http.StatusServiceUnavailable, res.Status)
	require.Equal(t, "database unavailable", string(res.Body))
	res = testenv.Request(t, server, http.MethodGet, "/liveness", "", "")
	require.Equal(t, http.StatusOK, res.Status)
	res = testenv.Request(t, server, http.MethodPost, "/api/v1/users", `{"username":"alice","display_name":"Alice"}`, "application/json")
	testenv.CheckError(t, res, http.StatusInternalServerError, apierror.CodeInternal)
	require.NotContains(t, string(res.Body), "closed pool")
	res = testenv.Request(t, server, http.MethodGet, "/metrics", "", "")
	require.Equal(t, http.StatusOK, res.Status)
	require.Contains(t, string(res.Body), "http_requests_total")
}
