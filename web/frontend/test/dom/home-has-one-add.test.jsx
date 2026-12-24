// Home draws its own Add only where the top bar draws none (issue 167, W-135): a wider screen has Add in the bar, and
// the page printed a second one 80px under it.
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import Home from '../../src/Home.jsx'

const atWidth = (narrow) => vi.stubGlobal('matchMedia', (query) => ({
  matches: narrow, media: query, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {},
}))

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

describe('Home', () => {
  it('has Add and Search on a phone', () => {
    atWidth(true)
    render(<Home onAdd={() => {}} onSearch={() => {}} />)
    expect(screen.getByRole('button', { name: 'Add' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Search' })).toBeTruthy()
  })

  it('leaves Add to the top bar on a wider screen', () => {
    atWidth(false)
    render(<Home onAdd={() => {}} onSearch={() => {}} />)
    expect(screen.queryByRole('button', { name: 'Add' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Search' })).toBeTruthy()
  })
})
