// A reader has a KOReader paired and a book whose ebook sits in a library folder. They open the book, press KOReader, tick the
// device and the book is on its shelf; they close the panel, open it again and it is still ticked; they untick it and it is
// gone. A second book with no ebook in a library folder has its boxes greyed and says why.
//
// WHAT A GO TEST CANNOT SEE: whether the book's page has the control at all, whether the box found by the device's name is the
// one that writes, and whether a reopened panel reads the shelf from the server instead of remembering a press. WHAT THE API
// TEST OWNS is the shelf rows, the 409 and the isolation between readers.
//
// Mutation, run before the commit: removing the first `press('On the shelf of Kobo Libra')` leaves the shelf empty, so the
// reopened panel does not show it ticked (`chosen` is false); removing the second leaves it ticked, so `chosen` stays true.
//
// SETUP KNOWS: PUT /admin/mounts {mounts:[{id,label,path}]}, POST /sources/attach-mounted {mount,rel,subject,id}, GET /books,
// POST /koreader/setup and POST /auth/devices/claim {code,name}. The ebook is a small real epub made in the file: nothing is read
// from inside it here.

import { mkdtemp, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, it } from 'vitest'

import { openApp } from './harness/world.mjs'

const app = openApp()

// A STORED ZIP WITH THE ONE FILE AN EPUB MUST START WITH. The server tells a book's format from the bytes, not from the name
// (a file of filler named .epub is read as text), so the ebook has to be an ebook; nothing here reads inside it.
function crc32(buf) {
  let c = ~0
  for (const b of buf) {
    c ^= b
    for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1))
  }
  return ~c >>> 0
}
function epub() {
  const files = [
    ['mimetype', Buffer.from('application/epub+zip')],
    ['META-INF/container.xml', Buffer.from('<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf"/></rootfiles></container>')],
    ['OEBPS/content.opf', Buffer.from('<package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/" version="2.0"><metadata><dc:title>The Idiot</dc:title></metadata><manifest><item id="a" href="c.xhtml"/></manifest><spine><itemref idref="a"/></spine></package>')],
    ['OEBPS/c.xhtml', Buffer.from('<html xmlns="http://www.w3.org/1999/xhtml"><body><p>A paragraph of the book.</p></body></html>')],
    ['OEBPS/padding.bin', Buffer.alloc(40 << 10, 7)],
  ]
  const local = []
  const central = []
  let offset = 0
  for (const [name, data] of files) {
    const n = Buffer.from(name)
    const crc = crc32(data)
    const h = Buffer.alloc(30)
    h.writeUInt32LE(0x04034b50, 0); h.writeUInt16LE(20, 4); h.writeUInt32LE(crc, 14)
    h.writeUInt32LE(data.length, 18); h.writeUInt32LE(data.length, 22); h.writeUInt16LE(n.length, 26)
    const c = Buffer.alloc(46)
    c.writeUInt32LE(0x02014b50, 0); c.writeUInt16LE(20, 4); c.writeUInt16LE(20, 6); c.writeUInt32LE(crc, 16)
    c.writeUInt32LE(data.length, 20); c.writeUInt32LE(data.length, 24); c.writeUInt16LE(n.length, 28); c.writeUInt32LE(offset, 42)
    local.push(h, n, data)
    central.push(c, n)
    offset += 30 + n.length + data.length
  }
  const dir = Buffer.concat(central)
  const end = Buffer.alloc(22)
  end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(files.length, 8); end.writeUInt16LE(files.length, 10)
  end.writeUInt32LE(dir.length, 12); end.writeUInt32LE(offset, 16)
  return Buffer.concat([...local, dir, end])
}

it('a reader puts a book on a KOReader shelf and takes it off, and a book with no ebook says why it cannot', async () => {
  const root = await mkdtemp(join(tmpdir(), 'tippani-journey-library-'))
  await writeFile(join(root, 'The Idiot.epub'), epub())
  await app.setup('PUT', '/admin/mounts', { mounts: [{ id: 'library', label: 'Library', path: root }] })
  const { books } = await app.setup('GET', '/books')
  const idiot = books.find((b) => b.title === 'The Idiot')
  const bare = books.find((b) => b.title !== 'The Idiot')
  await app.setup('POST', '/sources/attach-mounted', { mount: 'library', rel: 'The Idiot.epub', subject: 'book', id: idiot.id })
  const made = await app.setup('POST', '/koreader/setup')
  await app.setup('POST', '/auth/devices/claim', { code: made.code, name: 'Kobo Libra' })

  await app.goto('/library')
  await app.press('The Idiot')
  await app.press('KOReader')
  await app.see('KOReader shelf')
  expect(await app.chosen('On the shelf of Kobo Libra')).toBe(false)
  await app.press('On the shelf of Kobo Libra')
  await app.see('Added to the shelf of Kobo Libra')

  // Reopened: the shelf is read from the server, not remembered by the page.
  await app.goto('/library')
  await app.press('The Idiot')
  await app.press('KOReader')
  expect(await app.chosen('On the shelf of Kobo Libra')).toBe(true)
  await app.press('On the shelf of Kobo Libra')
  await app.see('Removed from the shelf of Kobo Libra')
  expect(await app.chosen('On the shelf of Kobo Libra')).toBe(false)

  await app.goto('/library')
  await app.press(bare.title)
  await app.press('KOReader')
  await app.see('has no ebook in a library folder')
  // The box is there, greyed: pressing it puts nothing on the shelf and says nothing was added.
  await app.press('On the shelf of Kobo Libra')
  expect(await app.chosen('On the shelf of Kobo Libra')).toBe(false)
  expect(await app.onScreen()).not.toContain('Added to the shelf')
})
