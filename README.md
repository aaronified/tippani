<p align="center">
  <!-- The mark, and the name in English and Bengali, drawn by the app in its own faces
       with the theme's own ink: scripts/screenshots/readme-shots.mjs, the banner shots. -->
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/img/wordmark-dark.png">
    <img src="docs/img/wordmark-light.png" width="402" alt="tippani · টিপ্পনী — ṭippaṇī · टिप्पणी, a note in the margin">
  </picture>
</p>

<p align="center">
  Your book highlights, film lines and favourite quotes, in one place you host yourself.<br>
  Keep them, find them in a second, and actually remember them.
</p>

<p align="center">
  <a href="https://github.com/aaronified/tippani/releases"><img alt="Release" src="https://img.shields.io/github/v/release/aaronified/tippani?sort=semver&color=blue"></a>
  <a href="https://github.com/aaronified/tippani/pkgs/container/tippani"><img alt="Container" src="https://img.shields.io/badge/ghcr.io-aaronified%2Ftippani-2496ED?logo=docker&logoColor=white"></a>
  <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/aaronified/tippani"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/aaronified/tippani?color=blue&cacheSeconds=86400"></a>
  <a href="https://github.com/aaronified/tippani-app/releases/latest"><img alt="Android app" src="https://img.shields.io/github/v/release/aaronified/tippani-app?filter=app-v*&label=Android%20app&logo=android&logoColor=white&color=3DDC84"></a>
  <a href="https://github.com/aaronified/tippani-app/releases"><img alt="App downloads" src="https://img.shields.io/github/downloads/aaronified/tippani-app/total?label=app%20downloads&color=2e8b57"></a>
</p>

<p align="center">
  <a href="https://aaronified.github.io/tippani/demo/"><strong>Try the demo</strong></a> ·
  <a href="https://github.com/aaronified/tippani-app/releases/latest"><strong>Get the Android app</strong></a> ·
  <a href="https://github.com/aaronified/tippani/wiki/Roadmap">Roadmap</a> ·
  <a href="https://github.com/aaronified/tippani/wiki/Design-decisions">Design log</a> ·
  <a href="https://github.com/aaronified/tippani/wiki/UI-Glossary">UI glossary</a>
</p>

---

<table>
  <tr>
    <td width="50%"><img src="docs/img/library-manuscript-light.jpg" width="100%" alt="The Library: a shelf of book covers sorted by author, with genre, state and series filters"></td>
    <td width="50%"><img src="docs/img/catalogue-film-assembly-dark.jpg" width="100%" alt="The Catalogue in a dark theme: film, show and game posters with line counts"></td>
  </tr>
  <tr>
    <td><img src="docs/img/search-atelier-light.jpg" width="100%" alt="Search correcting the misspelling athiest to atheist, with a book and a highlight in the results"></td>
    <td><img src="docs/img/stats-bindery-dark.jpg" width="100%" alt="Stats in a dark theme: library counts, a calendar of saves, and where every quote stands in memory"></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/img/anthology-mobile-quarry-light.jpg" width="230" alt="An anthology on a phone: an introduction, then quotes from Bhagat Singh and Dostoyevsky with notes between them"></td>
    <td align="center"><img src="docs/img/quiz-mobile-office-dark.jpg" width="230" alt="The Daily Quiz on a phone: a fill-in-the-blank question from Subhas Chandra Bose"></td>
  </tr>
</table>

<p align="center"><sub>Shot from a real library with its notes and tags replaced. The <a href="https://aaronified.github.io/tippani/demo/">demo</a> is always the latest interface. These shots date from September: since 3.13.0 the web app is cut down for the iPhone, and Stats, the Daily Quiz and review now live in the <a href="https://github.com/aaronified/tippani/wiki/Android-App">Android app</a>.</sub></p>

**The web app now**, from 3.21.0:

<table>
  <tr>
    <td align="center"><img src="docs/img/app/phone-library-light.png" width="230" alt="The Library on a phone, light theme: a grid of book covers with their authors and quote counts"></td>
    <td align="center"><img src="docs/img/app/phone-catalogue-dark.png" width="230" alt="The Catalogue on a phone, dark theme: film and show posters with their directors and line counts"></td>
    <td align="center"><img src="docs/img/app/phone-book-light.png" width="230" alt="A book's page on a phone, light theme: Moby-Dick with its status, Details and KOReader buttons, and its highlights"></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/img/app/phone-search-dark.png" width="230" alt="Search on a phone, dark theme: the word whale found in a book's title"></td>
    <td align="center"><img src="docs/img/app/phone-koreader-light.png" width="230" alt="The KOReader card in Settings, Server: the server address, a button to make a pairing code, and the setup steps"></td>
    <td align="center"><img src="docs/img/app/phone-book-dark.png" width="230" alt="A book's page on a phone, dark theme: Pride and Prejudice, completed, with two highlights"></td>
  </tr>
</table>

<table>
  <tr>
    <td width="50%"><img src="docs/img/app/desktop-library-light.png" width="100%" alt="The Library on a desktop, light theme: a shelf of book covers with filters"></td>
    <td width="50%"><img src="docs/img/app/desktop-catalogue-dark.png" width="100%" alt="The Catalogue on a desktop, dark theme: rows of film and show posters"></td>
  </tr>
</table>

<p align="center"><sub>Shot on 3.21.0 in Chromium, with the repository's screenshot harness helpers, against its seeded fixture of public-domain works (no book cover art, since the harness cannot fetch any, and no real notes). Film and show posters are public domain.</sub></p>

## What it does

<!-- ONE TABLE PER FEATURE, so each keeps its own column widths: in one shared table the
     alternating 40% cells cancel out and every column comes out the same width. -->

<table>
  <tr>
    <td width="40%"><img src="docs/img/features/remember.jpg" width="100%" alt="A Daily Quiz card asking which word completes a quote by Einstein, with four choices"></td>
    <td width="60%">
      <h3>🧠 It helps you remember</h3>
      A short Daily Quiz brings quotes back just before you would forget them, using a real
      spaced-repetition model, and leads with the ones you have not been asked yet. Five kinds
      of question, including fill-in-the-blank, and a Practice mode whenever you want more.
      <a href="https://github.com/aaronified/tippani/wiki/Spaced-repetition">How it works</a>.
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="60%">
      <h3>📚 One library for everything you read and watch</h3>
      Books keep their chapter and page. Films and shows keep their timestamp and episode.
      Games keep their act and quest. A quote from anywhere else (a speech, a letter, something
      a friend said) keeps its speaker and, if you want, its translation.
    </td>
    <td width="40%"><img src="docs/img/features/library.jpg" width="100%" alt="Favourites on Home: a book highlight, a film line, a game line and a standalone quote side by side"></td>
  </tr>
</table>

<table>
  <tr>
    <td width="40%"><img src="docs/img/features/details.jpg" width="100%" alt="The Idiot's page: its cover, year, genre and author portrait, beside its highlights"></td>
    <td width="60%">
      <h3>📡 Covers and details fill themselves in</h3>
      Type a title, pick the right match, and the cover, cast and blurb arrive from TMDB, IGDB,
      Google Books and others. Nothing to type by hand.
    </td>
  </tr>
</table>

<table>
  <tr>
    <td>
      <h3>🧾 Open any quote in its context</h3>
      Attach the subtitle track, ebook or text file a work's quotes came from, and <b>In context</b>
      shows the lines around a quote with the quote marked. Tippani reads the file once and keeps
      the surrounding text, so it still works after the file is gone. Point it at your book and
      film folders, read-only, and one press of Scan proposes which file belongs to which work.
      It also proposes film timestamps, book chapters and corrections from the file's own words,
      and applies nothing until you accept. It never shows or serves the file itself.
      <a href="https://github.com/aaronified/tippani/wiki/Source-Files-And-Context">How it works</a>
      and <a href="https://github.com/aaronified/tippani/wiki/Library-Folders">mounting your folders</a>.
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="60%">
      <h3>🔎 Find anything instantly</h3>
      Search every title, person, quote, note and tag at once. It forgives typos, and typing
      <code>author:</code>, <code>tag:</code> or <code>colour:</code> suggests words from your own library.
    </td>
    <td width="40%"><img src="docs/img/features/search.jpg" width="100%" alt="The search box after typing tag:, suggesting the library's four tags"></td>
  </tr>
</table>

<table>
  <tr>
    <td width="40%"><img src="docs/img/features/anthology.jpg" width="100%" alt="An anthology: Practise, Edit, Export and EPUB, an introduction, and quotes with notes written between them"></td>
    <td width="60%">
      <h3>📖 Anthologies</h3>
      Gather quotes into your own reading order, write between them, and export the result as
      Markdown or EPUB.
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="60%">
      <h3>📨 Share a quote as a picture</h3>
      Tippani draws a quote card on your device, in your theme, with the speaker's portrait
      behind it, and sends it to your phone's share sheet. Plain text, Markdown, WhatsApp and
      Reddit formats too.
    </td>
    <td width="40%"><img src="docs/img/features/share.jpg" width="100%" alt="A quote by Bhagat Singh drawn as a picture in the dark theme, his portrait behind the text"></td>
  </tr>
</table>

<table>
  <tr>
    <td width="40%"><img src="docs/img/features/import.jpg" width="100%" alt="The import queue: five Pride and Prejudice highlights from a Kindle file, waiting to be approved or discarded"></td>
    <td width="60%">
      <h3>📥 Bring your highlights with you</h3>
      Kindle (Bookcision, the notebook, or <code>My Clippings.txt</code>), Readest and Tippani
      Markdown, saved Goodreads and Hardcover pages, IMDb quote pages. Imports wait for your
      approval, and the same file never adds anything twice.
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="60%">
      <h3>🌐 Any language</h3>
      English and Bengali ship in the box, and a quote keeps its own script and translation.
      Adding another interface language is one text file, with no rebuild.
    </td>
    <td width="40%"><img src="docs/img/features/language.jpg" width="100%" alt="A board of Bengali proverbs in Bengali script, most with an English translation under them"></td>
  </tr>
</table>

**And also:** several accounts on one server, sign-in through your own identity provider (Authelia, Authentik,
Keycloak…) or your reverse proxy, Pushover notifications, a [gethomepage](https://gethomepage.dev) widget, detailed stats,
full export, and encrypted backups. It can also keep step with your own Audiobookshelf and Grimmory, sync your reading
place with KOReader and Readest, and serve an OPDS catalogue of your ebooks (the KOReader plugin is an alpha that has not yet
run on a device). See [Configuration](https://github.com/aaronified/tippani/wiki/Configuration).

## Light on your server

- One ~29 MB binary with the interface built in. No Node, no separate database server.
- About 30 MB of memory when idle. Nothing runs unless somebody asked for it, and nothing wakes on a timer.
- Covers are stored on your own disk. Metadata lookups are optional, and nothing is fetched on a timer.
- `TIPPANI_OFFLINE=1` stops every outside connection except sign-in to your own identity provider. Every call that
  does go out is kept in its job's log, or in the system log an admin reads, and both are read and exported in
  Settings → Jobs.
- Tippani was written with AI assistance and contains no AI: no model calls, nothing sent anywhere.
  [How this was written](https://github.com/aaronified/tippani/wiki/How-this-was-written).

## Quick start

```sh
docker run -d --name tippani --restart unless-stopped -p 8080:8080 -v tippani-data:/data ghcr.io/aaronified/tippani:latest
```

Or with Compose:

```yaml
services:
  tippani:
    image: ghcr.io/aaronified/tippani:latest
    container_name: tippani
    restart: unless-stopped
    ports:
      - "8080:8080"
    volumes:
      - tippani-data:/data

volumes:
  tippani-data:
```

Open `http://<host>:8080` and **create your admin account straight away**: until the first account exists,
whoever reaches the page first becomes admin. The admin adds everyone else from Profile.

The image runs on `linux/amd64` (tested) and `linux/arm64` (published, not yet tested).

Optional: to scan your own book and film folders, mount them read-only, for example
`- /srv/books:/library/books:ro`, then add each path under Settings › Server › Library. See
[Library folders](https://github.com/aaronified/tippani/wiki/Library-Folders).

## Configuration

Settings are environment variables and the in-app Metadata › Sources page. The ones most people touch:

| Setting | Default | What it does |
| :-- | :-- | :-- |
| `/data` volume | `tippani-data` | Everything Tippani keeps: the database, covers and backups. Back it up. |
| `TIPPANI_BIND` | `0.0.0.0:8080` in the image | Listen address. |
| `TIPPANI_COOKIE_SECURE` / `TIPPANI_TRUSTED_PROXY` | `0` | Set both to `1` behind an HTTPS reverse proxy. |
| `TIPPANI_OFFLINE` | `0` | `1` blocks every outside connection except sign-in to your own identity provider. |

Every other setting, one-click updates, single sign-on, sign-in by your proxy, Pushover, connecting Audiobookshelf, Grimmory, KOReader and Readest, the dashboard widget and running
without Docker are in [Configuration and deployment](https://github.com/aaronified/tippani/wiki/Configuration).

## The Android app

<a href="https://github.com/aaronified/tippani-app"><img align="right" alt="Tippani for Android" src="https://img.shields.io/github/v/release/aaronified/tippani-app?filter=app-v*&label=latest&color=blue"></a>

**[Tippani for Android](https://github.com/aaronified/tippani-app)** keeps your quotes on your phone. It works on its own, and it pairs with this
server with a code from Settings › Server › Devices, after which your library, tags, people and shelf stay in step both ways. It shows the
same portraits, makes the same share picture, reads in English or Bengali, and lets an admin run the server from the phone.

- **Download:** the [latest release](https://github.com/aaronified/tippani-app/releases/latest), a `tippani-app-vX.Y.Z.apk`. It updates itself.
- **Details:** [the app's page in the wiki](https://github.com/aaronified/tippani/wiki/Android-App), and [what's new](https://github.com/aaronified/tippani-app/blob/main/CHANGELOG.md).
- Free software (GPL-3.0), Android only. Issues for the app go to [its repository](https://github.com/aaronified/tippani-app/issues).

## Documentation

Research, standards, plans and decisions live in the [wiki](https://github.com/aaronified/tippani/wiki), not here.

- [Configuration and deployment](https://github.com/aaronified/tippani/wiki/Configuration): every setting, one-click updates, single sign-on, sign-in by your proxy, Pushover, the widget, running without Docker.
- [Library folders](https://github.com/aaronified/tippani/wiki/Library-Folders) and [Source files and context](https://github.com/aaronified/tippani/wiki/Source-Files-And-Context): mounting your own books and films.
- [Troubleshooting](https://github.com/aaronified/tippani/wiki/Troubleshooting): what each `TIP-*` log code means.
- [Roadmap](https://github.com/aaronified/tippani/wiki/Roadmap) and [Plans](https://github.com/aaronified/tippani/wiki/Plans-Index): what is built and what is next.
- [Decisions](https://github.com/aaronified/tippani/wiki/ADR-Index) and [Design decisions](https://github.com/aaronified/tippani/wiki/Design-decisions): why it is the way it is.
- [Developing](https://github.com/aaronified/tippani/wiki/Developing), [Testing](https://github.com/aaronified/tippani/wiki/Testing) and [Releasing](https://github.com/aaronified/tippani/wiki/Releasing): build, test and ship it.
- [The Android app](https://github.com/aaronified/tippani/wiki/Android-App) and [KOReader plugin plan](https://github.com/aaronified/tippani/wiki/Plan-KOReader-Sync).
- [UI glossary](https://github.com/aaronified/tippani/wiki/UI-Glossary) · [Spaced repetition](https://github.com/aaronified/tippani/wiki/Spaced-repetition) · [How this was written](https://github.com/aaronified/tippani/wiki/How-this-was-written).

## Coming next

More imports (Kobo, Apple Books, Readwise),
collections, passkeys and 2FA, and opt-in AI summaries. The [roadmap](https://github.com/aaronified/tippani/wiki/Roadmap)
has the full list in priority order. [Request a feature](https://github.com/aaronified/tippani/issues/new?template=feature_request.yml)
or [report a bug](https://github.com/aaronified/tippani/issues/new?template=bug_report.yml).

## Credits

<!-- Each supplier's own logo file, unmodified, because their terms ask for the logo.
     TheTVDB publishes one for light and one for dark backgrounds, hence the <picture>. -->

<table>
  <tr>
    <td width="230" align="center">
      <a href="https://www.themoviedb.org/"><img src="docs/img/providers/tmdb.svg" width="190" alt="TMDB"></a>
    </td>
    <td><sub>Film, show and game metadata, posters and cast. <b>This product uses the TMDB API but is not
    endorsed or certified by TMDB.</b></sub></td>
  </tr>
  <tr>
    <td width="230" align="center">
      <a href="https://thetvdb.com/subscribe"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/img/providers/thetvdb-dark.png">
        <img src="docs/img/providers/thetvdb-light.png" width="150" alt="TheTVDB">
      </picture></a>
    </td>
    <td><sub><b>Metadata provided by TheTVDB. Please consider adding missing information or
    subscribing.</b> Show and film records, episode data, and character images.</sub></td>
  </tr>
</table>

Book details come from [Google Books](https://books.google.com/) and [Open Library](https://openlibrary.org/),
book covers and author photos from [Amazon](https://www.amazon.com/), and people's links from
[Wikidata](https://www.wikidata.org/). [IMDb](https://www.imdb.com/) pages are read on request for game casts and
quote imports. Why only two logos: see [Provider marks](https://github.com/aaronified/tippani/wiki/Provider-marks).

Built with [pretext](https://github.com/chenglou/pretext) (text flowing around stickers),
[Phosphor](https://github.com/phosphor-icons/core), [Tabler](https://github.com/tabler/tabler-icons) and
[Atlas](https://atlasicons.vectoricons.net/) icons (MIT), [CC0 Textures](https://cc0-textures.com/),
and eighteen open font families via [Fontsource](https://fontsource.org/) (SIL OFL 1.1), all bundled rather than
fetched. Thanks to [Bookcision](https://bookcision.readwise.io/) and [Readest](https://github.com/readest/readest)
for making highlights portable.

## Sister projects

Tippani is three repositories.

| Repository | What it is |
| --- | --- |
| [tippani](https://github.com/aaronified/tippani) | The server: one Go binary with the web app inside, for your library, search, quizzes and backups. |
| [tippani-app](https://github.com/aaronified/tippani-app) | The Android app, on its own or paired with the server. |
| [tippani.koreader](https://github.com/aaronified/tippani.koreader) | The KOReader plugin that keeps your place and sends your notes. [v0.1.0-alpha](https://github.com/aaronified/tippani.koreader/releases), not yet run on a device. |

## Contributing and security

[CONTRIBUTING.md](CONTRIBUTING.md) says how to build, test and propose a change. [SECURITY.md](SECURITY.md) says how to report a
vulnerability privately. [AGENTS.md](AGENTS.md) points coding agents at the repository rules.

## License

MIT. See [`LICENSE`](LICENSE).
