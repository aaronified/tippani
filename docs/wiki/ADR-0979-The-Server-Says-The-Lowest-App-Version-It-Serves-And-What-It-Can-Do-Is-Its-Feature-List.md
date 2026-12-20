# ADR-0979: The server says the lowest app version it serves, and what it can do is its feature list

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built; API revision 33. The owner, 20 December 2026, on the Android app showing "Connected" against a server too old for it: the server must state what it requires of the app, and what the app's features need of the server must be knowable from the server's own answer. The shape is Claude's choice, open to the owner's reversal.

**What was decided.**

1. **`GET /capabilities` ([ADR-0571](ADR-0571-An-Unauthenticated-Api-Capabilities-Handshake.md)) gains `min_app_version`**: a dotted version string, the lowest Tippani Android app version this server still serves. It is `0.2.0`, the first app release that asked the handshake at all, because `min_client_revision` is still 1 and nothing an app relies on has been removed. It is one constant, `minAppVersion` in `internal/httpapi/capabilities_handler.go`, and it rises only in the same commit as `minClientRevision`, to the first app release built for the new floor.
2. **It says the same thing as `min_client_revision`, in words a reader can act on.** The app knows its own version and can print "Update the app to 0.2.0 or newer"; a revision number means nothing to the person holding the phone. The integer stays, because the app already compares it.
3. **What a server can do is the `features` list it already sends, and nothing new.** A screen asks for its feature's name (`grimmory-sync`, `koreader-setup`, `speech-models` …) rather than comparing the server's version with one typed into the app. No map from feature to the server version that introduced it was added: the server keeps no such record, and inventing one from the changelog would be a second copy that drifts. It would not help either — **a server too old for a feature cannot name the version that brings it**, because that version did not exist when it was built. Which release to update to is therefore the app's knowledge, and the server's part is to say plainly whether it has the feature.
4. **Backward compatible both ways.** An older app ignores the unknown field. An older server's answer lacks it, which an app reads as no minimum, the same as `min_client_revision` defaulting to 1.

**Instead of.** Turning `features` into a map of name to version (rejected: the app reads it as a list, so every installed app would lose every feature at once); a separate endpoint (rejected: the app already asks this one before it holds a token, on pairing and on resume); `min_client_revision` alone (rejected: it cannot be shown to a reader).

**What it costs.** One more number to raise by hand when a floor rises; the comment on the constant says when.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
