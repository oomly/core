package v1

import (
	"net/http"

	"grow-together/pkg/apiresponse"

	"github.com/labstack/echo/v4"
)

func echoHandler(c echo.Context) error {
	var body *map[string]any
	if err := bindJSON(c, &body); err != nil {
		return err
	}

	return apiresponse.Resource(c, http.StatusOK, *body)
}
