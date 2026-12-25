// The server writes why a lookup failed in English. The web says it in the
// reader's language by knowing those sentences word for word, so a sentence
// reworded in the Go and not here would print in English again (W-282). Two
// languages in two trees, so this reads the Go.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

const go = (file) => readFileSync(new URL(`../../../../internal/httpapi/${file}`, import.meta.url), 'utf8')

it('knows every sentence a failed lookup is answered with, in the server’s words', () => {
  const portrait = go('portrait_handlers.go').match(/errPortraitLookup = "([^"]+)"/)[1]
  const body = go('reverify_handlers.go').match(/func reverifyLookupError\([^\n]*\{\n([\s\S]*?)\n\}/)[1]
  const sentences = [portrait, ...[...body.matchAll(/return "([^"]+)"/g)].map((m) => m[1])]
  expect(sentences.length).toBeGreaterThan(2)
  for (const s of sentences) expect(t(LOOKUP_SENTENCES[s] ?? 'none'), s).toBe(s)
})
