// The server writes why a re-verify left a work unchecked, and what its apply could not fetch, in English. The web says
// each in the reader's language by knowing the sentence word for word, so one reworded in the Go and not here would
// print in English again (W-319). Two languages in two trees, so this reads the Go.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

const go = readFileSync(new URL('../../../../internal/httpapi/reverify_handlers.go', import.meta.url), 'utf8')

it('knows each of a re-verify’s own sentences in the server’s words', () => {
  const ours = Object.entries(LOOKUP_SENTENCES).filter(([, key]) => key.startsWith('reverify.'))
  expect(ours.length).toBeGreaterThan(8)
  for (const [sentence, key] of ours) {
    expect(go, sentence).toContain(`"${sentence}"`)
    expect(t(key), key).toBe(sentence)
  }
})
