package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grow-together/internal/config"
	"grow-together/internal/db"
	"grow-together/internal/testpostgres"
	apphttp "grow-together/internal/transport/http"
	"grow-together/pkg/apierror"
	"grow-together/pkg/apiresponse"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUserAPIWithPostgreSQL(t *testing.T) {
	dsn := testpostgres.Migrate(t, "../../../migrations")
	database, err := db.Open(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(database.Close)
	handler := apphttp.NewServer(&config.Config{Env: config.EnvProduction}, database).Handler()

	send := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	readUser := func(rec *httptest.ResponseRecorder, status int) db.User {
		t.Helper()
		require.Equal(t, status, rec.Code, rec.Body.String())
		var response struct {
			Kind string
			Data db.User
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		require.Equal(t, "resource", response.Kind)
		require.NotEqual(t, uuid.Nil, response.Data.ID)
		return response.Data
	}

	const users = "/api/v1/users"
	const body = `{"username":" alice ","display_name":" Alice "}`
	require.Equal(t, http.StatusOK, send(http.MethodGet, "/readiness", "").Code)
	user := readUser(send(http.MethodPost, users, body), http.StatusCreated)
	require.Equal(t, "alice", user.Username)
	require.Equal(t, "Alice", user.DisplayName)
	path := users + "/" + user.ID.String()
	require.Equal(t, user, readUser(send(http.MethodGet, path, ""), http.StatusOK))

	assertAPIError(t, send(http.MethodPost, users, body), http.StatusConflict, apierror.CodeConflict)
	assertAPIError(t, send(http.MethodGet, users+"/invalid", ""), http.StatusBadRequest, apierror.CodeInvalidRequest)
	assertAPIError(t, send(http.MethodPut, path, `{"username":"alice"}`), http.StatusBadRequest, apierror.CodeInvalidRequest)
	assertAPIError(t, send(http.MethodPost, users, `{"username":"`+strings.Repeat("я", 65)+`","display_name":"Alice"}`), http.StatusBadRequest, apierror.CodeInvalidRequest)
	assertAPIError(t, send(http.MethodPut, path, `{"username":"alice","display_name":"`+strings.Repeat("界", 101)+`"}`), http.StatusBadRequest, apierror.CodeInvalidRequest)

	updated := readUser(send(http.MethodPut, path, `{"username":"alice","display_name":"Alice Updated"}`), http.StatusOK)
	require.Equal(t, user.ID, updated.ID)
	require.Equal(t, "Alice Updated", updated.DisplayName)

	deleted := send(http.MethodDelete, path, "")
	require.Equal(t, http.StatusNoContent, deleted.Code)
	require.Empty(t, deleted.Body.String())
	assertAPIError(t, send(http.MethodGet, path, ""), http.StatusNotFound, apierror.CodeNotFound)
	assertAPIError(t, send(http.MethodDelete, path, ""), http.StatusNotFound, apierror.CodeNotFound)
}

func assertAPIError(t *testing.T, rec *httptest.ResponseRecorder, status int, code apierror.Code) {
	t.Helper()
	require.Equal(t, status, rec.Code, rec.Body.String())
	var response apiresponse.Err
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	require.Equal(t, "error", response.Kind)
	require.Equal(t, code, response.Error.Code)
	require.NotEmpty(t, response.RequestID)
	require.Equal(t, rec.Header().Get("X-Request-ID"), response.RequestID)
}
