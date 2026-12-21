// Package calendars manages meeting bookings and user calendars.
package calendars

import (
	"context"
	"errors"
	"oomly/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrParticipants = errors.New("provide an organizer and one distinct invitee")
	ErrPeriod       = errors.New("provide a start time before the end time")
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=calendars.go -destination=mocks/repository.go -package=mocks

type Repository interface {
	BookMeeting(ctx context.Context, meeting models.Meeting) (models.Meeting, error)
	ListMeetings(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]models.Meeting, error)
}

type UseCase struct{ repo Repository }

func New(repo Repository) *UseCase { return &UseCase{repo: repo} }

func (u *UseCase) Book(ctx context.Context, m models.Meeting) (models.Meeting, error) {
	if m.OrganizerID == uuid.Nil || len(m.ParticipantIDs) != 1 || m.ParticipantIDs[0] == uuid.Nil || m.ParticipantIDs[0] == m.OrganizerID {
		return models.Meeting{}, ErrParticipants
	}
	if !validPeriod(m.StartsAt, m.EndsAt) {
		return models.Meeting{}, ErrPeriod
	}
	return u.repo.BookMeeting(ctx, m)
}

func (u *UseCase) List(ctx context.Context, id uuid.UUID, from, to time.Time) ([]models.Meeting, error) {
	if !validPeriod(from, to) {
		return nil, ErrPeriod
	}
	return u.repo.ListMeetings(ctx, id, from, to)
}

// PostgreSQL stores timestamps with microsecond precision.
func validPeriod(from, to time.Time) bool {
	return !from.IsZero() && !to.IsZero() && from.Truncate(time.Microsecond).Before(to.Truncate(time.Microsecond))
}
