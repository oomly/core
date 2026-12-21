package requestbody

import (
	"time"

	"github.com/google/uuid"
)

type Meeting struct {
	OrganizerID    uuid.UUID   `json:"organizer_id"`
	ParticipantIDs []uuid.UUID `json:"participant_ids"`
	StartsAt       time.Time   `json:"starts_at"`
	EndsAt         time.Time   `json:"ends_at"`
}
