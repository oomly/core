package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"oomly/pkg/requestid"
	"runtime"

	"github.com/labstack/echo/v4"
)

func Recover(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		defer func() {
			if r := recover(); r != nil {
				if panicErr, ok := r.(error); ok && errors.Is(panicErr, http.ErrAbortHandler) {
					panic(http.ErrAbortHandler)
				}
				buf := make([]byte, 2048)
				n := runtime.Stack(buf, false)

				slog.Error("panic recovered",
					slog.String("request_id", requestid.Get(c)),
					slog.String("error", fmt.Sprintf("%v", r)),
					slog.String("stack", string(buf[:n])),
				)

				err = echo.ErrInternalServerError
			}
		}()

		return next(c)
	}
}
