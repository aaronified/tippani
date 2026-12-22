package httpapi

// THE GRIMMORY HALF OF THE 15-MINUTE RUN (ADR-0962). The same tick that queues the Audiobookshelf syncs (abs_schedule.go)
// calls grimTick, so there is still ONE clock in the server and not two. It only looks at one table, queues nothing for a
// reader with no connection, no chosen library or a sign-in Grimmory refused, and queues nothing at all while TIPPANI_OFFLINE
// is on. It queues rather than runs: the queue's duplicate check (one grimmory.sync per reader) keeps it from overlapping a
// run the reader pressed, and the queue is what puts every run in Settings > Jobs with a log.

import (
	"errors"

	"tippani/internal/jobs"
	"tippani/internal/olog"
	"tippani/internal/outbound"
)

// grimTick queues one sync for every reader connected to Grimmory that has a library chosen and a working sign-in.
func (s *Server) grimTick() {
	if s.Jobs == nil || outbound.Off() {
		return
	}
	rows, err := s.Store.DB.Query(`SELECT c.user_id, u.username, u.is_admin FROM grimmory_connections c
		JOIN users u ON u.id = c.user_id WHERE c.needs_login = 0 AND c.libraries <> '[]' ORDER BY c.user_id`)
	if err != nil {
		olog.Printf("[grimmory] the scheduled sync could not read the connections: %v", err)
		return
	}
	var owners []jobs.Owner
	for rows.Next() {
		var o jobs.Owner
		var admin int
		if err := rows.Scan(&o.UserID, &o.Username, &admin); err != nil {
			rows.Close()
			return
		}
		o.IsAdmin = admin != 0
		owners = append(owners, o)
	}
	rows.Close()
	for _, o := range owners {
		o.Gen = s.Store.Generation()
		_, err := s.Jobs.Enqueue(o, grimSyncKind, "Grimmory", struct{}{}, 0, nil)
		var dup *jobs.ErrDuplicate
		switch {
		case err == nil, errors.As(err, &dup):
			// queued, or one is already waiting or running for this reader
		case errors.Is(err, jobs.ErrClosed):
			return
		default:
			olog.Printf("[grimmory] the scheduled sync for %s was not queued: %v", o.Username, err)
		}
	}
}
