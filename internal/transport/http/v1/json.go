package v1

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"oomly/pkg/apierror"

	"github.com/labstack/echo/v4"
)

// bindJSON reads exactly one JSON object into dst.
func bindJSON[T any](c echo.Context, dst **T) error {
	req := c.Request()
	if req.ContentLength == 0 {
		return invalidJSON()
	}
	mediaType, _, err := mime.ParseMediaType(req.Header.Get(echo.HeaderContentType))
	if err != nil || mediaType != echo.MIMEApplicationJSON {
		return echo.ErrUnsupportedMediaType
	}

	decoder := json.NewDecoder(req.Body)
	if err := decoder.Decode(dst); err != nil {
		return jsonError(err)
	}
	if *dst == nil {
		return invalidJSON()
	}

	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return jsonError(err)
	}
	return nil
}

// bindValidatedJSON validates a request body after decoding it.
func bindValidatedJSON[T any](c echo.Context, dst **T) error {
	if err := bindJSON(c, dst); err != nil {
		return err
	}
	return c.Validate(*dst)
}

func jsonError(err error) error {
	if errors.Is(err, echo.ErrStatusRequestEntityTooLarge) {
		return err
	}
	return invalidJSON()
}

func invalidJSON() error {
	return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "invalid request body", "Send one valid JSON object")
}
