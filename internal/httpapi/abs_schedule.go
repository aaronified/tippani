package httpapi

// THE 15-MINUTE RUN (ADR-0937, ADR-0962). Every fifteen minutes the server queues a sync for each reader who is connected to
// Audiobookshelf and has chosen a library, so progress made in ABS or on the shelf meets in the middle without anyone
// pressing anything, and a sync for each reader connected to Grimmory (grimmory_schedule.go). It is ONE clock with two
// queues: Grimmory did not get a timer of its own.
//
// IT IS THE ONE THING IN THIS SERVER THAT WAKES ON A CLOCK, and the owner asked for it: "Tippani server will handle the
// integration with ABS", and the app it replaces synced every time it was opened. CLAUDE.md's invariant ("nothing wakes on
// a timer") says a clock is a design discussion first; this is that discussion's outcome and ADR-0937 records it.
// What keeps the cost of an idle box at nothing: the timer only looks at one table, it queues nothing for a reader
// with no connection or no chosen library, and it queues nothing at all while TIPPANI_OFFLINE is on.
//
// It queues rather than runs. The queue's duplicate check (one abs.sync per reader, same params) is what keeps it from
// overlapping a run the reader pressed, and the queue is what puts every run in Settings > Jobs with a log.
// serve() starts it after the kinds are registered and stops it first when the server shuts down.

import (
	"errors"
	"sync"
	"time"

	"tippani/internal/jobs"
	"tippani/internal/olog"
	"tippani/internal/outbound"
)

// absEvery is the time between scheduled syncs.
const absEvery = 15 * time.Minute

// StartSchedule starts the timer and returns what stops it. Each tick queues the Audiobookshelf syncs and the Grimmory
// syncs. It waits for a pass in hand, so a shutdown does not leave a half-queued round behind.
func (s *Server) StartSchedule(every time.Duration) (stop func()) {
	if every <= 0 {
		every = absEvery
	}
	quit := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-quit:
				return
			case <-t.C:
				s.absTick()
				s.grimTick()
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(quit)
			wg.Wait()
		})
	}
}

// absTick queues one sync for every connected reader that has a library chosen and a working sign-in.
func (s *Server) absTick() {
	if s.Jobs == nil || outbound.Off() {
		return
	}
	rows, err := s.Store.DB.Query(`SELECT c.user_id, u.username, u.is_admin FROM abs_connections c
		JOIN users u ON u.id = c.user_id WHERE c.needs_login = 0 AND c.libraries <> '[]' ORDER BY c.user_id`)
	if err != nil {
		olog.Printf("[abs] the scheduled sync could not read the connections: %v", err)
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
		_, err := s.Jobs.Enqueue(o, absSyncKind, "Audiobookshelf", struct{}{}, 0, nil)
		var dup *jobs.ErrDuplicate
		switch {
		case err == nil, errors.As(err, &dup):
			// queued, or one is already waiting or running for this reader
		case errors.Is(err, jobs.ErrClosed):
			return
		default:
			olog.Printf("[abs] the scheduled sync for %s was not queued: %v", o.Username, err)
		}
	}
}
