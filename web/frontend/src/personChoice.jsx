// Which person a name means, when two or more people carry it (ADR-0995): the list
// on Checks, the chooser, and the hook every screen that can raise the question uses.
//
// ONE CHOOSER, OPENED FROM ONE HOOK. Checks, the person panel, its signature slot
// and the metadata console all ask the same question, so they all call
// `usePersonChooser` and none of them draws its own.
//
// THE ANSWER IS THE READER'S AND NOTHING HERE GUESSES. No option starts picked, a
// pasted link and a picked person replace one another, and the ✓ stays plain until
// one of them is there. The ✕ leaves the question waiting.
import { useCallback, useContext, useEffect, useState } from 'react'
import { coverImgURL, errText, json } from './api.js'
import { peopleChanged } from './credits.jsx'
import { localeActive, t } from './i18n.js'
import { Face } from './characterRows.jsx'
import { SignatureInk } from './signature.jsx'
import { mediumOf } from './identityScope.js'
import { isOrganisationKind } from './people.jsx'
import { GLYPH_NAME } from './identityLocal.jsx'
import { goTo } from './sources.jsx'
import {
  EmptyState, ErrorText, Field, FormModal, GhostButton, IconNavQuotes, NavIcon, PanelSurfaceContext, Radio,
  Scroller, Tally, toast, useFormHost, useIsMobileScreen,
} from './ui.jsx'

// The way to the questions waiting, for a screen that has just said there are some.
export const goToChoices = () => goTo('/checks/people')

// The role a question is about, as a field label says it.
export const roleLabel = (kind) => (kind ? t(`common.field.${kind}.label`) : '')

// The years under a name. A studio or a publisher has a founding year in their place.
export function choiceYears(o) {
  if (o.born && o.died) return `${o.born} – ${o.died}`
  if (o.born) return t('people.choice.born', { year: o.born })
  if (o.died) return t('people.choice.died', { year: o.died })
  if (o.founded) return t('people.choice.founded', { year: o.founded })
  return ''
}

// What the list under an option is a list of: what its source lists, before what the role
// suggests. IGDB lists a publisher's games, TMDB a speaker's films.
function worksHeading(kind, sources) {
  if (kind === 'studio' || sources.includes('igdb')) return t('people.choice.works.games')
  if (sources.includes('openlibrary')) return t('people.choice.works.books')
  const filmOrCompany = ['actor', 'director', 'publisher', 'speaker'].includes(kind) || sources.includes('tmdb')
  return t(filmOrCompany ? 'people.choice.works.known' : 'people.choice.works.books')
}

// Several names as one phrase, in the reader's language.
function eitherOf(names) {
  try {
    return new Intl.ListFormat(localeActive(), { type: 'disjunction' }).format(names)
  } catch {
    return names.join(', ')
  }
}

const sourceName = (s) => t(`vocab.source.${s}.label`)

// How many of the reader's own works show before the rest are asked for.
const WORKS_SHOWN = 3

// One of the reader's works crediting the name: which of their things this
// question is about.
function CreditedWork({ work }) {
  const medium = work.kind === 'quote' ? '' : mediumOf(work)
  return (
    <div className="choice-work">
      <span className="choice-work-art">
        {work.cover
          ? <img src={coverImgURL(work.cover)} alt="" />
          : work.kind === 'quote' ? <IconNavQuotes /> : <NavIcon name={GLYPH_NAME[medium] || 'library'} />}
      </span>
      <span className="choice-work-text">
        <span className="choice-work-kicker">{t('people.choice.in-library', { role: roleLabel(work.role) })}</span>
        <span className="choice-work-title" dir="auto">{work.title || t('people.choice.work.loose')}</span>
        {work.quotes > 0 && (
          <Tally showWord n={work.quotes} word={t('unit.quote', { count: work.quotes })} icon={<IconNavQuotes />} />
        )}
        {work.quote && <span className="choice-quote" dir="auto">“{work.quote}”</span>}
      </span>
    </div>
  )
}

function CreditedWorks({ works }) {
  const [all, setAll] = useState(false)
  if (works.length === 0) return null
  const shown = all ? works : works.slice(0, WORKS_SHOWN)
  return (
    <section className="choice-works">
      {shown.map((w) => <CreditedWork key={`${w.kind}-${w.id}-${w.role}`} work={w} />)}
      {shown.length < works.length && (
        <GhostButton type="button" onClick={() => setAll(true)}>
          {t('people.choice.works.all', { n: works.length })}
        </GhostButton>
      )}
    </section>
  )
}

function OptionCard({ option: o, kind, picked, onPick }) {
  const years = choiceYears(o)
  // THE NAME OF THE RADIO CARRIES WHAT TELLS THE NAMESAKES APART, or four of them
  // are four controls called the same thing.
  const label = [o.name, years, o.about].filter(Boolean).join(', ')
  const list = worksHeading(kind, o.sources)
  const heading = o.works_total > o.works.length
    ? t('people.choice.works.some', { list, n: o.works.length, total: o.works_total })
    : list
  return (
    <label className={'choice-card' + (picked ? ' is-picked' : '')}>
      <span className="choice-card-head">
        <Face className="choice-face" src={o.image} name={o.name} />
        <span className="choice-card-who">
          <span className="choice-name" dir="auto">{o.name}</span>
          {years && <span className="choice-years">{years}</span>}
          {o.about && <span className="choice-about" dir="auto">{o.about}</span>}
        </span>
        <Radio name="person-choice" checked={picked} onChange={onPick} ariaLabel={label} />
      </span>
      {o.signature && (
        <span className="choice-sig">
          <SignatureInk src={coverImgURL(o.signature)} alt={t('identity.signature.aria', { name: o.name })} />
        </span>
      )}
      {o.works.length > 0 && (
        <span className="choice-card-works">
          <span className="choice-work-kicker">{heading}</span>
          {o.works.map((w, i) => <span key={i} className="choice-card-work" dir="auto">{w}</span>)}
        </span>
      )}
      {o.sources.length > 0 && <span className="choice-source">{o.sources.map(sourceName).join(' · ')}</span>}
    </label>
  )
}

// What the reader has settled on: `pick` is an option's id or 'none', and a pasted
// link replaces it.
const answerFrom = (pick, link) =>
  link.trim() ? { link: link.trim() } : pick === 'none' ? { none: true } : pick != null ? { option: pick } : null

function ChooserForm({ detail, pick, link, onPick, onLink, busy, error, onAnswer }) {
  // A studio or a publisher is a company, and the words say so.
  const company = isOrganisationKind(detail.kind)
  const answer = answerFrom(pick, link)
  const host = useFormHost(busy ? t('common.action.save.busy') : answer ? '' : t('people.choice.blocked'))
  return (
    <Scroller
      as="form"
      axis="v"
      id={host?.formId}
      className="choice-form"
      onSubmit={(e) => {
        e.preventDefault()
        if (answer && !busy) onAnswer(answer)
      }}
    >
      <CreditedWorks works={detail.works} />
      {/* NOTHING RECORDS WHO WROTE A BIOGRAPHY OR A YEAR, so they cannot be kept
          as the reader's own: said before the tick, not after it. */}
      {detail.replaces && <p className="microcopy">{t('people.choice.replaces')}</p>}
      {detail.options.length === 0 && <EmptyState>{t(company ? 'people.choice.nobody-company' : 'people.choice.nobody')}</EmptyState>}
      {detail.options.map((o) => (
        <OptionCard key={o.id} option={o} kind={detail.kind} picked={pick === o.id && !link.trim()} onPick={() => onPick(o.id)} />
      ))}
      <label className={'choice-card choice-none' + (pick === 'none' && !link.trim() ? ' is-picked' : '')}>
        <span className="choice-card-head">
          <span className="choice-card-who"><span className="choice-name">{t('people.choice.none')}</span></span>
          <Radio
            name="person-choice"
            checked={pick === 'none' && !link.trim()}
            onChange={() => onPick('none')}
            ariaLabel={t('people.choice.none')}
          />
        </span>
      </label>
      <div>
        <Field
          label={t(company ? 'people.choice.link-company.label' : 'people.choice.link.label')}
          value={link}
          onChange={(e) => onLink(e.target.value)}
          placeholder="https://…"
          inputMode="url"
          autoCapitalize="off"
          spellCheck={false}
          dir="ltr"
        />
        <p className="microcopy choice-link-hint">
          {t('people.choice.link.hint', { sources: eitherOf(detail.link_kinds.map(sourceName)) })}
        </p>
      </div>
      <ErrorText>{error}</ErrorText>
    </Scroller>
  )
}

// "None of these" leaves a record that holds nothing blank, and one that holds something as it was.
const answeredToast = (answered, filled) => {
  if (answered === 'linked') return 'people.choice.saved-link'
  if (answered === 'none') return filled ? 'people.choice.kept' : 'people.choice.left-blank'
  return 'people.choice.saved'
}

// The chooser for one question. `detail` is passed where the caller already holds
// it (a question just asked afresh); otherwise it is read by id.
export function PersonChooser({ id, detail: given = null, onClose, onAnswered }) {
  const [detail, setDetail] = useState(given)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [pick, setPick] = useState(null)
  const [link, setLink] = useState('')
  const mobile = useIsMobileScreen()
  const surface = useContext(PanelSurfaceContext)

  // ANSWERED ELSEWHERE, OR ASKED AFRESH: the question this id named is gone.
  const goneNow = useCallback(() => {
    toast(t('people.choice.gone'))
    peopleChanged()
    onAnswered?.(null)
    onClose()
  }, [onAnswered, onClose])

  useEffect(() => {
    if (given) return undefined
    let live = true
    json('GET', `/people/choices/${id}`).then((r) => {
      if (!live) return
      if (r.ok) setDetail(r.data)
      else if (r.status === 404) goneNow()
      else setError(errText(r))
    })
    return () => { live = false }
  }, [id, given]) // eslint-disable-line react-hooks/exhaustive-deps

  const answer = async (body) => {
    setBusy(true)
    setError('')
    const r = await json('POST', `/people/choices/${id}/answer`, body)
    setBusy(false)
    if (!r.ok) {
      if (r.status === 404) goneNow()
      else setError(errText(r))
      return
    }
    toast(t(answeredToast(r.data?.answered, detail?.filled)))
    peopleChanged()
    onAnswered?.(r.data)
    onClose()
  }

  return (
    // THE WHOLE SCREEN ON A PHONE, EVEN FROM INSIDE A PANEL. Every other sheet a
    // panel opens stays in the panel's box; this one is eight cards of portraits and
    // signatures, which a sheet over half a phone cannot show.
    <PanelSurfaceContext.Provider value={mobile ? null : surface}>
      <FormModal
        screen
        cross
        onClose={onClose}
        maxWidth={640}
        dirty={answerFrom(pick, link) ? 1 : 0}
        title={detail ? t('people.choice.title', { name: detail.name }) : t('common.state.loading')}
        saveLabel={t(isOrganisationKind(detail?.kind) ? 'people.choice.use-company.aria' : 'people.choice.use.aria')}
      >
        {detail
          ? (
            <ChooserForm
              detail={detail}
              pick={pick}
              link={link}
              onPick={(value) => { setPick(value); setLink('') }}
              onLink={(value) => { setLink(value); setPick(null) }}
              busy={busy}
              error={error}
              onAnswer={answer}
            />
          )
          : error ? <ErrorText>{error}</ErrorText> : <EmptyState>{t('common.state.loading')}</EmptyState>}
      </FormModal>
    </PanelSurfaceContext.Provider>
  )
}

// usePersonChooser: `node` is drawn once by the caller; `open` opens a question by
// id, or with the detail already in hand; `offer` takes what a lookup the reader
// pressed answered with and says whether it was a question.
export function usePersonChooser({ onAnswered, onClosed } = {}) {
  const [open, setOpen] = useState(null)
  const show = useCallback((id, detail = null) => setOpen({ id, detail }), [])
  const offer = useCallback((ref) => {
    if (!ref) return false
    // A press that raised a question has one more waiting: the lists and the count re-read.
    peopleChanged()
    // ANSWERED "NONE OF THESE" ONCE IS NOT ASKED AGAIN UNASKED, and a press that
    // found nothing to do has to say why and offer the way back in.
    if (ref.state === 'none') {
      toast(t('people.choice.answered-none'), { label: t('people.choice.reopen'), onClick: () => setOpen({ id: ref.id, detail: null }) })
      return true
    }
    setOpen({ id: ref.id, detail: null })
    return true
  }, [])
  const close = useCallback(() => {
    setOpen(null)
    onClosed?.()
  }, [onClosed])
  const node = open
    ? <PersonChooser key={open.id} id={open.id} detail={open.detail} onClose={close} onAnswered={onAnswered} />
    : null
  return { open: show, offer, node }
}

// The Checks tab: one row a question, oldest first.
export function PeopleChoices({ list, error, onChanged }) {
  const chooser = usePersonChooser({ onAnswered: onChanged })
  if (error) return <ErrorText>{error}</ErrorText>
  if (!list) return <EmptyState>{t('common.state.loading')}</EmptyState>
  return (
    <div className="choice-list-wrap">
      {list.length === 0 ? <EmptyState>{t('checks.people.empty')}</EmptyState> : (
        <>
          <p className="microcopy">{t('checks.people.intro')}</p>
          <ul className="choice-list">
            {list.map((c) => (
              <li key={c.id}>
                <button type="button" className="choice-row tactile" onClick={() => chooser.open(c.id)}>
                  <Face className="choice-row-face" name={c.name} />
                  <span className="choice-row-text">
                    <span className="choice-row-name" dir="auto">{c.name}</span>
                    <span className="choice-row-sub">
                      {[roleLabel(c.kind), c.work ? c.work.title || t('people.choice.work.loose') : ''].filter(Boolean).join(' · ')}
                    </span>
                  </span>
                  <span className="choice-row-count">{t('checks.people.possible', { n: c.options })}</span>
                </button>
              </li>
            ))}
          </ul>
        </>
      )}
      {chooser.node}
    </div>
  )
}
