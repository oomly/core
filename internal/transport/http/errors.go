package http

import (
	"errors"
	"grow-together/pkg/apierror"
	"grow-together/pkg/apiresponse"
	"grow-together/pkg/log/sl"
	"grow-together/pkg/requestid"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

func ErrorHandler(err error, c echo.Context) {
	reqID := requestid.Get(c)

	var he *echo.HTTPError
	if errors.As(err, &he) {
		if he.Code == http.StatusNotFound {
			writeError(c, http.StatusNotFound, apierror.CodeNotFound, "resource not found", "Check the URL and HTTP method")
			return
		}
		if he.Code == http.StatusMethodNotAllowed {
			writeError(c, http.StatusMethodNotAllowed, apierror.CodeMethodNotAllowed, "method not allowed", "Check the HTTP method and try again")
			return
		}
	}

	var ae *apierror.Error
	if errors.As(err, &ae) {
		slog.Debug("responded with API error",
			sl.Err(err),
			slog.String("request_id", reqID),
			slog.Int("status", ae.Status),
			slog.String("error_code", string(ae.Code)),
			slog.String("hint", ae.Hint),
			slog.String("method", c.Request().Method),
			slog.String("uri", c.Request().URL.Path),
		)
		writeError(c, ae.Status, ae.Code, ae.Message, ae.Hint)
		return
	}

	slog.Error("unhandled error",
		sl.Err(err),
		slog.String("request_id", reqID),
		slog.String("method", c.Request().Method),
		slog.String("uri", c.Request().URL.Path),
		slog.String("client_ip", c.RealIP()),
	)
	writeError(c, http.StatusInternalServerError, apierror.CodeInternal, "internal server error", "Try again later or contact support")
}

func writeError(c echo.Context, status int, code apierror.Code, message, hint string) {
	if err := apiresponse.Error(c, status, code, message, hint); err != nil {
		slog.Error("cannot write error response", sl.Err(err), slog.String("request_id", requestid.Get(c)))
	}
}
