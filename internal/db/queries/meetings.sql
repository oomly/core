-- name: LockParticipants :many
SELECT id FROM users WHERE id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY id FOR UPDATE;

-- name: HasMeetingConflict :one
SELECT EXISTS (
    SELECT 1 FROM meeting_participants p
    JOIN meetings m ON m.id = p.meeting_id
    WHERE p.user_id = ANY(sqlc.arg(ids)::uuid[])
      AND m.starts_at < sqlc.arg(ends_at)
      AND m.ends_at > sqlc.arg(starts_at)
);

-- name: CreateMeeting :one
INSERT INTO meetings (organizer_id, starts_at, ends_at)
VALUES ($1, $2, $3) RETURNING *;

-- name: AddParticipants :exec
INSERT INTO meeting_participants (meeting_id, user_id)
SELECT sqlc.arg(meeting_id)::uuid, unnest(sqlc.arg(ids)::uuid[]);

-- name: ListMeetings :many
SELECT m.*, ARRAY(
    SELECT other.user_id FROM meeting_participants other
    WHERE other.meeting_id = m.id AND other.user_id <> m.organizer_id
    ORDER BY other.user_id
)::uuid[] AS participant_ids
FROM meeting_participants p
JOIN meetings m ON m.id = p.meeting_id
WHERE p.user_id = $1 AND m.starts_at < sqlc.arg(until) AND m.ends_at > sqlc.arg(since)
ORDER BY m.starts_at, m.id;
