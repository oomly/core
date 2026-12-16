package middleware

import (
	"net/http"
	"time"

	"grow-together/pkg/apierror"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

func RateLimit() echo.MiddlewareFunc {
	return echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Skipper: isOperationalRequest,
		Store: echomw.NewRateLimiterMemoryStoreWithConfig(echomw.RateLimiterMemoryStoreConfig{
			Rate: 10, Burst: 20, ExpiresIn: 3 * time.Minute,
		}),
		DenyHandler: func(echo.Context, string, error) error {
			return apierror.New(http.StatusTooManyRequests, apierror.CodeRateLimit, "rate limit exceeded", "Slow down and retry after a moment")
		},
	})
}

func isOperationalRequest(c echo.Context) bool {
	if c.Request().Method != http.MethodGet {
		return false
	}
	switch c.Path() {
	case "/liveness", "/readiness", "/metrics":
		return true
	default:
		return false
	}
}
