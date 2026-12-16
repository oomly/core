package v1

import (
	"errors"
	"grow-together/internal/db"
	"grow-together/pkg/apierror"
	"grow-together/pkg/apiresponse"
	"grow-together/pkg/validate"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type userInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

func bindUser(c echo.Context) (userInput, error) {
	var input userInput
	if err := validate.Bind(c, &input); err != nil {
		if errors.Is(err, echo.ErrStatusRequestEntityTooLarge) {
			return input, err
		}
		return input, apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "invalid request body", "Send a JSON object with username and display_name")
	}
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if input.Username == "" || input.DisplayName == "" {
		return input, apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "username and display_name are required", "")
	}
	return input, nil
}

func userID(c echo.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "invalid user ID", "Use a UUID")
	}
	return id, nil
}

func (r *Router) createUser(c echo.Context) error {
	input, err := bindUser(c)
	if err != nil {
		return err
	}
	user, err := r.db.CreateUser(c.Request().Context(), input.Username, input.DisplayName)
	if err != nil {
		return userAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusCreated, user)
}

func (r *Router) getUser(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	user, err := r.db.GetUser(c.Request().Context(), id)
	if err != nil {
		return userAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusOK, user)
}

func (r *Router) updateUser(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	input, err := bindUser(c)
	if err != nil {
		return err
	}
	user, err := r.db.UpdateUser(c.Request().Context(), id, input.Username, input.DisplayName)
	if err != nil {
		return userAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusOK, user)
}

func (r *Router) deleteUser(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	if err := r.db.DeleteUser(c.Request().Context(), id); err != nil {
		return userAPIError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func userAPIError(err error) error {
	switch {
	case errors.Is(err, db.ErrUserNotFound):
		return apierror.New(http.StatusNotFound, apierror.CodeNotFound, "user not found", "")
	case errors.Is(err, db.ErrUsernameTaken):
		return apierror.New(http.StatusConflict, apierror.CodeConflict, "username already taken", "Choose another username")
	default:
		return err
	}
}
