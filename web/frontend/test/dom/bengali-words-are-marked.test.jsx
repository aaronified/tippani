// The watcher that says which words on an English page are Bengali (W-247), over
// the changes a screen makes: words that arrive, words that are replaced, and a
// place that already names its own language.

import { render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { markBengaliText } from '../../src/bengaliText.js'

let stop
afterEach(() => stop?.())

const settle = () => new Promise((r) => setTimeout(r))
const Screen = ({ words }) => (
  <>
    <p data-testid="label">{words}</p>
    <p data-testid="named" lang="as">অসমীয়া</p>
  </>
)

describe('Bengali words on a page in another language', () => {
  it('are marked when they arrive and unmarked when they go', async () => {
    stop = markBengaliText()
    const { getByTestId, rerender } = render(<Screen words="Chapter one" />)
    await settle()
    expect(getByTestId('label').getAttribute('lang')).toBeNull()

    rerender(<Screen words="বল্লালী বালাই" />)
    await settle()
    expect(getByTestId('label').getAttribute('lang')).toBe('bn')

    rerender(<Screen words="Chapter two" />)
    await settle()
    expect(getByTestId('label').getAttribute('lang')).toBeNull()
    expect(getByTestId('named').getAttribute('lang')).toBe('as')
  })
})
