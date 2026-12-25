// The server writes what it could not get from a film, show, game or people supplier in English: a failed
// search, a rejected key, a missing one, TheTVDB's warning. The web says each in the reader's language by
// knowing it word for word (W-312), so one reworded in the Go and not here would print in English again.
// Two languages in two trees, so this reads the Go. The book lookup's sentences and the three
// "… lookup failed" written as literals are checked by the files beside this one.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

const go = (file) => readFileSync(new URL(`../../../../internal/httpapi/${file}`, import.meta.url), 'utf8')
  .split('\n').filter((line) => !line.trim().startsWith('//')).join('\n')

// Every string, joined where the Go joins it with +, that names a supplier and is a sentence rather than a log line.
const sentencesIn = (file) => [...go(file).matchAll(/"(?:[^"\\\n]|\\.)*"(?:\s*\+\s*"(?:[^"\\\n]|\\.)*")*/g)]
  .map((m) => [...m[0].matchAll(/"((?:[^"\\\n]|\\.)*)"/g)].map((piece) => piece[1]).join(''))
  .filter((s) => /\b(TMDB|TheTVDB|IGDB|Wikidata)\b/.test(s) && /\s/.test(s) && !s.startsWith('['))

it('knows every sentence about a film, show, game or people supplier, in the server’s words', () => {
  const sentences = ['lookup_handlers.go', 'movie_handlers.go', 'people_handlers.go', 'tvdb_cast_handlers.go']
    .flatMap(sentencesIn)
  expect(sentences.length).toBeGreaterThanOrEqual(21)
  const show = go('movie_handlers.go').match(/showLookupFailed = "([^"]+)"/)[1]
  for (const s of [...sentences, show]) expect(t(LOOKUP_SENTENCES[s] ?? 'none'), s).toBe(s)
})
