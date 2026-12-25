// A reader who opens /cleanup is told where they are the way /checks/marks tells them:
// Stray marks, under Checks.
//
// WHY THIS EXISTS. /cleanup is the same page on an address of its own, and its header left
// Checks out (W-221): "tippani / Stray marks" on a desk, and no second line on a phone.
//
// SETUP KNOWS: the addresses /cleanup, /checks and /checks/marks.
//
// THE MUTATIONS, each made red and put back: hand the desk breadcrumb the section crumb
// alone; give the phone header's second line nothing on /cleanup.

import { expect, it } from 'vitest'

import { PHONE, openApp } from './harness/world.mjs'

const app = openApp()

const trail = '::-p-aria([name="Where you are"][role="navigation"])'
const read = async (path) => {
  await app.goto(path)
  await app.see('To answer')
  return (await app.page.$eval(trail, (nav) => nav.innerText)).split('\n').map((s) => s.trim()).filter(Boolean)
}

it('names Checks between the app and Stray marks, and the name goes there', async () => {
  const own = await read('/cleanup')
  expect(own).toEqual(['tippani', '/', 'Checks', '/', 'Stray marks'])
  expect(own, 'one page, one breadcrumb, whichever address').toEqual(await read('/checks/marks'))

  await read('/cleanup')
  const checks = await app.page.$(`${trail} ::-p-aria([name="Checks"][role="button"])`)
  await checks.click()
  await expect.poll(() => app.page.url(), { timeout: 5000 }).toBe(`${app.baseUrl}/checks`)
  expect(app.pageErrors(), 'the page threw').toEqual([])
})

it('says Checks under the title on a phone', async () => {
  await app.page.setViewport(PHONE)
  await app.goto('/cleanup')
  await app.see('To answer')
  await app.see('Stray marks')
  await app.see('Checks')
  expect(app.pageErrors(), 'the page threw').toEqual([])
})
