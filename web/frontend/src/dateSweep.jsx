// THE DATE SWEEP'S CARD, on Metadata › Works (ADR-0993): one press starts the job that asks what each work with only a
// year is linked to for the rest of its date, and the card shows what happened to each. The job is the server's
// (internal/httpapi/date_sweep.go), so it goes on when the tab is closed and its list is here again on the next visit.
import { useCallback, useEffect, useState } from 'react'

import { formatDate, t } from './i18n.js'
import { formatWorkDate } from './dateField.jsx'
import { jobCounts, jobWaitingText, listJobs, readJobResult, useKindJob } from './jobs.js'
import { CardHead } from './prefRow.jsx'
import { RecordRow } from './recordRow.jsx'
import { ErrorText, GhostButton, HandCard, IconCalendar, IconNavWorks, ProgressBar, Tally } from './ui.jsx'

// The outcomes, in the order a reader has something to do about them.
const OUTCOMES = ['filled', 'disagree', 'failed', 'none', 'unlinked']
// How many of one outcome are drawn before the rest are asked for: a first sweep of a large library is thousands, and
// the card stands above the list of works. The two outcomes with nothing to be done about them get the fewest.
const SHOWN = { filled: 20, disagree: 50, failed: 20, none: 5, unlinked: 5 }

const sourceName = (slug) => t(`dates.source.${slug}`)
const names = (slugs) => [...new Set(slugs || [])].map(sourceName).join(', ')

// What one work's line says beneath its name.
function rowDetail(row) {
  switch (row.outcome) {
    case 'filled':
      return t('dates.row.filled', { date: formatWorkDate(row.year, row.md), source: sourceName(row.source) })
    case 'disagree':
      return t('dates.row.disagree', {
        year: formatWorkDate(row.year, ''),
        other: formatWorkDate(row.source_year, row.source_md || ''),
        source: sourceName(row.source),
      })
    case 'failed':
      return (row.problems || []).map((p) => t('dates.row.problem', { source: sourceName(p.source), why: p.why })).join(' · ')
    case 'unlinked':
      return row.cannot?.length ? t('dates.row.cannot', { sources: names(row.cannot) }) : t('dates.row.unlinked')
    default:
      return row.asked?.length ? t('dates.row.none', { sources: names(row.asked) }) : t('dates.row.changed')
  }
}

function Group({ outcome, rows, onOpen }) {
  const [all, setAll] = useState(false)
  const shown = all ? rows : rows.slice(0, SHOWN[outcome])
  const heading = `dates-group-${outcome}`
  return (
    <section aria-labelledby={heading}>
      <h3 id={heading} className="mono-label date-sweep-head">
        <span>{t(`dates.group.${outcome}`)}</span>
        <Tally n={rows.length} showWord word={t('dates.word.work', { count: rows.length })} icon={<IconNavWorks size={14} />} />
      </h3>
      {shown.map((row, i) => (
        <RecordRow key={`${row.type}-${row.id}`} first={i === 0} name={row.title} onOpen={() => onOpen(row)} sub={rowDetail(row)} />
      ))}
      {shown.length < rows.length && (
        <GhostButton keepLabel onClick={() => setAll(true)}>{t('dates.more', { n: rows.length })}</GhostButton>
      )}
    </section>
  )
}

export function DateSweepCard({ onDone, onOpenBook, onOpenMovie }) {
  const [last, setLast] = useState(null) // { job, works }
  const [open, setOpen] = useState(false)
  const [starting, setStarting] = useState(false)
  const [error, setError] = useState('')

  const read = useCallback(async (job) => {
    const r = await readJobResult(job.id)
    if (r.ok && r.result?.works) setLast({ job, works: r.result.works })
    else if (!r.ok) setError(r.error)
  }, [])

  // THE LAST SWEEP'S LIST, for a reader who started one and closed the tab.
  useEffect(() => {
    listJobs({ view: 'past', kind: 'dates', limit: 5 }).then((r) => {
      const job = r.ok && r.jobs.find((j) => j.kind === 'dates' && j.own && (j.state === 'succeeded' || j.state === 'stopped'))
      if (job) read(job)
    })
  }, [read])

  const sweep = useKindJob('dates', {
    onSettled: (job) => {
      if (job.state === 'failed') setError(job.error || t('error.dates.failed'))
      else read(job).then(() => setOpen(true))
      onDone?.()
    },
  })
  const busy = starting || sweep.live

  async function start() {
    if (busy) return
    setStarting(true)
    setError('')
    const r = await sweep.start({})
    setStarting(false)
    if (!r.ok) setError(r.error)
  }

  const summary = last ? jobCounts(last.job).join(' · ') : ''
  const openWork = (row) => (row.type === 'movie' ? onOpenMovie : onOpenBook)?.(row.id)
  return (
    <HandCard className={'pref-group space-y-3' + (open && !busy ? '' : ' meta-slim')}>
      <CardHead
        title={t('dates.title')}
        info={t('dates.info.body')}
        door={last && !busy ? { open, label: t('dates.list.aria'), onToggle: () => setOpen((v) => !v) } : null}
      >
        <GhostButton icon={<IconCalendar />} keepLabel disabled={busy} onClick={start}>{t('dates.start.label')}</GhostButton>
      </CardHead>
      <ErrorText>{error}</ErrorText>
      {busy && (
        <ProgressBar
          value={sweep.job?.done || 0}
          max={sweep.job?.state === 'running' ? sweep.job.total || 0 : 0}
          label={sweep.job?.state === 'queued'
            ? jobWaitingText(sweep.job)
            : sweep.job?.total > 0
              ? t('dates.progress', { done: sweep.job.done || 0, total: sweep.job.total })
              : t('dates.progress.start')}
        />
      )}
      {!busy && last && (
        <p className="microcopy">
          {summary ? t('dates.summary', { when: formatDate(new Date(last.job.finished_at || last.job.created_at)), counts: summary }) : t('dates.nothing')}
        </p>
      )}
      {!busy && open && last && OUTCOMES.map((outcome) => {
        const rows = last.works.filter((w) => w.outcome === outcome)
        return rows.length ? <Group key={outcome} outcome={outcome} rows={rows} onOpen={openWork} /> : null
      })}
    </HandCard>
  )
}
