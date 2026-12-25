// A book, film or game search that reaches nothing is answered in the server's
// English, and the web says it in the reader's language by knowing those three
// sentences word for word (W-308). Two languages in two trees, so this reads the
// Go.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

const go = readFileSync(new URL('../../../../internal/httpapi/lookup_handlers.go', import.meta.url), 'utf8')

it('knows the sentence each kind of search fails with, in the server’s words', () => {
  const sentences = [...go.matchAll(/writeErr\(w, http\.StatusBadGateway, "([a-z]+ lookup failed)"\)/g)].map((m) => m[1])
  expect(sentences).toHaveLength(3)
  for (const s of sentences) expect(t(LOOKUP_SENTENCES[s] ?? 'none'), s).toBe(s)
})
