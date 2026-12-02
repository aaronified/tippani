# ADR-0940: The Audiobookshelf connection is set up in the app and on the web page, with no player

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner, 2 December 2026: "make it so that I can control the server from the app directly (as is there for all other options anyway). I will set up the abs connection in the app itself. Server webpage needs the options, but no need for audiobook playing options." Then, on the mockup "Audiobookshelf Settings" and its four decisions: "works."

**What was decided.**

1. **The app sets up the connection.** Settings, Server, Audiobookshelf: address, username and password to connect; the chosen libraries; Sync now; Disconnect. It uses the routes of [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md). Four states are drawn: not connected, connected, needs signing in again, and cannot be done (server too old, Audiobookshelf unreachable, server in offline mode). Each message stays on the screen and is not a toast. Sync now returns at once and nothing is greyed out while it runs.
2. **The server's web page has the same options and no player.** A card in Settings with address, username, password, libraries, last sync with a link to its job, Sync now, Save and Disconnect. No listening, browsing or playing: Audiobookshelf's own site and apps are the better fit on desktop and iOS, and the Android app is where Tippani's extra features go.
3. **The phone's old sign-in is handed to the server once.** The first time Audiobookshelf settings is opened after the update, the app asks for the password once, connects the server, and then stops holding its own sign-in. Until then everything works as before. The server cannot take over the phone's tokens, because it signs in with a password.
4. **When the server is down**, downloaded and already-started books keep playing, including on Android Auto. Browsing and starting something new wait for the server, with a plain message, and retry by themselves.
5. **Every signed-in reader sees the card**, for their own connection, as on the phone.
6. **The app switches in small steps**, each its own update: the connection screen, then progress, then browse, then bookmarks and sessions, then the player and Android Auto, then the old sign-in code goes.

**Why.** The server already holds the connection ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)) and now has the gateway ([ADR-0938](ADR-0938-Audiobookshelf-Control-Goes-Through-The-Server-Audio-Stays-Direct.md), [ADR-0939](ADR-0939-The-Gateway-Is-An-Allowlisted-Pass-Through-Not-A-Rewrite.md)); what is missing is the place to set it up. One password prompt is the cost of not keeping two sign-ins alive.

**Rejected.** A player or browse on the web page: it would duplicate Audiobookshelf's own web app. Switching the player in one release: Android Auto cannot call the Tippani server yet, so it changes last.

**Costs.** An old server cannot be connected from the app; the screen says so and the phone keeps its direct sign-in until the server is updated. A reader with an ABS that uses only browser (OpenID) sign-in cannot connect, as in ADR-0937.
