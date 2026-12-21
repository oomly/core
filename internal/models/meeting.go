package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrMeetingConflict = errors.New("participant already booked")

// Meeting lists invitees separately from the organizer.
type Meeting struct {
	ID             uuid.UUID
	OrganizerID    uuid.UUID
	ParticipantIDs []uuid.UUID
	StartsAt       time.Time
	EndsAt         time.Time
	CreatedAt      time.Time
}
