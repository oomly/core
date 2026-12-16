package middleware

import (
	"context"
	"time"

	"github.com/labstack/echo/v4"
)

// Timeout gives the handler a deadline without running it in another goroutine.
func Timeout(duration time.Duration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if duration <= 0 {
				return next(c)
			}

			req := c.Request()
			ctx, cancel := context.WithTimeout(req.Context(), duration)
			defer cancel()
			c.SetRequest(req.WithContext(ctx))

			err := next(c)
			if ctx.Err() == context.DeadlineExceeded && !c.Response().Committed {
				return echo.ErrServiceUnavailable.WithInternal(ctx.Err())
			}
			return err
		}
	}
}
