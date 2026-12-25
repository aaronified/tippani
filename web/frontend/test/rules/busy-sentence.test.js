// The server's sentence for a write that never got the database's lock is said
// in the reader's language by the web knowing it word for word (#243), so this
// reads it out of the Go.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { inReadersWords, LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

it('knows the busy sentence in the server’s words', () => {
  const go = readFileSync(new URL('../../../../internal/httpapi/server.go', import.meta.url), 'utf8')
  const said = go.match(/busySaid = "([^"]+)"/)[1]
  expect(LOOKUP_SENTENCES[said]).toBeDefined()
  expect(t(LOOKUP_SENTENCES[said])).toBe(said)
  expect(inReadersWords(said)).toBe(said)
})
