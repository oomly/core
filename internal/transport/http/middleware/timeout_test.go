package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"oomly/internal/transport/http/middleware"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestTimeoutAppliesAndCancelsDeadline(t *testing.T) {
	e := echo.New()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	start := time.Now()
	var handlerContext context.Context
	err := middleware.Timeout(time.Second)(func(c echo.Context) error {
		handlerContext = c.Request().Context()
		deadline, ok := handlerContext.Deadline()
		require.True(t, ok)
		require.GreaterOrEqual(t, deadline, start.Add(time.Second))
		require.LessOrEqual(t, deadline, time.Now().Add(time.Second))
		return c.NoContent(http.StatusOK)
	})(c)
	require.NoError(t, err)
	require.ErrorIs(t, handlerContext.Err(), context.Canceled)
}

func TestTimeoutHandlesExpiredRequests(t *testing.T) {
	parent, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()

	for _, committed := range []bool{false, true} {
		e := echo.New()
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(parent, http.MethodGet, "/", nil)
		c := e.NewContext(req, rec)
		err := middleware.Timeout(time.Second)(func(c echo.Context) error {
			require.ErrorIs(t, c.Request().Context().Err(), context.DeadlineExceeded)
			if committed {
				return c.String(http.StatusAccepted, "already written")
			}
			return c.Request().Context().Err()
		})(c)
		if committed {
			require.NoError(t, err)
			require.Equal(t, http.StatusAccepted, rec.Code)
			require.Equal(t, "already written", rec.Body.String())
		} else {
			var response *echo.HTTPError
			require.ErrorAs(t, err, &response)
			require.Equal(t, http.StatusServiceUnavailable, response.Code)
			require.ErrorIs(t, err, context.DeadlineExceeded)
		}
	}
}
