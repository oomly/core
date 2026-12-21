//go:build integration

package calendars_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"oomly/internal/db"
	"oomly/internal/models"
	"oomly/pkg/apierror"
	"oomly/tests/internal/testenv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func createUser(t *testing.T, d *db.DB, name string) uuid.UUID {
	t.Helper()
	user, err := d.CreateUser(t.Context(), name, name)
	require.NoError(t, err)
	return user.ID
}

func TestCalendar(t *testing.T) {
	t.Parallel()
	d := testenv.NewDatabase(t)
	server := testenv.NewServer(t, d)
	a, b, c := createUser(t, d, "alice"), createUser(t, d, "bob"), createUser(t, d, "carol")
	book := func(org, guest uuid.UUID, start, end string) testenv.Response {
		body := fmt.Sprintf(`{"organizer_id":"%s","participant_ids":["%s"],"starts_at":"2030-01-01T%s","ends_at":"2030-01-01T%s"}`, org, guest, start, end)
		return testenv.Request(t, server, http.MethodPost, "/api/v1/meetings", body, "application/json")
	}
	list := func(id uuid.UUID) testenv.Response {
		return testenv.Request(t, server, http.MethodGet, "/api/v1/users/"+id.String()+"/calendar?from=2030-01-01T10:30:00Z&to=2030-01-01T11:00:00Z", "", "")
	}
	type meeting struct {
		ID        uuid.UUID   `json:"id"`
		Organizer uuid.UUID   `json:"organizer_id"`
		Guests    []uuid.UUID `json:"participant_ids"`
		Start     time.Time   `json:"starts_at"`
	}
	calendar := func(id uuid.UUID) []meeting {
		t.Helper()
		res := list(id)
		require.Equal(t, http.StatusOK, res.Status, string(res.Body))
		var result struct {
			Data []meeting `json:"data"`
		}
		require.NoError(t, json.Unmarshal(res.Body, &result))
		require.NotNil(t, result.Data)
		return result.Data
	}
	require.Empty(t, calendar(a))
	testenv.CheckError(t, list(uuid.New()), 404, apierror.CodeNotFound)
	testenv.CheckError(t, book(a, uuid.New(), "10:00:00Z", "11:00:00Z"), 404, apierror.CodeNotFound)
	testenv.CheckError(t, book(a, a, "10:00:00Z", "11:00:00Z"), 400, apierror.CodeInvalidRequest)
	created := testenv.Resource[meeting](t, book(a, b, "14:00:00+04:00", "15:00:00+04:00"), 201)
	require.NotEqual(t, uuid.Nil, created.ID)
	require.Equal(t, a, created.Organizer)
	require.Equal(t, []uuid.UUID{b}, created.Guests)
	require.Equal(t, 10, created.Start.UTC().Hour())
	testenv.CheckError(t, book(c, a, "09:30:00Z", "10:01:00Z"), 409, apierror.CodeConflict)
	testenv.CheckError(t, book(b, c, "10:30:00Z", "11:30:00Z"), 409, apierror.CodeConflict)
	testenv.CheckError(t, book(c, b, "09:00:00Z", "12:00:00Z"), 409, apierror.CodeConflict)
	require.Equal(t, 201, book(a, c, "11:00:00Z", "12:00:00Z").Status)
	require.Equal(t, []meeting{created}, calendar(a))
	require.Equal(t, []meeting{created}, calendar(b))
	require.Empty(t, calendar(c))
	require.NoError(t, d.DeleteUser(t.Context(), b))
	created.Guests = []uuid.UUID{}
	require.Equal(t, []meeting{created}, calendar(a))
	require.NoError(t, d.DeleteUser(t.Context(), a))
	require.Equal(t, 201, book(c, createUser(t, d, "dan"), "11:00:00Z", "12:00:00Z").Status)
}

func TestConcurrentBookings(t *testing.T) {
	t.Parallel()
	d := testenv.NewDatabase(t)
	a, b := createUser(t, d, "alice"), createUser(t, d, "bob")
	start := time.Now().UTC()
	results := make(chan error, 2)
	ready := make(chan struct{})
	for _, pair := range [][2]uuid.UUID{{a, b}, {b, a}} {
		go func() {
			<-ready
			_, err := d.BookMeeting(t.Context(), models.Meeting{OrganizerID: pair[0], ParticipantIDs: []uuid.UUID{pair[1]}, StartsAt: start, EndsAt: start.Add(time.Hour)})
			results <- err
		}()
	}
	close(ready)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, models.ErrMeetingConflict)
}
