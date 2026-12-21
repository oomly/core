package responsebody

import (
	"oomly/internal/models"
	"time"

	"github.com/google/uuid"
)

type Meeting struct {
	ID             uuid.UUID   `json:"id"`
	OrganizerID    uuid.UUID   `json:"organizer_id"`
	ParticipantIDs []uuid.UUID `json:"participant_ids"`
	StartsAt       time.Time   `json:"starts_at"`
	EndsAt         time.Time   `json:"ends_at"`
	CreatedAt      time.Time   `json:"created_at"`
}

func NewMeeting(m models.Meeting) Meeting {
	return Meeting{
		ID: m.ID, OrganizerID: m.OrganizerID, ParticipantIDs: m.ParticipantIDs,
		StartsAt: m.StartsAt.UTC(), EndsAt: m.EndsAt.UTC(), CreatedAt: m.CreatedAt.UTC(),
	}
}
