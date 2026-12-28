# Configuration and deployment

Source of truth: this wiki page.

Everything about running Tippani past the one-line quick start in the [README](https://github.com/aaronified/tippani#quick-start): the settings, one-click updates, single sign-on, sign-in by a reverse proxy, Pushover, connecting your Audiobookshelf, Grimmory, KOReader and Readest, the dashboard widget and running without Docker. What was decided and why is in the [ADRs](ADR-Index.md); a log code (`TIP-*`) is in [Troubleshooting](Troubleshooting.md).

Metadata keys (TMDB, TheTVDB, Google Books) are set **in the app**, under Settings › Connections. The web page never shows
a saved key again; an admin's paired Android app can read them, to look things up itself. The published
images include built-in TMDB and TheTVDB credentials, so films and shows work with nothing configured; a key you
save always wins. A binary you build yourself has no built-in key until you pass
`make build TMDB_TOKEN=… TVDB_TOKEN=…`.

| Setting | Default | What it does |
| :-- | :-- | :-- |
| `/data` volume | `tippani-data` | Everything Tippani keeps: the database (your library, and 30 days of jobs and logs), covers, translations and backups. Must be writable by uid 65532. |
| `TIPPANI_BIND` | `0.0.0.0:8080` in the image | Listen address. Publish `127.0.0.1:8080:8080` to keep it local behind a proxy or VPN. |
| `TIPPANI_TLS_CERT` / `TIPPANI_TLS_KEY` | unset | A PEM certificate and key. Tippani then serves HTTPS itself and picks up renewals automatically. |
| `TIPPANI_COOKIE_SECURE` | `0` | Set `1` when a proxy in front handles HTTPS. |
| `TIPPANI_TRUSTED_PROXY` | `0` | Set `1` to trust `X-Forwarded-*` headers from your proxy. |
| `TIPPANI_OFFLINE` | `0` | Set `1` to block every outside connection except sign-in to your own identity provider. Your library still works. |
| `TIPPANI_OIDC_*` | unset | Single sign-on. See below. |
| `TIPPANI_FORWARD_AUTH_USER_HEADER` / `_PROXIES` / `_CREATE` | unset | Sign in by your reverse proxy (Authelia, Authentik, Tinyauth). Off unless the header, `TIPPANI_TRUSTED_PROXY=1` and the proxy's address are all set. See below. |
| `TIPPANI_PUSHOVER_TOKEN` | unset | A shared Pushover app token, so each reader only needs their own user key. |
| `TIPPANI_DOCKER_HOST` | unset | Docker Engine address for one-click updates, e.g. `tcp://dockerproxy:2375`. |
| `TIPPANI_LOG_LEVEL` | `info` | `debug` for detailed logs. Every `TIP-*` code is in [Troubleshooting](Troubleshooting.md). |

**Commands** (`docker exec -i tippani /tippani …`): `user add <name>`, `user passwd <name>`, `user del <name>`
(passwords read from stdin), `notify daily`, `healthcheck`, `version`.

<details>
<summary><strong>More settings</strong></summary>

| Setting | Default | What it does |
| :-- | :-- | :-- |
| `TIPPANI_DATA` | `/data` in the image | Data directory. |
| `TIPPANI_DOCKER_SOCK` | `/var/run/docker.sock` | Where a mounted Docker socket is. |
| `TIPPANI_UPDATER_IMAGE` | `nickfedor/watchtower` | The one-shot image an update uses to recreate the container. |
| `TIPPANI_OIDC_REDIRECT_URL` | derived | Set it if your proxy rewrites the host and is not trusted. |
| `TIPPANI_OIDC_SCOPES` | `profile email` | Extra scopes beside `openid`. |
| `GOMAXPROCS` · `GOMEMLIMIT` · `GOGC` | Go defaults | Runtime limits for a busy NAS. |

**TheTVDB's free key needs your subscriber PIN** beside it; both fields are in Settings › Connections.

**Plain-file backup.** On the host: `sqlite3 tippani.db "VACUUM INTO 'backup.db'"` against the `/data` folder.

</details>

<details>
<summary><strong>One-click updates</strong></summary>

Settings › Updates & logs can pull the new image and restart the container. Give it Docker access through a socket proxy
rather than the socket itself:

```yaml
services:
  dockerproxy:
    image: tecnativa/docker-socket-proxy
    restart: unless-stopped
    environment:
      CONTAINERS: 1
      IMAGES: 1
      POST: 1
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
    networks: [tippani-internal]

  tippani:
    image: ghcr.io/aaronified/tippani:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    volumes:
      - tippani-data:/data
    environment:
      TIPPANI_DOCKER_HOST: tcp://dockerproxy:2375
    networks: [default, tippani-internal]

networks:
  tippani-internal:
    internal: true

volumes:
  tippani-data:
```

Or mount the socket directly: `-v /var/run/docker.sock:/var/run/docker.sock:ro` plus
`group_add: ["<your docker group id>"]` (`stat -c %g /var/run/docker.sock` prints it), since the image does not run as root.
One-click updates only work on a moving tag such as `:latest`.

> [!WARNING]
> Updating means creating and starting containers, which is powerful access to your Docker host. The proxy narrows
> it (no socket in Tippani's container, most endpoints blocked) but does not remove it. Only turn it on if you
> want one-click updates.

</details>

<details>
<summary><strong>Single sign-on (Authelia example)</strong></summary>

Any OpenID Connect provider works: Authelia, Authentik, Keycloak, Pocket ID, Zitadel.

1. **Register Tippani with your provider**, with the redirect URI `https://<your tippani>/api/auth/oidc/callback`,
   PKCE `S256`, and client auth `client_secret_basic`. For Authelia:

   ```yaml
   identity_providers:
     oidc:
       clients:
         - client_id: 'tippani'
           client_name: 'Tippani'
           client_secret: '$pbkdf2-sha512$310000$…'   # the digest, see below
           public: false
           authorization_policy: 'two_factor'
           require_pkce: true
           pkce_challenge_method: 'S256'
           redirect_uris:
             - 'https://tippani.example.com/api/auth/oidc/callback'
           scopes: ['openid', 'profile', 'email']
           response_types: ['code']
           grant_types: ['authorization_code']
           token_endpoint_auth_method: 'client_secret_basic'
   ```

   `authelia crypto hash generate pbkdf2 --variant sha512 --random --random.length 72 --random.charset rfc3986`
   prints a password (for Tippani) and its digest (for `client_secret`).

2. **Point Tippani at it:**

   ```yaml
   environment:
     TIPPANI_OIDC_ISSUER: "https://auth.example.com"
     TIPPANI_OIDC_CLIENT_ID: "tippani"
     TIPPANI_OIDC_CLIENT_SECRET: "<the password from step 1>"
     TIPPANI_OIDC_NAME: "Authelia"
     TIPPANI_COOKIE_SECURE: "1"
     TIPPANI_TRUSTED_PROXY: "1"
   ```

3. **Each reader links their account once.** No screen has a button for it. Sign in with your password, then open
   `https://<your tippani>/api/auth/oidc/login?link=1` in the same browser and sign in at Authelia. Profile says the
   account is linked, and "Sign in with Authelia" works from then on. Your password keeps working too. A copy of
   Tippani added to a phone's home screen has no address bar, so use the browser; the link belongs to the account.
   The Android app cannot link one.

Optional: `TIPPANI_OIDC_AUTO_CREATE=1` creates accounts for new identities, and `TIPPANI_OIDC_LINK_USERNAME=1`
links an identity to the account with the same username. Only use the second if people can't choose their own
username at the provider. A failed sign-in logs `TIP-AUTH-001` with the reason.

</details>

<details>
<summary><strong>Sign in by your proxy (Authelia forward-auth)</strong></summary>

If Authelia (or Authentik, Tinyauth) already guards Tippani at your reverse proxy, Tippani can take the name it
passes along and sign that reader in with no second screen. It is **off** unless all three of these are set:

```yaml
environment:
  TIPPANI_TRUSTED_PROXY: "1"
  TIPPANI_FORWARD_AUTH_USER_HEADER: "Remote-User"          # Authelia's. Authentik: X-authentik-username
  TIPPANI_FORWARD_AUTH_PROXIES: "172.18.0.0/16"            # the proxy's address as Tippani sees it
```

- **The header is trusted from the proxy's address and from nowhere else.** A header is only a claim, and anything
  that can reach Tippani's port can type one, so Tippani refuses to switch this on without the address list and says
  so once in its log (`TIP-AUTH-002`). The address is the one the connection comes from; `X-Forwarded-For` is not
  used for this.
- **The name must match an existing account** (letters in any case). A name Tippani does not know is refused with
  words on the sign-in screen, and nothing is created, unless you also set `TIPPANI_FORWARD_AUTH_CREATE=1`. That
  makes a reader whose password nobody knows; on an empty server the first one becomes the admin, as it does for
  single sign-on, which is why this is its own switch.
- **Phones and KOReader keep their device token.** A request that carries `Authorization: Bearer` is never changed by
  the header. Let those through the proxy without the Authelia check, because a phone cannot answer a login page.
- **Log out gives way to words.** Tippani cannot end a session the proxy keeps vouching for, so Profile says to sign
  out of the proxy instead.
- Passwords and single sign-on keep working either way.

A Caddy sketch, from the Caddy and Authelia documentation. **It has not been run against a real Caddy**, so check the
`uri` against your Authelia version:

```caddy
tippani.example.com {
	# a phone or KOReader sends a device token: no login page for them
	@token header Authorization Bearer*
	handle @token {
		reverse_proxy tippani:8080
	}
	handle {
		forward_auth authelia:9091 {
			uri /api/authz/forward-auth
			copy_headers Remote-User Remote-Groups Remote-Email Remote-Name
		}
		reverse_proxy tippani:8080
	}
}
```

</details>

<details>
<summary><strong>Pushover notifications</strong></summary>

1. Create an app at [pushover.net/apps/build](https://pushover.net/apps/build) and copy its token. Set it once as
   `TIPPANI_PUSHOVER_TOKEN`, or let each reader paste their own.
2. In Profile › Notifications, paste your Pushover user key, save, and send a test.
3. Choose what reaches you: the daily review, large imports, long metadata fetches, and (for admins) backups.

The daily message needs one line in the host's cron, since Tippani has no timer of its own:

```cron
0 8 * * * docker exec tippani /tippani notify daily
```

</details>

<details>
<summary><strong>Dashboard widget (gethomepage)</strong></summary>

Shows numbers from your library: works, quotes, forgotten and mastered, and two about the library scan: `found`
(files the scan proposed that nobody has accepted or refused yet) and `scanning` (scans queued or running now, 0 when idle).
In Profile › Dashboard widget press **Make a key**, then copy the YAML it shows into gethomepage's `services.yaml`.
The key is shown once, and it can only read those numbers: no names, paths or titles.

<p align="center">
  <img src="https://raw.githubusercontent.com/aaronified/tippani/main/docs/img/homepage-widget.png" width="560" alt="The Tippani widget on a gethomepage dashboard, marked healthy: 41 works, 863 quotes, 39 forgot, 19 mastered">
</p>

```yaml
- Tippani:
    href: https://tippani.example.com
    widget:
      type: customapi
      url: https://tippani.example.com/api/widget
      headers:
        X-API-Key: tpw_…
      mappings:
        - { field: works, label: Works }
        - { field: quotes, label: Quotes }
        - { field: forgot, label: Forgot }
        - { field: mastered, label: Mastered }
        # optional:
        # - { field: found, label: Found files }
        # - { field: scanning, label: Scanning }
```

</details>

<details>
<summary><strong>Your own Audiobookshelf, Grimmory, KOReader and Readest</strong></summary>

Each reader connects their own, from Settings › Connections; nothing here is on unless a reader does it.

- **Audiobookshelf and Grimmory** each have a card there. Tippani signs in as the reader, and a fifteen-minute run keeps a
  connected one in step (the only clock the server has, and it queues nothing while `TIPPANI_OFFLINE` is on). An address that
  is plain `http` and not on a private network is refused, because a password would cross the internet in the clear; set
  `TIPPANI_ABS_ALLOW_HTTP=1` or `TIPPANI_GRIMMORY_ALLOW_HTTP=1` to allow it
  ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md),
  [ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md)).
- **KOReader** has a card too: make a pairing code, type it into the plugin
  ([tippani.koreader](https://github.com/aaronified/tippani.koreader), alpha, not yet run on a device), and the card shows the
  steps as Tippani hears from the device. Books in a library folder can be put on a device's shelf. Pairing a second device
  under a name already used numbers it (`Kobo 2`), so each device's shelf is told apart
  ([ADR-0974](ADR-0974-The-Web-Has-A-KOReader-Card-In-Settings-And-A-KOReader-Button-On-A-Book-That-Is-A-Panel-Of-Tick-Boxes.md),
  [ADR-0976](ADR-0976-Every-KOReader-And-Readest-Has-A-Name-Of-Its-Own-And-A-Shelf-Named-For-It.md)).
- **Readest** uses the same credential in its KOReader sync screen: the server address followed by `/api/kosync`, any
  username, the credential as the password. Only the reading place is synced
  ([ADR-0975](ADR-0975-Tippani-Speaks-The-Kosync-Protocol-To-Readest-Over-A-Books-One-Place.md)).
- **The OPDS catalogue** at `/opds/` lists a reader's ebooks from the library folders for KOReader's catalogue browser or any
  OPDS 1.2 app, with the same credential as the basic-auth password
  ([ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md)).
  A KOReader credential reaches every ebook in a library folder, so delete a device's credential when it is gone.
- **Behind a login proxy**, let `/opds/`, `/api/kosync` and `/api/koreader/` through without the proxy's check: an e-reader
  cannot answer a login page.

</details>

<details>
<summary><strong>Without Docker</strong></summary>

Go 1.27+ builds it. Node is only needed to rebuild the interface.

```sh
make build                                                        # -> bin/tippani
./bin/tippani serve                                               # http://127.0.0.1:8080
printf '%s\n' 'a-long-password' | ./bin/tippani user add alice   # or create the admin from the CLI
```

[`deploy/tippani.service`](https://github.com/aaronified/tippani/blob/main/deploy/tippani.service) is a hardened systemd unit, and
[`deploy/Caddyfile.example`](https://github.com/aaronified/tippani/blob/main/deploy/Caddyfile.example) puts HTTPS in front. To build, change or fork it, see
[Developing](Developing.md). Release history is in [`CHANGELOG.md`](https://github.com/aaronified/tippani/blob/main/CHANGELOG.md).

</details>

> [!CAUTION]
> **Amazon cookie (optional, at your own risk).** An admin can paste an Amazon session cookie in Metadata ›
> Sources to fetch book descriptions and genres. The web page never shows it again, but it gives access to your Amazon
> account, and scraping is against Amazon's terms. Covers and Kindle import work without it.


See also: [Library folders](Library-Folders.md) · [Troubleshooting](Troubleshooting.md) · [Home](Home.md)
