package middleware

import (
	"net/http"
	"oomly/pkg/apierror"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// RateLimit limits requests per IP, excluding operational endpoints.
func RateLimit() echo.MiddlewareFunc {
	return rateLimit(echomw.RateLimiterMemoryStoreConfig{Rate: 10, Burst: 20, ExpiresIn: 3 * time.Minute}, isOperationalRequest)
}

// LoginRateLimit limits login attempts per IP.
func LoginRateLimit() echo.MiddlewareFunc {
	return rateLimit(echomw.RateLimiterMemoryStoreConfig{Rate: 1, Burst: 10, ExpiresIn: 3 * time.Minute}, nil)
}

func rateLimit(config echomw.RateLimiterMemoryStoreConfig, skipper echomw.Skipper) echo.MiddlewareFunc {
	return echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Skipper: skipper,
		Store:   echomw.NewRateLimiterMemoryStoreWithConfig(config),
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
