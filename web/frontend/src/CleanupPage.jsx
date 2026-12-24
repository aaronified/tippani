import { lazy, Suspense, useEffect, useMemo, useState } from 'react'
import { errText, json } from './api.js'
import { t } from './i18n.js'
import {
  BulkBar,
  Card,
  Cover,
  EmptyState,
  FilterChip,
  GhostButton,
  IconCheck,
  IconChevron,
  IconClose,
  IconHighlight,
  IconDialogue,
  IconEdit,
  IconQuote,
  IconRefresh,
  IconReset,
  InfoDot,
  MonoLabel,
  Scroller,
  SectionHead,
  Tooltip,
  toast,
  useIsMobileScreen,
  useScreenBar,
  useScreenSearch,
  IconArrow,
} from './ui.jsx'
import { ContextDialog, contextSubject, useHasContext } from './sources.jsx'

// Loaded when a quote is first opened for editing: the three forms live in screens this
// page otherwise never touches.
const QuoteEditDialog = lazy(() => import('./QuoteEditDialog.jsx'))

// Stray marks — every quote in the library, read once, and what a page left
// behind in it.
//
// A PAGE RATHER THAN A CARD, and the bin's argument (BinPage.jsx) applies here
// word for word: a settings card is a control panel, and this is a list of
// unbounded length whose rows carry four facts each — which rule fired, in which
// text, how many times, and the words around it. In a 300px grid column the
// snippet is the fact that gets truncated, and the snippet is the whole reason to
// look.
//
// IT REPORTED AND NEVER EDITED, AND NOW IT ASKS (2.2.1). The original note here
// said a fix button was worse than a list you read once, because every rule has a
// false positive that is somebody's real writing. That was an argument against a
// "fix all" — one press over five hundred finds with no diff — and it stands. What
// it ruled out too much of is the smaller control the reader actually asked for:
// **the rewrite, shown, accepted or refused one finding at a time**.
//
// So every finding now carries what it would become, drawn beside what it is, with
// the find marked in both — and two answers:
//
//	Accept   rewrites THAT field by THAT rule. Nothing else on the quote moves, and
//	         the server applies the rule itself rather than storing a string the
//	         client sent (cleanup_apply_handlers.go).
//	Ignore   remembers the refusal (0052) and takes the finding off this list. The
//	         words are untouched. It is remembered per FINDING, not per field, so
//	         accepting something else on the same quote does not bring it back.
//
// TWO BUCKETS, ONE SCAN. `To answer` and `Ignored` are two partitions of one walk
// on the server, so the counts cannot disagree; the reader can go and undo a
// refusal, which is the thing that makes refusing safe.
//
// STILL ONE ROUND TRIP PER VIEW. The rule filter is a view of a list already in
// hand; a bucket change and an answer are the only things that refetch, because
// both change what the list IS.

// The three kinds the sweep reports, in the bin's vocabulary. ONE VOCABULARY, not
// a second set of words for the same three things — a highlight is a দাগ on both
// screens — so these are bin.* keys, held as keys and resolved where they are
// drawn (a table of resolved words freezes the language at import time).
const KIND_LABELS = {
  book: 'bin.kind.annotation.label',
  screen: 'bin.kind.dialogue.label',
  quote: 'bin.kind.quote.label',
}

const KIND_ICONS = {
  book: <IconHighlight />,
  screen: <IconDialogue />,
  quote: <IconQuote />,
}

// The context route's word for a sweep kind (see contextKind in sources.jsx, which takes the
// selection's word instead).
const CONTEXT_KIND = { book: 'annotation', screen: 'dialogue', quote: 'utterance' }

// One line of evidence: the words round a find, with the find itself highlighted. The
// server sends the line in three parts, so a « or » in the reader's own words is never
// mistaken for the edge of a find.
//
// A find can have no width at all (a zero-width space, a soft hyphen, or the join left
// where something was removed), so those get a drawn bar rather than a background on
// nothing.
const ZERO_WIDTH = /[\u00ad\u200b\u2060\ufeff]/g

function Evidence({ parts, text }) {
  if (!parts) return text
  const [before, match, after] = parts
  const blank = !match.replace(ZERO_WIDTH, '')
  return (
    <>
      {before}
      <mark className={blank ? 'cleanup-mark is-blank' : 'cleanup-mark'}>{match}</mark>
      {after}
    </>
  )
}

// The line as it reads, which is what a search types against.
const plain = (parts, text) => (parts ? parts.join('') : text)

// What a reader can do with the QUOTE, as opposed to with one of its finds: change its words
// (the same form the work's page opens) and, when the file it came from is attached and has
// the lines around it, read it in context. The context door appears only when there is some.
function QuoteDoors({ it, onEdit, onContext }) {
  const has = useHasContext(contextSubject(CONTEXT_KIND[it.kind]), it.work_id, it.id)
  return (
    <div className="cleanup-doors">
      <button type="button" className="tp-link tp-link-icon" onClick={onEdit}>
        <IconEdit />
        <span>{t('common.action.edit.label')}</span>
      </button>
      {has && (
        <button type="button" className="tp-link tp-link-icon" onClick={onContext}>
          <IconQuote />
          <span>{t('context.title')}</span>
        </button>
      )}
    </div>
  )
}

export default function CleanupPage({ onOpenBook, onOpenMovie, onOpenQuotes, embedded = false }) {
  const mobile = useIsMobileScreen()
  const [data, setData] = useState(null) // null = still reading
  const [rule, setRule] = useState('all')
  const [bucket, setBucket] = useState('open')
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState(null) // {kind, id}: a quote open in its edit form
  const [viewing, setViewing] = useState(null) // {kind, id}: a quote open in its context
  // Bumped by an answer, which is what re-runs the sweep. A refetch rather than a
  // local edit: accepting can turn out to be stale or a duplicate, and the server's
  // second answer is the only honest one.
  const [nonce, setNonce] = useState(0)
  // THE SHELL'S FIELD NARROWS THIS PAGE. Search always means "within what you are looking at"; the pill's
  // cross is the way out to the library (ADR-0831).
  const [q, setQ] = useState('')
  useScreenSearch({ key: 'checks-marks', label: t('shell.search.where.marks'), onQuery: setQ })
  // The works folded shut, by group key. Folding only tidies the page: Select all still reaches the finds of
  // a folded work, so its total is the same open or shut (see shownFinds).
  const [folded, setFolded] = useState(() => new Set())
  const toggleFold = (key) =>
    setFolded((s) => {
      const next = new Set(s)
      next.has(key) ? next.delete(key) : next.add(key)
      return next
    })

  useEffect(() => {
    let stale = false
    setData(null)
    json('GET', `/cleanup?bucket=${bucket}`).then((r) => {
      if (stale) return
      if (!r.ok) {
        toast(errText(r, t('error.cleanup.generic')))
        // An empty answer rather than a permanent "reading…": a page stuck on its
        // loading line is indistinguishable from a slow server.
        return setData({ rules: [], items: [], scanned: 0, counts: {} })
      }
      setData(r.data)
    })
    return () => {
      stale = true
    }
  }, [bucket, nonce])

  // One finding, as the server identifies it. The hash is what makes an ignore
  // about THIS find rather than about the rule on the field for ever.
  const target = (it, f) => ({ kind: it.kind, id: it.id, field: f.field, rule: f.rule, match_hash: f.match_hash })

  // THE SELECTION IS OVER FINDINGS, NOT OVER ROWS, and the five fields `target`
  // already sends are exactly its identity — so the key is that object flattened
  // and the bulk call is the selection mapped straight back to it.
  //
  // KEYED ON `match_hash` RATHER THAN ON A POSITION, and that is load-bearing: it
  // is what makes a find whose text changed under the reader drop OUT of the
  // selection on the next read instead of being answered blind. That is the same
  // fact `accept`'s toast reports as `stale`, caught one step earlier.
  const targetKey = (it, f) => `${it.kind}:${it.id}:${f.field}:${f.rule}:${f.match_hash}`
  const [sel, setSel] = useState(() => new Set())
  const clearSel = () => setSel(new Set())
  const toggleKey = (key) =>
    setSel((s) => {
      const next = new Set(s)
      next.has(key) ? next.delete(key) : next.add(key)
      return next
    })

  async function answer(path, items, said) {
    setBusy(true)
    const r = await json('POST', path, { items })
    setBusy(false)
    if (!r.ok) return toast(errText(r, t('error.save.generic')))
    said(r.data || {})
    // The answered finds are about to stop existing, so the selection goes with
    // them rather than surviving as keys that match nothing.
    clearSel()
    setNonce((n) => n + 1)
  }

  const accept = (items) =>
    answer('/cleanup/accept', items, ({ applied = 0, stale = 0, duplicates = 0 }) => {
      // Reported, not assumed. A finding whose text changed since the page was drawn
      // is stale, and a correction that would collide with another quote is a
      // duplicate — in both cases the words are still exactly as they were, which
      // the reader has to be told rather than left to notice.
      if (applied > 0) toast(t('cleanup.toast.applied', { n: applied }))
      if (stale > 0) toast(t('cleanup.toast.stale', { n: stale }))
      if (duplicates > 0) toast(t('cleanup.toast.duplicate', { n: duplicates }))
    })

  const setIgnored = (items, ignore) =>
    answer(ignore ? '/cleanup/ignore' : '/cleanup/unignore', items, () =>
      toast(ignore ? t('cleanup.toast.ignored', { n: items.length }) : t('cleanup.toast.restored', { n: items.length })),
    )

  // MEMOISED ON `data`, NOT ON A DERIVED ARRAY. `data?.items || []` is a fresh
  // array every render, so a memo keyed on it recomputes every render and — worse
  // — the effect below that watches `chips` would fire on every render too.
  // Keying everything on the one thing that actually changes fixes both.
  const items = useMemo(() => data?.items || [], [data])

  // How many times each rule fired, across the whole sweep. The counts are what
  // decide which chips exist: a chip for a rule that found nothing is a control
  // that can only ever empty the list.
  const hits = useMemo(() => {
    const out = new Map()
    for (const it of items) {
      for (const f of it.findings) out.set(f.rule, (out.get(f.rule) || 0) + 1)
    }
    return out
  }, [items])

  // In the SERVER's order, which is the order a reader is likely to care about —
  // not the order the chips happen to be counted in. resp.rules is the whole set
  // whether or not it fired, which is exactly what makes this filterable.
  const chips = useMemo(() => (data?.rules || []).filter((r) => hits.has(r)), [data, hits])

  // MEMOISED FOR THE REASON `items` ABOVE GIVES: it feeds `shownFinds`, and a memo
  // keyed on a list rebuilt every render is a memo that never holds.
  // AND BY WHAT WAS TYPED: a work's title or a rule's name keeps everything under it; otherwise a quote stays
  // when one of its finds' own words (the marked snippet) has the text.
  const shown = useMemo(() => {
    const byRule = rule === 'all' ? items : items.filter((it) => it.findings.some((f) => f.rule === rule))
    const needle = q.trim().toLowerCase()
    if (!needle) return byRule
    const has = (s) => String(s || '').toLowerCase().includes(needle)
    return byRule.filter(
      (it) =>
        has(it.work_title) ||
        has(t(KIND_LABELS[it.kind])) ||
        it.findings.some(
          (f) => has(plain(f.snippet_parts, f.snippet)) || has(plain(f.after_parts, f.after_snippet)) || has(t(`cleanup.rule.${f.rule}.label`)),
        ),
    )
  }, [items, rule, q])

  // GROUPED BY WORK, the way a reader thinks of them: "the three things wrong in Moby-Dick",
  // not forty rows that each repeat the title. The server's order (book, screen, quote, by
  // id) already keeps a work's quotes together, but a Map is what makes that a fact here
  // instead of a coincidence. Standalone quotes have no work and share one group.
  const groups = useMemo(() => {
    const out = new Map()
    for (const it of shown) {
      const key = it.kind === 'quote' ? 'quote' : `${it.kind}:${it.work_id}`
      if (!out.has(key)) out.set(key, { key, kind: it.kind, id: it.work_id, title: it.work_title, cover: it.work_cover, items: [] })
      out.get(key).items.push(it)
    }
    return [...out.values()]
  }, [shown])

  // THE FINDINGS THE FILTERS LEAVE, flattened, and the list below draws from the
  // same `found` rule filter — so a selection made under one rule chip is neither
  // acted on nor silently lost when the chip changes: it stays in the Set and
  // simply stops being part of what the bar is about, which is how the staging
  // half above behaves with its own `shownIds`.
  const shownFinds = useMemo(() => {
    const out = []
    for (const g of groups) {
      for (const it of g.items) {
        for (const f of rule === 'all' ? it.findings : it.findings.filter((x) => x.rule === rule)) {
          out.push({ it, f, key: targetKey(it, f) })
        }
      }
    }
    return out
  }, [groups, rule])
  const picked = shownFinds.filter((x) => sel.has(x.key))
  const n = picked.length
  const allShownPicked = shownFinds.length > 0 && n === shownFinds.length
  // ACCEPT ONLY REACHES WHAT HAS A REWRITE. A rule that finds something it cannot
  // correct sends no `after_snippet`, and the per-find Accept is drawn only when
  // there is one — so the bulk verb counts the same condition and says the number
  // out loud rather than quietly answering a subset of what was ticked.
  const acceptable = picked.filter((x) => x.f.after_snippet)

  // A filter that outlives what it was filtering would leave the page reading
  // "nothing of that kind" over a list with rows in it. Nothing can remove a
  // finding while the page is open — there is no fix button — but a refetch after
  // an edit elsewhere can, so the guard is here for the same reason the bin's is.
  useEffect(() => {
    if (rule !== 'all' && data && !chips.includes(rule)) setRule('all')
  }, [rule, chips, data])

  // Past the cap the scan stops early, so the number read is not the library's and
  // "of" would claim it was.
  const counts =
    data === null
      ? ''
      : t(data.truncated ? 'cleanup.counts.truncated' : bucket === 'ignored' ? 'cleanup.counts.ignored' : 'cleanup.counts.open', {
          n: items.length,
          m: data.scanned,
          noun: t('unit.quote', { count: data.scanned }),
        })
  const ignoredCount = data?.counts?.ignored ?? 0

  // One sideways row on a phone, where a wrapped legend pushed the first find halfway down the
  // screen; a desk has the width to show every chip, so there the row wraps.
  const RuleRow = mobile ? Scroller : 'div'

  // THE TWO BUCKETS ARE A CHOICE among two known values, which is what a ticked
  // menu row is for, and Rescan is the screen's one verb. Published even when
  // embedded in Checks: the ⋯ belongs to the shell and names whatever screen is
  // up, and Checks IS this screen plus the staging queue.
  useScreenBar({
    actions: () => [
      { id: 'h-show', heading: t('cleanup.bucket.heading') },
      { id: 'b-open', label: t('cleanup.bucket.open.label'), checked: bucket === 'open', onClick: () => { setBucket('open'); setRule('all') } },
      { id: 'b-ignored', label: t('cleanup.bucket.ignored.label', { n: ignoredCount }), checked: bucket === 'ignored', onClick: () => { setBucket('ignored'); setRule('all') } },
      { id: 'h-do', heading: t('common.mono.actions.label') },
      { id: 'rescan', icon: <IconRefresh />, label: t('cleanup.rescan.label'), onClick: () => setNonce((n) => n + 1) },
    ],
  })

  // THE POSTER OPENS THE WORK (see the group header below). A book highlight and a film line
  // each have one; a standalone quote has none, so its group is not a door.
  // NOT A DEEP LINK TO THE QUOTE ITSELF: Edit and In context are the doors to the quote.

  return (
    <section className="space-y-6" data-screen-label="cleanup">
      <div className={mobile && !embedded ? 'mobile-sticky-bar' : ''}>
        {/* NO BACK LINK, for the bin's reason. Both screens named Settings as the
            one door in, and both stopped being reachable from it when Checks was
            built and Settings lost their tiles — so the arrow pointed at a page
            that no longer contains this one. The crumb says where you are and the
            rail says how to leave, on this screen as on every other. */}
        {/* The dot rides in the header rather than on a label row of its own: the
            page has no controls to sit beside, and a lone MonoLabel repeating the
            title above it is a second copy of the same word. */}
        {/* Inside Checks the tab already names this page, so the heading is kept for
            the document's outline and not drawn a second time. */}
        <SectionHead
          embedded={embedded}
          titleHidden
          title={t('cleanup.title')}
          counts={counts}
          right={<InfoDot title={t('cleanup.info.title')} text={t('cleanup.info.body')} />}
        />
      </div>

      <Card>
        <div className="space-y-4">
          {/* THE TWO BUCKETS, and the Ignored one is drawn even at zero — unlike
              the rule chips below, which only exist for a rule that fired. It is
              not a filter over what is on screen; it is the other half of the page,
              and somebody who has just pressed Ignore has to be able to find what
              they ignored. */}
          <div className="flex flex-wrap items-center gap-2">
            <FilterChip
              active={bucket === 'open'}
              keepLabel
              label={t('cleanup.bucket.open.label')}
              onClick={() => { setBucket('open'); setRule('all') }}
            />
            <FilterChip
              active={bucket === 'ignored'}
              keepLabel
              label={t('cleanup.bucket.ignored.label', { n: ignoredCount })}
              onClick={() => { setBucket('ignored'); setRule('all') }}
            />
            <span className="ml-auto">
              <GhostButton icon={<IconRefresh />} onClick={() => setNonce((n) => n + 1)} disabled={busy}>
                {t('cleanup.rescan.label')}
              </GhostButton>
            </span>
          </div>

          {/* PHONE ONLY, as on the Metadata consoles (ADR-0983): a desk types into
              the shell's field, and a phone draws none, so there was no way to
              narrow this page (W-227). The same name as that field's, because it
              is the same search. */}
          {mobile && (items.length > 0 || q) && (
            <input
              className="tp-input w-full"
              type="search"
              placeholder={t('metadata.search.placeholder')}
              aria-label={t('shell.search.aria.screen', { where: t('shell.search.where.marks') })}
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          )}

          {/* THE RULE LEGEND IS THE FILTER. Two lists — "here is what I look for"
              and "here is what I found" — would say the same thing twice, so a
              chip carries its rule's name, its count, and its one-line
              explanation in the bubble. */}
          {chips.length > 1 && (
            <RuleRow {...(mobile ? { axis: 'x', className: 'cleanup-rules' } : { className: 'flex flex-wrap items-center gap-2' })}>
              <FilterChip
                active={rule === 'all'}
                keepLabel
                label={t('cleanup.filter.all.label')}
                onClick={() => setRule('all')}
              />
              {chips.map((r) => (
                // The bubble carries the rule's one-line explanation. FilterChip
                // only grows its own tooltip when it can lose its words to the
                // Button labels preference, and these keep them — so the wrapper
                // is what gives a rule somewhere to explain itself.
                <Tooltip key={r} label={t(`cleanup.rule.${r}.body`)} side="top">
                  <FilterChip
                    active={rule === r}
                    keepLabel
                    label={`${t(`cleanup.rule.${r}.label`)} ${t('cleanup.row.times', { n: hits.get(r) })}`}
                    onClick={() => setRule(r)}
                  />
                </Tooltip>
              ))}
            </RuleRow>
          )}

          {/* THERE IS NO ACCEPT-ALL, and it was here for one afternoon. It is the
              control cleanup.go's original note was arguing against, one filter
              narrower: a press that rewrites up to five hundred fields on rules that
              each carry a known false positive, with the diffs scrolled past rather
              than read. The row's own button is the feature; a button that skips the
              row is the feature undone. Nobody asked for it either. */}

          {data === null && <p className="microcopy">{t('cleanup.state.loading')}</p>}
          {data !== null && items.length === 0 && (
            <EmptyState>{bucket === 'ignored' ? t('cleanup.state.none-ignored') : t('cleanup.state.clean')}</EmptyState>
          )}
          {data !== null && items.length > 0 && shown.length === 0 && (
            <EmptyState>{q.trim() ? t('cleanup.state.no-match', { q: q.trim() }) : t('cleanup.state.clean-rule')}</EmptyState>
          )}

          {data?.truncated && (
            <p className="microcopy">
              {t('cleanup.state.truncated', {
                count: t('common.count.phrase', {
                  n: items.length,
                  noun: t('unit.quote', { count: items.length }),
                }),
              })}
            </p>
          )}

          {/* SELECT ALL, IN THE ROW THE FILTERS ARE IN, exactly where the staging
              half above puts its own — the two sections sit on one screen (Checks),
              and a reader who has learnt the tick row on the top half should not
              have to learn a second mechanism eight inches lower. "All" here means
              all the finds the rule chip is currently showing, which is what makes
              this control also the answer to "accept every one of this rule". */}
          {shownFinds.length > 0 && (
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={allShownPicked}
                onChange={() => setSel(allShownPicked ? new Set() : new Set(shownFinds.map((x) => x.key)))}
              />
              <span className="microcopy">{t('cleanup.select-all.label', { n: shownFinds.length })}</span>
            </label>
          )}

          {/* THE ENDPOINTS HAVE ALWAYS TAKEN MANY AND THIS SCREEN OFFERED ONE.
              `/cleanup/accept`, `/cleanup/ignore` and `/cleanup/unignore` each take
              a list, and every call site passed a single-element array — so four
              hundred finds of one rule were four hundred presses over an endpoint
              that would have taken the lot. */}
          <BulkBar n={n} onClear={clearSel}>
            {bucket === 'open' ? (
              <>
                {/* No Accept at all when nothing ticked has a rewrite: a greyed "Accept 0"
                    is a control that can do nothing and says nothing about why. */}
                {acceptable.length > 0 && (
                  <GhostButton
                    icon={<IconCheck />}
                    keepLabel
                    disabled={busy}
                    onClick={() => accept(acceptable.map((x) => target(x.it, x.f)))}
                  >
                    {t('cleanup.bulk.accept.label', { n: acceptable.length })}
                  </GhostButton>
                )}
                <Tooltip label={t('cleanup.ignore.tip')}>
                  <GhostButton
                    icon={<IconClose />}
                    keepLabel
                    disabled={busy}
                    onClick={() => setIgnored(picked.map((x) => target(x.it, x.f)), true)}
                  >
                    {t('cleanup.bulk.ignore.label')}
                  </GhostButton>
                </Tooltip>
                {n > acceptable.length && (
                  <span className="microcopy">{t('cleanup.bulk.unfixable', { n: n - acceptable.length })}</span>
                )}
              </>
            ) : (
              <GhostButton
                icon={<IconReset />}
                keepLabel
                disabled={busy}
                onClick={() => setIgnored(picked.map((x) => target(x.it, x.f)), false)}
              >
                {t('cleanup.bulk.restore.label')}
              </GhostButton>
            )}
          </BulkBar>

          {groups.length > 0 && (
            <ul className="cleanup-groups">
              {groups.map((g) => {
                const label = g.title || t('cleanup.row.no-work.label')
                const shut = folded.has(g.key)
                return (
                  <li key={g.key} className="cleanup-group">
                    {/* THE POSTER IS THE WAY INTO THE WORK, and the only one. The old row had a
                        button of its own on the far end that said what it did in a tooltip
                        and nowhere else; a work's picture at the head of its group says it by
                        being the work. A group with no picture (a book without a cover, the
                        standalone quotes) draws its kind's glyph and is not a door. */}
                    <div className="cleanup-group-head">
                      <button
                        type="button"
                        className="cleanup-fold"
                        aria-expanded={!shut}
                        aria-label={t(shut ? 'cleanup.group.unfold.aria' : 'cleanup.group.fold.aria', { label })}
                        onClick={() => toggleFold(g.key)}
                      >
                        <IconChevron open={!shut} size={18} />
                      </button>
                      {g.kind !== 'quote' ? (
                        <Tooltip label={t('cleanup.row.open.tip')} side="top">
                          <button
                            type="button"
                            className="cleanup-poster"
                            aria-label={t('cleanup.row.open.aria', { label })}
                            onClick={() => (g.kind === 'book' ? onOpenBook(g.id) : onOpenMovie(g.id))}
                          >
                            <Cover path={g.cover} title={g.title} />
                          </button>
                        </Tooltip>
                      ) : (
                        <span className="cleanup-poster cleanup-poster-none" aria-hidden="true">{KIND_ICONS.quote}</span>
                      )}
                      <div className="min-w-0 flex-1">
                        <span className="cleanup-work">{label}</span>
                        <MonoLabel>
                          {t(KIND_LABELS[g.kind])} · {t('common.count.phrase', { n: g.items.length, noun: t('unit.quote', { count: g.items.length }) })}
                        </MonoLabel>
                      </div>
                    </div>
                    {!shut && <ul className="cleanup-quotes">
                      {g.items.map((it) => {
                        // Filtered inside the row too, so picking a rule shows that rule's
                        // finds rather than every find on a quote that happens to have one.
                        const found = rule === 'all' ? it.findings : it.findings.filter((f) => f.rule === rule)
                        return (
                          <li key={`${it.kind}-${it.id}`} className="cleanup-row">
                            <QuoteDoors
                              it={it}
                              onEdit={() => setEditing({ kind: it.kind, id: it.id })}
                              onContext={() => setViewing({ kind: CONTEXT_KIND[it.kind], id: it.id })}
                            />

                            <ul className="cleanup-finds">
                              {found.map((f, i) => (
                                <li key={`${f.rule}-${f.field}-${i}`}>
                                  {/* THE TICK LEADS THE FIND, on the line that names the
                                      rule, because that line is what the reader is judging
                                      — the snippet below it is the evidence for it. */}
                                  <label className="flex items-center gap-2">
                                    <input
                                      type="checkbox"
                                      checked={sel.has(targetKey(it, f))}
                                      onChange={() => toggleKey(targetKey(it, f))}
                                      aria-label={t('cleanup.row.pick.aria', { rule: t(`cleanup.rule.${f.rule}.label`) })}
                                    />
                                  <p className="microcopy">
                                    {[
                                      t(`cleanup.rule.${f.rule}.label`),
                                      t(`cleanup.field.${f.field}.label`),
                                      f.count > 1 && t('cleanup.row.times', { n: f.count }),
                                    ]
                                      .filter(Boolean)
                                      .join(' · ')}
                                  </p>
                                  </label>
                                  {/* THE SNIPPET IS THE EVIDENCE. Half these rules find
                                      something with no appearance at all, so the
                                      highlight is the only thing to see — and the CSS
                                      keeps whitespace rather than collapsing it, which
                                      is what makes two spaces look like two. */}
                                  <p className="cleanup-snippet" dir="auto">
                                    <Evidence parts={f.snippet_parts} text={f.snippet} />
                                  </p>
                                  {/* AND WHAT IT WOULD BECOME, in the same context and marked
                                      the same way. Both lines come from the server, produced by
                                      the function that does the writing — so what is on screen
                                      is what will happen, rather than a diff this page computed
                                      and hoped matched. The first version drew the whole
                                      rewritten field here, unmarked, which in a long quote left
                                      the reader comparing two paragraphs by eye. A rule with no
                                      rewrite in this build sends no snippet, and then there is
                                      nothing to accept. */}
                                  {f.after_snippet && (
                                    <p className="cleanup-after" dir="auto">
                                      <span className="cleanup-arrow" aria-hidden="true"><IconArrow size={14} /></span>
                                      <Evidence parts={f.after_parts} text={f.after_snippet} />
                                    </p>
                                  )}
                                  <div className="cleanup-answers">
                                    {bucket === 'open' ? (
                                      <>
                                        {f.after_snippet && (
                                          <GhostButton
                                            icon={<IconCheck />}
                                            keepLabel
                                            disabled={busy}
                                            onClick={() => accept([target(it, f)])}
                                          >
                                            {t('cleanup.accept.label')}
                                          </GhostButton>
                                        )}
                                        <Tooltip label={t('cleanup.ignore.tip')}>
                                          <GhostButton
                                            icon={<IconClose />}
                                            keepLabel
                                            disabled={busy}
                                            onClick={() => setIgnored([target(it, f)], true)}
                                          >
                                            {t('cleanup.ignore.label')}
                                          </GhostButton>
                                        </Tooltip>
                                      </>
                                    ) : (
                                      <GhostButton
                                        icon={<IconReset />}
                                        keepLabel
                                        disabled={busy}
                                        onClick={() => setIgnored([target(it, f)], false)}
                                      >
                                        {t('cleanup.restore.label')}
                                      </GhostButton>
                                    )}
                                  </div>
                                </li>
                              ))}
                            </ul>
                          </li>
                        )
                      })}
                    </ul>}
                  </li>
                )
              })}
            </ul>
          )}
          {editing && (
            <Suspense fallback={null}>
              <QuoteEditDialog
                kind={editing.kind}
                id={editing.id}
                onClose={() => setEditing(null)}
                onSaved={() => { setEditing(null); setNonce((n) => n + 1) }}
              />
            </Suspense>
          )}
          {viewing && <ContextDialog kind={viewing.kind} id={viewing.id} onClose={() => setViewing(null)} />}
        </div>
      </Card>
    </section>
  )
}
