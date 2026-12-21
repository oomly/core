package v1

import (
	"errors"
	"net/http"
	"oomly/internal/models"
	"oomly/internal/transport/http/v1/requestbody"
	"oomly/internal/transport/http/v1/responsebody"
	"oomly/internal/usecase/calendars"
	"oomly/pkg/apierror"
	"oomly/pkg/apiresponse"
	"time"

	"github.com/labstack/echo/v4"
)

func (r *Router) bookMeeting(c echo.Context) error {
	var input *requestbody.Meeting
	if err := bindJSON(c, &input); err != nil {
		return err
	}
	m, err := r.calendars.Book(c.Request().Context(), models.Meeting{
		OrganizerID: input.OrganizerID, ParticipantIDs: input.ParticipantIDs,
		StartsAt: input.StartsAt, EndsAt: input.EndsAt,
	})
	if err != nil {
		return calendarAPIError(err)
	}
	return apiresponse.Resource(c, http.StatusCreated, responsebody.NewMeeting(m))
}

func (r *Router) listMeetings(c echo.Context) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	from, fromErr := time.Parse(time.RFC3339, c.QueryParam("from"))
	to, toErr := time.Parse(time.RFC3339, c.QueryParam("to"))
	if fromErr != nil || toErr != nil {
		return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, "invalid calendar period", "Use RFC3339 timestamps for from and to")
	}
	meetings, err := r.calendars.List(c.Request().Context(), id, from, to)
	if err != nil {
		return calendarAPIError(err)
	}
	data := make([]responsebody.Meeting, len(meetings))
	for i, m := range meetings {
		data[i] = responsebody.NewMeeting(m)
	}
	return apiresponse.Collection(c, http.StatusOK, data, apiresponse.CollectionMeta{Limit: len(data), Total: len(data)})
}

func calendarAPIError(err error) error {
	switch {
	case errors.Is(err, calendars.ErrPeriod), errors.Is(err, calendars.ErrParticipants):
		return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, err.Error(), "")
	case errors.Is(err, models.ErrMeetingConflict):
		return apierror.New(http.StatusConflict, apierror.CodeConflict, "participant already booked", "Choose another time")
	default:
		return userAPIError(err)
	}
}
