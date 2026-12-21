package calendars_test

import (
	"oomly/internal/models"
	"oomly/internal/usecase/calendars"
	"oomly/internal/usecase/calendars/mocks"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestValidation(t *testing.T) {
	t.Parallel()
	uc := calendars.New(mocks.NewMockRepository(gomock.NewController(t)))
	id := uuid.New()
	start := time.Now().UTC().Truncate(time.Second)
	m := models.Meeting{OrganizerID: id, StartsAt: start, EndsAt: start.Add(time.Hour)}
	for _, ids := range [][]uuid.UUID{nil, {id}, {uuid.Nil}, {uuid.New(), uuid.New()}} {
		m.ParticipantIDs = ids
		_, err := uc.Book(t.Context(), m)
		require.ErrorIs(t, err, calendars.ErrParticipants)
	}
	m.ParticipantIDs = []uuid.UUID{uuid.New()}
	for _, end := range []time.Time{start, start.Add(-time.Hour), start.Add(time.Nanosecond)} {
		m.EndsAt = end
		_, err := uc.Book(t.Context(), m)
		require.ErrorIs(t, err, calendars.ErrPeriod)
		_, err = uc.List(t.Context(), id, start, end)
		require.ErrorIs(t, err, calendars.ErrPeriod)
	}
}
