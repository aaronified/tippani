// The server says in English why choosing a person did not go through, and why a
// re-verify left a name alone. The web says it in the reader's language by knowing
// those sentences word for word (api.js), so one reworded in the Go and not there
// would print in English again. The sibling of lookup-sentences.test.js.

import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

import { LOOKUP_SENTENCES } from '../../src/api.js'
import { t } from '../../src/i18n.js'

const go = (file) => readFileSync(new URL(`../../../../internal/httpapi/${file}`, import.meta.url), 'utf8')

it('knows every sentence choosing a person is answered with, in the server’s words', () => {
  const choice = go('person_choice.go')
  const reverify = go('reverify_handlers.go')
  const sentences = [
    choice.match(/errPersonLink = "([^"]+)"/)[1],
    ...[...choice.matchAll(/writeErr\(w, http\.StatusBadRequest, "((?:answer|that link)[^"]+)"\)/g)].map((m) => m[1]),
    choice.match(/errCompanyLink = "([^"]+)"/)[1],
    ...[...reverify.matchAll(/it\.Error = "((?:more than one person|you answered)[^"]+)"/g)].map((m) => m[1]),
  ]
  expect(sentences).toHaveLength(7)
  for (const s of sentences) expect(t(LOOKUP_SENTENCES[s] ?? 'none'), s).toBe(s)
})
