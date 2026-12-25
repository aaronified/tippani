// Every reason the server can send back from a failed single sign-on has a
// sentence of its own on the sign-in page (W-243). The server answers in its own
// English and secret.js tells the reasons apart by those words, so a reason
// reworded or added on one side alone would fall back to the general sentence
// without anything failing. Two languages in two trees, so this reads the Go.

import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

import { signOnProblem } from '../../src/secret.js'

const go = readFileSync(new URL('../../../../internal/httpapi/oidc_handlers.go', import.meta.url), 'utf8')
const reasons = [...go.matchAll(/oidcFail\(w, r, [^,]+, "((?:[^"\\]|\\.)*)"(\+e)?\)/g)]
  .map((m) => (m[2] ? m[1] + 'access_denied' : m[1]))

describe('single sign-on reasons', () => {
  it('are all told apart', () => {
    expect(reasons.length).toBeGreaterThanOrEqual(8)
    const general = reasons.filter((r) => signOnProblem(r).key === 'error.signin.sso.failed')
    expect(general).toEqual([])
  })
})
