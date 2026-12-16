package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"grow-together/pkg/apierror"
	"grow-together/pkg/apiresponse"
	"grow-together/pkg/log/sl"
	"grow-together/pkg/requestid"

	"github.com/labstack/echo/v4"
)

// respondToErrors writes the response before outer middleware observes its status.
func respondToErrors(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if err := next(c); err != nil {
			c.Error(err)
		}
		return nil
	}
}

func ErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	response := classifyError(err)
	if response.Status >= http.StatusInternalServerError {
		slog.Error("request failed",
			sl.Err(err),
			slog.String("request_id", requestid.Get(c)),
			slog.Int("status", response.Status),
			slog.String("method", c.Request().Method),
			slog.String("uri", c.Request().URL.Path),
		)
	}

	if c.Request().Method == http.MethodHead {
		err = c.NoContent(response.Status)
	} else {
		err = apiresponse.Error(c, response.Status, response.Code, response.Message, response.Hint)
	}
	if err != nil {
		slog.Error("cannot write error response", sl.Err(err), slog.String("request_id", requestid.Get(c)))
	}
}

func classifyError(err error) apierror.Error {
	if ae, ok := errors.AsType[*apierror.Error](err); ok {
		return *ae
	}

	if he, ok := errors.AsType[*echo.HTTPError](err); ok {
		switch he.Code {
		case http.StatusNotFound:
			return apierror.Error{Status: he.Code, Code: apierror.CodeNotFound, Message: "resource not found", Hint: "Check the URL and HTTP method"}
		case http.StatusMethodNotAllowed:
			return apierror.Error{Status: he.Code, Code: apierror.CodeMethodNotAllowed, Message: "method not allowed", Hint: "Check the HTTP method and try again"}
		case http.StatusRequestEntityTooLarge:
			return apierror.Error{Status: he.Code, Code: apierror.CodePayloadTooLarge, Message: "request body too large", Hint: "Limit the request body to 4 MB"}
		case http.StatusUnsupportedMediaType:
			return apierror.Error{Status: he.Code, Code: apierror.CodeUnsupportedMediaType, Message: "unsupported media type", Hint: "Use Content-Type: application/json"}
		case http.StatusServiceUnavailable:
			return apierror.Error{Status: he.Code, Code: apierror.CodeUnavailable, Message: "service unavailable", Hint: "Try again later"}
		}
		if he.Code >= 400 && he.Code < 500 {
			return apierror.Error{Status: he.Code, Code: apierror.CodeInvalidRequest, Message: strings.ToLower(http.StatusText(he.Code))}
		}
		if he.Code >= 500 && he.Code < 600 {
			return apierror.Error{Status: he.Code, Code: apierror.CodeInternal, Message: "internal server error", Hint: "Try again later or contact support"}
		}
	}

	return apierror.Error{Status: http.StatusInternalServerError, Code: apierror.CodeInternal, Message: "internal server error", Hint: "Try again later or contact support"}
}
