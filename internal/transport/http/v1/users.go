package v1

import (
	"errors"
	"grow-together/internal/db"
	"grow-together/pkg/apierror"
	"grow-together/pkg/apiresponse"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type userInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

func bindUser(c echo.Context) (userInput, error) {
	var input *userInput
	if err := bindJSON(c, &input); err != nil {
		return userInput{}, err
	}
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if input.Username == "" || input.DisplayName == "" {
		return userInput{}, apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "username and display_name are required", "")
	}
	if utf8.RuneCountInString(input.Username) > 64 || utf8.RuneCountInString(input.DisplayName) > 100 {
		return userInput{}, apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "username or display_name is too long", "Use up to 64 characters for username and 100 for display_name")
	}
	return *input, nil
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
