// The book lookup's two "quota is used up" sentences are written in the Go, in
// pieces, and the web says them in the reader's language by knowing them word for
// word (#237, W-306). Two languages in two trees, so this reads the Go. The
// sentences lookup-sentences.test.js reads are checked there.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

const go = readFileSync(new URL('../../../../internal/httpapi/lookup_handlers.go', import.meta.url), 'utf8')

it('knows both sentences a book lookup out of Google quota is answered with', () => {
  const sentences = [...go.matchAll(/\bmsg :?= ((?:"[^"\n]*"\s*\+\s*)*"[^"\n]*")/g)]
    .map((m) => [...m[1].matchAll(/"([^"\n]*)"/g)].map((piece) => piece[1]).join(''))
  expect(sentences).toHaveLength(2)
  for (const s of sentences) expect(t(LOOKUP_SENTENCES[s] ?? 'none'), s).toBe(s)
})
