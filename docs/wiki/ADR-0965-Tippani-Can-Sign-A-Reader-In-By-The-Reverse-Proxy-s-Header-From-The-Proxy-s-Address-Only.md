# ADR-0965: Tippani can sign a reader in by the reverse proxy's header, from the proxy's address only, and says plainly what a refused Grimmory or Audiobookshelf sign-in needs

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (configuration only, off by default). The owner, 9 December 2026: "And why aren't we supporting authelia?", then, asked which login logic to fix before 3.16.2: "Grimmory, authelia... All we discussed". The design choices below are Claude's, made from reading the code and the roadmap, and are open to the owner's reversal.

**The question and the answer.** Authelia was already supported in one way: as an OpenID provider for the web page (3.0.0, [ADR-0901](ADR-0901-Single-Sign-On-A-Dashboard-Widget-And-Pushover.md)), and the phone has never needed a password, because it pairs with a one-time code made in the web Settings, so an account that exists only through Authelia works on the phone. What was missing was the other half the roadmap named as the most asked: forward-auth, where the reverse proxy signs the reader in and tells the service who they are in a header.

**What was decided.**

1. **Forward-auth, off by default.** `TIPPANI_FORWARD_AUTH_USER_HEADER` names the header (Authelia's `Remote-User`). It takes effect only with `TIPPANI_TRUSTED_PROXY=1` **and** `TIPPANI_FORWARD_AUTH_PROXIES`, the proxy's IPs or CIDRs. With the header set and either of the others missing, it stays off and the log says so once (`TIP-AUTH-002`): a header can be forged by anything that reaches the port directly.
2. **The peer is the socket's address, not `X-Forwarded-For`.** The list is checked against `RemoteAddr`. The login limiter keeps reading the rightmost `X-Forwarded-For` for who the browser is; that rule is not weakened and is not an authority for who may speak for the proxy.
3. **The header is stripped from every request** before any handler runs, trusted or not.
4. **A name matches an existing account**, ignoring case. An unknown name is refused with plain words on the sign-in screen and creates nothing, unless `TIPPANI_FORWARD_AUTH_CREATE=1`, which makes a reader with a password nobody knows (the way single sign-on makes one) and makes an admin only when the users table was empty, the rule onboarding follows. A header never makes an admin once there is one. The create flag is its own switch because on an empty server it hands the admin to the first name the proxy sends.
5. **A sign-in is a session, counted by the login limiter** (five a minute per address), and a reader who already has a session for that name gets no new one.
6. **A device token is never touched.** A request with `Authorization: Bearer` keeps the token's identity whatever the header says. This is how the phone and KOReader pass a proxy that cannot show them a login page; the proxy's rule for them is a bypass (the README has a Caddy sketch, not run).
7. **No email header.** Tippani stores no email for a reader, so there is nothing to match one to; the brief's optional email header was left out for that reason.
8. **Log out gives way to words.** Tippani ending its session would be undone by the next request, so Profile shows "Sign out of the proxy" instead of the button, and `/auth/logout` answers with the same words and ends nothing. `/auth/me` carries `forward_auth: {state, user}` and `/auth/status` says whether it is on and, for an unknown name, why.
9. **Nothing the header holds is logged.** A failure says what was wrong, not who.
10. **Grimmory and Audiobookshelf.** Tippani signs in to both with a username and password of their own. Single sign-on to Tippani does not carry to them, and an account that only has single sign-on in Grimmory or Audiobookshelf has no password Tippani can use. The refused-sign-in words now say that, and that a password has to be set in Grimmory's or Audiobookshelf's own user settings first. [ADR-0954](ADR-0954-Grimmory-Is-Synced-Through-Its-REST-API-As-The-Reader-Not-By-Reading-Its-Database.md) and [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md) stand.

**What it costs.** A header is trusted from one address list, so the list is a security setting the operator owns: a proxy range that is too wide trusts every container in it. The Caddy sketch is from documentation and has not been run against the owner's Caddy.

**Not verified.** Nothing here ran behind a real Authelia or Caddy. The tests drive the whole path with a header from a listed and an unlisted address, a device token, the create flag, the limiter and the logout words, and breaking the allow-list check fails the forged-header test.

**It builds on** [ADR-0901](ADR-0901-Single-Sign-On-A-Dashboard-Widget-And-Pushover.md) (the OpenID route stays) and the roadmap item "Sign in through the reverse proxy you already run", whose forward-auth half this delivers.
