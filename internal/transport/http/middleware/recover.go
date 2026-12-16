package middleware

import (
	"fmt"
	"grow-together/pkg/requestid"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/labstack/echo/v4"
)

func Recover(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		defer func() {
			if r := recover(); r != nil {
				buf := make([]byte, 2048)
				n := runtime.Stack(buf, false)

				slog.Error("panic recovered",
					slog.String("request_id", requestid.Get(c)),
					slog.String("error", fmt.Sprintf("%v", r)),
					slog.String("stack", string(buf[:n])),
				)

				if r == http.ErrAbortHandler {
					panic(r)
				}
				err = echo.ErrInternalServerError
			}
		}()

		return next(c)
	}
}
