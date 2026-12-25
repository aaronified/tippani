// A reader looks at a person whose picture is taller than it is wide: the circle shows the top of it, where a head is.
//
// WHY THIS EXISTS (W-321). The circle was cut from the middle of the picture, so a fetched portrait lost the top of
// the head.
//
// DECLARED EXCEPTIONS: `app.page` makes the picture, gives it to the person the way a fetch leaves it (whole, not
// framed: a picture the reader chooses goes through the framing dialog, and a journey reaches no supplier), and reads
// the colour drawn near the top of the circle. Nothing in the vocabulary says what a picture shows.
//
// SETUP KNOWS: `PUT /people` with `kind` and `name` (answering `id`), and `POST /api/people/id/{id}/portrait` with a
// `file`.
//
// THE MUTATION, built, run and put back: the circle cut from the middle of the picture again.

import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

it('the top of a tall portrait is inside the circle', async () => {
  const { id } = await app.setup('PUT', '/people', { kind: 'author', name: 'Ottilie Brackenridge' })
  await app.goto('/metadata/people')
  // 200 by 300: a red band across rows 25 to 55, where the head would be, and blue everywhere else. A circle cut from
  // the middle starts at row 50.
  await app.page.evaluate(async (person) => {
    const c = Object.assign(document.createElement('canvas'), { width: 200, height: 300 })
    const g = c.getContext('2d')
    g.fillStyle = '#0000ff'
    g.fillRect(0, 0, 200, 300)
    g.fillStyle = '#ff0000'
    g.fillRect(0, 25, 200, 30)
    const file = await new Promise((done) => c.toBlob(done, 'image/png'))
    const body = new FormData()
    body.append('file', file, 'tall.png')
    const r = await fetch(`/api/people/id/${person}/portrait`, { method: 'POST', body })
    if (!r.ok) throw new Error(`the portrait was refused: ${r.status}`)
  }, id)
  await app.goto('/metadata/people')

  // Searched for, so that theirs is the one row and it is on the screen.
  await app.type('Search people in this library', 'Ottilie')
  // What is drawn a tenth of the way down the circle, straight under its top. The circle is found again each time:
  // the list may draw it afresh as it finishes loading.
  const colourNearTheTop = async () => {
    const face = await app.page.$('::-p-aria([name="Portrait for Ottilie Brackenridge"][role="button"])')
    const box = await face?.boundingBox().catch(() => null)
    if (!box) return 'no circle yet'
    const scrolled = await app.page.evaluate(() => ({ x: scrollX, y: scrollY }))
    const clip = { x: box.x + scrolled.x, y: box.y + scrolled.y, width: box.width, height: box.height }
    const shot = await app.page.screenshot({ encoding: 'base64', clip, captureBeyondViewport: false })
    const [red, , blue] = await app.page.evaluate(async (png) => {
      const img = new Image()
      img.src = `data:image/png;base64,${png}`
      await img.decode()
      const c = Object.assign(document.createElement('canvas'), { width: img.width, height: img.height })
      const g = c.getContext('2d')
      g.drawImage(img, 0, 0)
      return [...g.getImageData(Math.floor(img.width / 2), Math.floor(img.height * 0.1), 1, 1).data]
    }, shot)
    return red > 180 && blue < 80 ? 'the band' : `red ${red}, blue ${blue}`
  }
  // Polled: the list and then the picture are still arriving.
  await expect.poll(colourNearTheTop, { timeout: 15000, message: 'the band near the top of the picture is drawn' }).toBe('the band')
  expect(app.pageErrors(), 'the page threw on the way').toEqual([])
})
