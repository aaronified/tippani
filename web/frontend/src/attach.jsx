// Attaching a standalone quote to a work (ADR-0996): the panel and what follows it.
//
// ONE PANEL, OPENED FROM THE QUOTE'S OWN CARD, whichever screen drew the card. The
// server does the whole move and says where everything went; this file asks which
// work, and then says so.
import { useState } from 'react'
import { errText, json } from './api.js'
import { t } from './i18n.js'
import { QUOTE_TEXT, languageClass } from './fonts.js'
import { useWorks, WorkPicker } from './AddSurface.jsx'
import { goTo } from './sources.jsx'
import { statePath } from './routes.js'
import { ErrorText, ExpandableText, FormModal, Scroller, toast, useFormHost } from './ui.jsx'

// Where a work's own page is, from the picker's two kinds.
const workPath = (kind, id) =>
  kind === 'book' ? statePath('library', { type: 'book', id }) : statePath('movies', { type: 'movie', id })

// useAttachToWork answers {open, node}: open(quote) asks which work, and
// onAttached runs once the quote has gone there.
export function useAttachToWork({ onAttached } = {}) {
  const [quote, setQuote] = useState(null)
  const node = quote
    ? <AttachPanel quote={quote} onClose={() => setQuote(null)} onAttached={onAttached} />
    : null
  return { open: setQuote, node }
}

function AttachPanel({ quote, onClose, onAttached }) {
  const [work, setWork] = useState(null)
  return (
    <FormModal
      screen
      cross
      onClose={onClose}
      title={t('quote.attach.title')}
      saveLabel={t('quote.attach.save')}
      // Plain until a work is chosen: before that there is nothing this press would do.
      dirty={work ? 1 : 0}
    >
      <AttachForm quote={quote} work={work} onWork={setWork} onClose={onClose} onAttached={onAttached} />
    </FormModal>
  )
}

function AttachForm({ quote, work, onWork, onClose, onAttached }) {
  const works = useWorks()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const host = useFormHost(busy ? t('common.action.save.busy') : work ? '' : t('quote.attach.blocked'))

  async function attach() {
    setBusy(true)
    setError('')
    const r = await json('POST', `/quotes/${quote.id}/attach`, work.kind === 'book' ? { book_id: work.id } : { movie_id: work.id })
    setBusy(false)
    if (!r.ok) {
      setError(r.status === 409 && r.data?.work
        ? t('quote.attach.duplicate', { title: r.data.work.title })
        : errText(r, t('error.save.generic')))
      return
    }
    const { id, title } = work
    const kind = work.kind
    onClose()
    toast(t('quote.attach.done', { title }), { label: t('quote.attach.open'), onClick: () => goTo(workPath(kind, id)) })
    if (onAttached) onAttached(quote)
  }

  return (
    <Scroller
      as="form"
      axis="v"
      id={host?.formId}
      className="attach-form"
      onSubmit={(e) => {
        e.preventDefault()
        if (work && !busy) attach()
      }}
    >
      {/* Which quote this is, since the panel covers the card it came from. */}
      <div dir="auto"><ExpandableText text={quote.quote} className={languageClass(quote.language)} lines={4} style={{ ...QUOTE_TEXT }} /></div>
      {/* No create row: a quote goes to a work already in the library. */}
      <WorkPicker works={works} value={work} onChange={(w) => { onWork(w); setError('') }} covers />
      <p className="microcopy">{t('quote.attach.note')}</p>
      <ErrorText>{error}</ErrorText>
    </Scroller>
  )
}
