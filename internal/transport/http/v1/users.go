package v1

import (
	"errors"
	"net/http"
	"oomly/internal/models"
	"oomly/internal/transport/http/v1/requestbody"
	"oomly/internal/transport/http/v1/responsebody"
	"oomly/internal/usecase/users"
	"oomly/pkg/apierror"
	"oomly/pkg/apiresponse"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func userID(c echo.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "invalid user ID", "Use a UUID")
	}
	return id, nil
}

func (r *Router) createUser(c echo.Context) error {
	var input *requestbody.User
	if bindErr := bindValidatedJSON(c, &input); bindErr != nil {
		return bindErr
	}
	user, err := r.users.Create(c.Request().Context(), input.Username, input.DisplayName)
	if err != nil {
		return userAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusCreated, responsebody.NewUser(user))
}

func (r *Router) getUser(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	user, err := r.users.Get(c.Request().Context(), id)
	if err != nil {
		return userAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusOK, responsebody.NewUser(user))
}

func (r *Router) updateUser(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	var input *requestbody.User
	if bindErr := bindValidatedJSON(c, &input); bindErr != nil {
		return bindErr
	}
	user, err := r.users.Update(c.Request().Context(), id, input.Username, input.DisplayName)
	if err != nil {
		return userAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusOK, responsebody.NewUser(user))
}

func (r *Router) deleteUser(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	if err := r.users.Delete(c.Request().Context(), id); err != nil {
		return userAPIError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func userAPIError(err error) error {
	switch {
	case errors.Is(err, users.ErrNamesRequired):
		return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "username and display_name are required", "")
	case errors.Is(err, users.ErrNamesTooLong):
		return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "username or display_name is too long", "Use up to 64 characters for username and 100 for display_name")
	case errors.Is(err, models.ErrUserNotFound):
		return apierror.New(http.StatusNotFound, apierror.CodeNotFound, "user not found", "")
	case errors.Is(err, models.ErrUsernameTaken):
		return apierror.New(http.StatusConflict, apierror.CodeConflict, "username already taken", "Choose another username")
	default:
		return err
	}
}
