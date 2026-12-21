package db

import (
	"context"
	"fmt"
	"oomly/internal/models"
	"time"

	dbsql "oomly/internal/db/internal"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (d *DB) BookMeeting(ctx context.Context, m models.Meeting) (models.Meeting, error) {
	ids := append([]uuid.UUID{m.OrganizerID}, m.ParticipantIDs...)
	opts := pgx.TxOptions{IsoLevel: pgx.ReadCommitted}
	err := pgx.BeginTxFunc(ctx, d.pool, opts, func(tx pgx.Tx) error {
		q := d.queries.WithTx(tx)
		// Lock in UUID order, then take a fresh snapshot for the conflict check.
		locked, err := q.LockParticipants(ctx, ids)
		if err != nil {
			return fmt.Errorf("lock participants: %w", err)
		}
		if len(locked) != len(ids) {
			return models.ErrUserNotFound
		}
		busy, err := q.HasMeetingConflict(ctx, dbsql.HasMeetingConflictParams{
			Ids: ids, StartsAt: m.StartsAt, EndsAt: m.EndsAt,
		})
		if err != nil {
			return fmt.Errorf("check availability: %w", err)
		}
		if busy {
			return models.ErrMeetingConflict
		}
		row, err := q.CreateMeeting(ctx, dbsql.CreateMeetingParams{
			OrganizerID: m.OrganizerID, StartsAt: m.StartsAt, EndsAt: m.EndsAt,
		})
		if err != nil {
			return fmt.Errorf("create meeting: %w", err)
		}
		if err := q.AddParticipants(ctx, dbsql.AddParticipantsParams{MeetingID: row.ID, Ids: ids}); err != nil {
			return fmt.Errorf("add participants: %w", err)
		}
		m.ID, m.CreatedAt = row.ID, row.CreatedAt
		m.StartsAt, m.EndsAt = row.StartsAt, row.EndsAt
		return nil
	})
	if err != nil {
		return models.Meeting{}, fmt.Errorf("book meeting: %w", err)
	}
	return m, nil
}

func (d *DB) ListMeetings(ctx context.Context, id uuid.UUID, from, to time.Time) ([]models.Meeting, error) {
	if _, err := d.GetUser(ctx, id); err != nil {
		return nil, err
	}
	rows, err := d.queries.ListMeetings(ctx, dbsql.ListMeetingsParams{UserID: id, Since: from, Until: to})
	if err != nil {
		return nil, fmt.Errorf("list meetings: %w", err)
	}
	meetings := make([]models.Meeting, len(rows))
	for i, row := range rows {
		meetings[i] = models.Meeting{
			ID: row.ID, OrganizerID: row.OrganizerID, ParticipantIDs: row.ParticipantIds,
			StartsAt: row.StartsAt, EndsAt: row.EndsAt, CreatedAt: row.CreatedAt,
		}
	}
	return meetings, nil
}
