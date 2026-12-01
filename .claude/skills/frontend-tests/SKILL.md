---
name: frontend-tests
description: Vitest conventions for Tippani's React frontend (web/frontend/test). Use when adding or changing any frontend test, or when a frontend test fails in a way that looks environmental.
---

# Frontend tests

```powershell
$env:PATH = "C:\Program Files\nodejs;" + $env:PATH
cd "d:\Code Projects\tippani\web\frontend"
npm test                                                   # the whole suite
npx vitest --root web/frontend run test/dom/icons.test.jsx  # one file, from the repo root
```

97 test files: **37 under `test/pure/`, 60 under `test/dom/`.** Vitest is a
**devDependency only** — the three runtime npm packages (`react`, `react-dom`,
`@chenglou/pretext`) are a claim `AI.md` makes and it has to stay true. Adding a runtime
dependency is a design conversation, not a patch.

## Two projects, and which one a test belongs to

`vitest.config.js` defines them:

| Project | Environment | For |
| :-- | :-- | :-- |
| `pure` | node | Value-in, value-out logic — routing, credit splitting, recall status, grouping, share formats, the quote-card wrap engine, partial dates, demo shapes. |
| `dom` | jsdom | Components, and **only** where a component is genuinely under test. jsdom is paid for, not assumed. |

Default to `pure`. Both run through Vite rather than bare node, and they have to: `api.js`
reads `import.meta.env` at module scope and `ui.jsx` imports `api.js`, so most of the tree
is unloadable by `node --test`.

## The three environment pins, and where each one lives

- **`TZ=UTC`** is set in `vitest.config.js`. Several places call `toLocaleDateString` with
  an undefined locale and would otherwise pass here and fail on a runner set to anything else.
- **The locale is pinned in `test/pin-locale.js`**, imported by both setup files — *not* in
  the config. An env var reaches the workers and is all `TZ` needs; the locale ignores env
  vars on Windows, so it has to be pinned inside the environment the tests run in. The
  config comment used to claim it did both, and only ever did `TZ` — which is how four date
  assertions shipped depending on the author's machine.
- **`TIPPANI_SRC`** is exported by the config as an absolute path, for the few tests that
  *read* a source file rather than import it (`palette.test.jsx`, `button-labels.test.jsx`).
  They cannot work it out themselves: under jsdom `import.meta.url` is an http URL, and
  `process.cwd()` differs between `npm test` and `npx vitest --root web/frontend`.

## jsdom's silence is worse than its absence

`test/setup-dom.js` exists because jsdom answers uselessly rather than throwing.
`getBoundingClientRect` returns all zeros, so **Masonry packs everything into column 0 and
Tooltip never opens** — wrong, with nothing raised. Before concluding a component is broken,
check whether the setup file already shims what you are relying on, and add the shim there
rather than in the test.

`test/setup-pure.js` carries exactly one shim: `window.matchMedia`, because `theme.js` calls
it at module scope.

**`dom` has `testTimeout: 20000`, deliberately.** A handful of files render a whole screen,
and under full parallelism the slowest crossed the default 5s and failed with "Test timed
out" — which reads exactly like a hung await and is nothing of the sort. The 20s is the
margin between "this code is wrong" and "this laptop was busy". A genuine hang still fails.

## What makes a frontend test worth having

- **Assert on values, never on counts.** "got 3, wanted 3" passes happily while the three
  are the wrong three, which is the whole failure mode of a filter or a facet.
- **A passing new test is not evidence yet.** Several tests written for this suite were
  later found to assert nothing when the code was deliberately broken under them. Break your
  own fix on purpose and watch it go red before you trust it.
- **Read the source, not the docs, for anything about labels or copy.** `help.test.jsx`
  asserts against the *source* for control labels rather than the help file, because a doc
  test that only reads the docs agrees with itself forever.
- **A bug of omission needs a sweep, not a case.** See the `sweep-check` skill — the
  `overscroll-behavior` invariant over the stylesheet is the worked example.
- Rendering is still largely unchecked, so an untested component is normal rather than an
  oversight — but a component you are already changing is the cheap moment to cover it.

## The parity tests that catch drift

Three tests exist purely to fail when two hand-maintained things disagree. If you add a
screen, a control or a response shape, expect to satisfy them:

- `routes.test.js` — the four nav lists in `routes.js` must agree. A tab once got added to
  three of them.
- `help.test.jsx` — every screen a nav list can reach has a `help.jsx` entry, and a control
  the app labels is a control the help names.
- the demo-shape tests — `demo/install.js` must answer the shapes the real handlers do.

The parity test whose job was to fail when a field is added to one quote kind and not the
other **skipped embedded structs**, so two new fields rode past it while the suite stayed
green. It was found by reading the test, not by running it.
