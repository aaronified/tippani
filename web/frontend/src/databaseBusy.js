// databaseBusy.js — the database door's refusal, heard once for the whole app.
//
// The server answers 503 with code TIP-HTTP-002 when no database connection came
// free in time (issue #40), and the request changed nothing. Any request can meet
// it, so api.js's send() reports it here, and App shows its busy screen. Every
// caller still gets its own {ok:false} as before.
//
// Its own module, not a line in api.js: it holds listeners, not anything a server
// sent, and beside api.js's fetch it read to the session-cache guard as a cached
// response.

export const DATABASE_BUSY = 'TIP-HTTP-002'
// AND A SESSION THE SERVER COULD NOT READ (#49): the same database not answering,
// met one step later. It used to answer 401, which the app reads as signed out.
export const SESSION_UNREADABLE = 'TIP-AUTH-003'

export const busyCode = (code) => code === DATABASE_BUSY || code === SESSION_UNREADABLE
export const isDatabaseBusy = (r) => r?.status === 503 && busyCode(r?.data?.code)

const listeners = new Set()

// onDatabaseBusy(fn) calls fn with the refusal's code whenever a request meets it,
// and returns the unsubscribe, which is what a React effect's cleanup wants.
export function onDatabaseBusy(fn) {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function reportIfDatabaseBusy(r) {
  if (isDatabaseBusy(r)) for (const fn of listeners) fn(r.data.code)
}
