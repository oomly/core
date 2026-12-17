package requestid_test

import (
	"net/http"
	"net/http/httptest"
	"oomly/pkg/requestid"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	e := echo.New()

	t.Run("generates and sets request ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		called := false
		handler := requestid.New(func(c echo.Context) error {
			called = true
			rid := c.Request().Header.Get(echo.HeaderXRequestID)
			assert.NotEmpty(t, rid)
			_, err := uuid.Parse(rid)
			assert.NoError(t, err)
			return nil
		})

		err := handler(c)
		assert.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("replaces a client-supplied request ID", func(t *testing.T) {
		clientID := uuid.NewString()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(echo.HeaderXRequestID, clientID)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		called := false
		handler := requestid.New(func(c echo.Context) error {
			called = true
			serverID := requestid.Get(c)
			_, err := uuid.Parse(serverID)
			assert.NoError(t, err)
			assert.NotEqual(t, clientID, serverID)
			assert.Equal(t, serverID, c.Request().Header.Get(echo.HeaderXRequestID))
			assert.Equal(t, serverID, rec.Header().Get(echo.HeaderXRequestID))
			return nil
		})

		assert.NoError(t, handler(c))
		assert.True(t, called)
	})

	t.Run("calls next handler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		nextCalled := false
		handler := requestid.New(func(c echo.Context) error {
			nextCalled = true
			return nil
		})

		err := handler(c)
		assert.NoError(t, err)
		assert.True(t, nextCalled)
	})

	t.Run("propagates error from next handler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		expectedErr := echo.NewHTTPError(http.StatusInternalServerError, "test error")
		handler := requestid.New(func(c echo.Context) error {
			return expectedErr
		})

		err := handler(c)
		assert.Equal(t, expectedErr, err)
	})
}

func TestGet(t *testing.T) {
	e := echo.New()

	t.Run("ignores the request header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(echo.HeaderXRequestID, "client-id")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		assert.Empty(t, requestid.Get(c))
	})

	t.Run("returns empty string when request ID not set", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		rid := requestid.Get(c)
		assert.Equal(t, "", rid)
	})

	t.Run("integration: Get returns ID set by New middleware", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		var capturedID string
		handler := requestid.New(func(c echo.Context) error {
			capturedID = requestid.Get(c)
			return nil
		})

		err := handler(c)
		assert.NoError(t, err)
		assert.NotEmpty(t, capturedID)

		_, err = uuid.Parse(capturedID)
		assert.NoError(t, err)
	})
}
