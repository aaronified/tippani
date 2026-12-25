// What the page says for a refusal, chosen from the status and the server's
// words (W-243, W-244). The key is the answer: the sentences are the locale
// files', and two refusals that share a status must not share a sentence.

import { describe, expect, it } from 'vitest'
import { restoreProblemKey, signOnProblem } from '../../src/secret.js'

describe('a refused restore', () => {
  it.each([
    [401, 'the password or passphrase does not open this backup', 'error.restore.wrong-key'],
    [409, 'a backup or restore is already running', 'error.restore.running'],
    [409, 'someone finished onboarding while this restore was preparing; not overwriting the new account', 'error.signin.closed'],
    [403, 'onboarding is closed; log in and restore from Settings', 'error.signin.closed'],
    [429, 'too many attempts; try again later', 'error.signin.too-many'],
    [408, 'the upload stopped arriving', 'error.restore.stalled'],
    [413, undefined, 'error.restore.too-large'],
    [400, 'no backup on the server — create one first', 'error.validate.backup-absent'],
    [400, 'this backup was made by a newer Tippani — update the server first, then restore', 'error.restore.newer'],
    [400, 'this backup was written by a newer Tippani (format v9) — update the server first', 'error.restore.newer'],
    [400, 'the backup archive is corrupt or truncated', 'error.restore.damaged'],
    [400, 'the upload could not be read', 'error.restore.failed'],
    [500, 'restore failed — previous data is intact', 'error.restore.failed'],
    [0, undefined, 'error.restore.failed'],
  ])('%i %s', (status, words, key) => {
    expect(restoreProblemKey(status, words)).toBe(key)
  })
})

describe('a failed single sign-on', () => {
  it('keeps the provider’s own code', () => {
    expect(signOnProblem('the provider refused: access_denied')).toEqual({ key: 'error.signin.sso.refused', vars: { code: 'access_denied' } })
  })

  it('does not print words that came from nowhere but the address', () => {
    expect(signOnProblem('your account is locked, ring this number')).toEqual({ key: 'error.signin.sso.failed' })
  })

  it('says nothing when there is nothing to say', () => {
    expect(signOnProblem('')).toBeNull()
  })
})
