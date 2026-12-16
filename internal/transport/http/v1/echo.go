package v1

import (
	"errors"
	"grow-together/pkg/apierror"
	"grow-together/pkg/apiresponse"
	"grow-together/pkg/validate"
	"net/http"

	"github.com/labstack/echo/v4"
)

func echoHandler(c echo.Context) error {
	var body map[string]any
	if err := validate.Bind(c, &body); err != nil {
		if errors.Is(err, echo.ErrStatusRequestEntityTooLarge) {
			return err
		}
		return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "invalid request body", "Ensure the request body is valid JSON")
	}

	return apiresponse.Resource(c, http.StatusOK, body)
}
