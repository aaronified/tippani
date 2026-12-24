// AN EMPTY COVER STRIP SAYS WHO DID NOT ANSWER.
//
// The catalogue can answer with no cover while every picture supplier is down, and
// "No covers found" then reads as "there is no such picture".
//
// MOCKED, AND A JOURNEY CANNOT REACH IT: a journey's server is offline, so the
// catalogue lookup in front of the picture search fails first and says so.
//
// THE MUTATION, run: `setTried` dropped from `searchCovers` and the first case is red.

import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

let TRIED

vi.mock('../../src/api.js', async (orig) => ({
  ...(await orig()),
  json: vi.fn(async (method, path) => {
    if (path === '/books/lookup') return { ok: true, data: { candidates: [] } }
    return { ok: true, data: { images: [], sources: {}, tried: TRIED } }
  }),
  DEMO: false,
}))

const { CoverControls } = await import('../../src/CoverPicker.jsx')
const { t } = await import('../../src/i18n.js')

async function search() {
  render(
    <CoverControls kind="books" id={1} search={{ title: 'Ice' }}
      onSetUrl={() => {}} onClear={() => {}} onUploaded={() => {}} />,
  )
  fireEvent.click(screen.getByRole('button', { name: t('cover.search.aria', { nouns: t('cover.noun.cover.plural') }) }))
}

const nothingFound = () => t('cover.pick.none', { nouns: t('cover.noun.cover.plural') })

describe('a cover search that found nothing', () => {
  it('names the suppliers that did not answer, once each', async () => {
    TRIED = [
      { source: 'wikimedia', supplier: 'wikimedia', hits: 0, failed: 'offline' },
      { source: 'google-scrape', supplier: 'google-images', hits: 0, failed: 'offline' },
    ]
    await search()
    await screen.findByText(t('settings.sources.offline-count.prose', { count: 2 }))
    screen.getByText(t('settings.sources.fail.offline.prose', { source: t('vocab.source.wikimedia.label') }))
    screen.getByText(t('settings.sources.fail.offline.prose', { source: t('vocab.source.google-images.label') }))
    expect(screen.queryByText(nothingFound())).toBeNull()
  })

  it('says no covers were found when everyone answered', async () => {
    TRIED = [{ source: 'wikimedia', supplier: 'wikimedia', hits: 0 }]
    await search()
    await screen.findByText(nothingFound())
  })
})
