//go:build integration

package users_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"oomly/internal/models"
	"oomly/pkg/apierror"
	"oomly/tests/internal/testenv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// userResponse describes the public JSON fields independently of the server model.
type userResponse struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func TestUserLifecycle(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	server := testenv.NewServer(t, database)
	res := testenv.Request(t, server, http.MethodPost, "/api/v1/users/", `{"username":" alice ","display_name":" Alice "}`, "application/json; charset=utf-8")
	created := testenv.Resource[userResponse](t, res, http.StatusCreated)
	require.Len(t, testenv.Resource[map[string]json.RawMessage](t, res, http.StatusCreated), 5)
	require.NotEqual(t, uuid.Nil, created.ID)
	require.Equal(t, "alice", created.Username)
	require.Equal(t, "Alice", created.DisplayName)
	require.False(t, created.CreatedAt.IsZero())
	require.True(t, created.CreatedAt.Equal(created.UpdatedAt))
	stored, err := database.GetUser(t.Context(), created.ID)
	require.NoError(t, err)
	require.Equal(t, created.Username, stored.Username)
	require.True(t, created.CreatedAt.Equal(stored.CreatedAt))

	path := "/api/v1/users/" + created.ID.String()
	fetched := testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodGet, path, "", ""), http.StatusOK)
	require.Equal(t, created, fetched)
	updated := testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodPut, path, `{"username":" alice2 ","display_name":" Alice Updated "}`, "application/json"), http.StatusOK)
	require.Equal(t, created.ID, updated.ID)
	require.Equal(t, "alice2", updated.Username)
	require.Equal(t, "Alice Updated", updated.DisplayName)
	require.True(t, created.CreatedAt.Equal(updated.CreatedAt))
	require.True(t, updated.UpdatedAt.After(created.UpdatedAt))
	fetched = testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodGet, path, "", ""), http.StatusOK)
	require.Equal(t, updated, fetched)

	res = testenv.Request(t, server, http.MethodDelete, path, "", "")
	require.Equal(t, http.StatusNoContent, res.Status)
	require.Empty(t, res.Body)
	_, err = database.GetUser(t.Context(), created.ID)
	require.ErrorIs(t, err, models.ErrUserNotFound)
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		res = testenv.Request(t, server, method, path, `{"username":"alice","display_name":"Alice"}`, "application/json")
		testenv.CheckError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	}
	// Deleting a user must release the unique username.
	recreated := createUser(t, server, "alice2")
	require.NotEqual(t, created.ID, recreated.ID)
}

func TestUserConflicts(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	server := testenv.NewServer(t, database)
	alice := createUser(t, server, "alice")
	bob := createUser(t, server, "bob")
	body := `{"username":" alice ","display_name":"Must not be saved"}`
	testenv.CheckError(t, testenv.Request(t, server, http.MethodPost, "/api/v1/users", body, "application/json"), http.StatusConflict, apierror.CodeConflict)
	bobPath := "/api/v1/users/" + bob.ID.String()
	testenv.CheckError(t, testenv.Request(t, server, http.MethodPut, bobPath, body, "application/json"), http.StatusConflict, apierror.CodeConflict)
	require.Equal(t, bob, testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodGet, bobPath, "", ""), http.StatusOK))
	alicePath := "/api/v1/users/" + alice.ID.String()
	require.Equal(t, alice, testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodGet, alicePath, "", ""), http.StatusOK))
	// Updating a user's own unchanged username is not a uniqueness conflict.
	updated := testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodPut, alicePath, `{"username":"alice","display_name":"New name"}`, "application/json"), http.StatusOK)
	require.Equal(t, alice.ID, updated.ID)
	require.Equal(t, "New name", updated.DisplayName)
}

func TestUserValidation(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	server := testenv.NewServer(t, database)
	user := createUser(t, server, "original")
	path := "/api/v1/users/" + user.ID.String()
	cases := []struct {
		name, body, contentType string
		status                  int
		code                    apierror.Code
	}{
		{"empty body", "", "application/json", 400, apierror.CodeInvalidRequest},
		{"invalid JSON", `{"username":`, "application/json", 400, apierror.CodeInvalidRequest},
		{"null", `null`, "application/json", 400, apierror.CodeInvalidRequest},
		{"array", `[]`, "application/json", 400, apierror.CodeInvalidRequest},
		{"wrong field type", `{"username":42}`, "application/json", 400, apierror.CodeInvalidRequest},
		{"multiple objects", `{"username":"extra","display_name":"Extra"} {}`, "application/json", 400, apierror.CodeInvalidRequest},
		{"trailing garbage", `{"username":"extra","display_name":"Extra"} !`, "application/json", 400, apierror.CodeInvalidRequest},
		{"missing names", `{}`, "application/json", 400, apierror.CodeInvalidRequest},
		{"blank username", `{"username":"  ","display_name":"Alice"}`, "application/json", 400, apierror.CodeInvalidRequest},
		{"blank display name", `{"username":"alice","display_name":"  "}`, "application/json", 400, apierror.CodeInvalidRequest},
		{"long username", fmt.Sprintf(`{"username":%q,"display_name":"Alice"}`, strings.Repeat("я", 65)), "application/json", 400, apierror.CodeInvalidRequest},
		{"long display name", fmt.Sprintf(`{"username":"alice","display_name":%q}`, strings.Repeat("界", 101)), "application/json", 400, apierror.CodeInvalidRequest},
		{"wrong content type", `{"username":"alice","display_name":"Alice"}`, "text/plain", 415, apierror.CodeUnsupportedMediaType},
		{"missing content type", `{"username":"alice","display_name":"Alice"}`, "", 415, apierror.CodeUnsupportedMediaType},
	}
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		for _, tc := range cases {
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				// Use a fresh limiter for each case, without changing production middleware.
				caseServer := testenv.NewServer(t, database)
				target := "/api/v1/users"
				if method == http.MethodPut {
					target = path
				}
				testenv.CheckError(t, testenv.Request(t, caseServer, method, target, tc.body, tc.contentType), tc.status, tc.code)
			})
		}
	}
	require.Equal(t, user, testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodGet, path, "", ""), http.StatusOK))
	// The rejected POSTs must not have persisted these otherwise valid names.
	createUser(t, server, "extra")
	createUser(t, server, "alice")
}

func TestUserUnicodeLimits(t *testing.T) {
	t.Parallel()
	server := testenv.NewServer(t, testenv.NewDatabase(t))
	username, displayName := strings.Repeat("я", 64), strings.Repeat("界", 100)
	body := fmt.Sprintf(`{"username":%q,"display_name":%q}`, username, displayName)
	created := testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodPost, "/api/v1/users", body, "application/json"), http.StatusCreated)
	require.Equal(t, username, created.Username)
	require.Equal(t, displayName, created.DisplayName)
	path := "/api/v1/users/" + created.ID.String()
	updated := testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodPut, path, body, "application/json"), http.StatusOK)
	require.Equal(t, username, updated.Username)
	require.Equal(t, displayName, updated.DisplayName)
}

func TestUserIdentifiers(t *testing.T) {
	t.Parallel()
	server := testenv.NewServer(t, testenv.NewDatabase(t))
	for _, tc := range []struct {
		id     string
		status int
		code   apierror.Code
	}{
		{"not-a-uuid", http.StatusBadRequest, apierror.CodeInvalidRequest},
		{uuid.NewString(), http.StatusNotFound, apierror.CodeNotFound},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			t.Run(method+"/"+tc.id, func(t *testing.T) {
				res := testenv.Request(t, server, method, "/api/v1/users/"+tc.id, `{"username":"alice","display_name":"Alice"}`, "application/json")
				testenv.CheckError(t, res, tc.status, tc.code)
			})
		}
	}
}

func createUser(t *testing.T, server *httptest.Server, username string) userResponse {
	t.Helper()
	body, err := json.Marshal(map[string]string{"username": username, "display_name": "Alice"})
	require.NoError(t, err)
	return testenv.Resource[userResponse](t, testenv.Request(t, server, http.MethodPost, "/api/v1/users", string(body), "application/json"), http.StatusCreated)
}
