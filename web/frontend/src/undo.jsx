import { json, errText } from './api.js'
import { t } from './i18n.js'
import { toast } from './ui.jsx'

// Undo, while you still remember.
//
// A deleted quote, work or record is kept by the server for thirty days, and the web page has no bin screen (ADR-0945),
// so this toast is the web reader's way back. Nobody who deletes the
// wrong quote wants to be told there is a bin — they want the quote back, now,
// without leaving the screen they are on.
//
// ONE HELPER, NOT SEVEN. There are five kinds and seven screens that delete one,
// and each used to write its own `json('DELETE', …)` then `load()`. Threading an
// Undo through all of them separately would mean seven chances to forget it, and
// the one that forgot would be indistinguishable from a delete that was not
// recoverable at all.
//
// The trash id comes from the DELETE's own response rather than from a lookup
// afterwards: two deletes in the same second are otherwise indistinguishable by
// time, and picking the wrong entry would restore the wrong thing.

// offerUndo — the toast that says what went and puts it back. One entry or many (a delete of forty works, a prune),
// restored one after another; a restore that fails is said, and the list is re-read either way.
export function offerUndo(ids, { label, reload } = {}) {
  const said = label || t('common.toast.deleted.label')
  if (!ids.length) {
    // An older server, or a kind that does not go to the bin. Say what happened
    // and offer nothing — an Undo that cannot work is worse than none.
    toast(said)
    return
  }
  toast(said, {
    label: t('common.action.undo.label'),
    onClick: async () => {
      let failed = null
      for (const id of ids) {
        const u = await json('POST', `/trash/${id}/restore`)
        if (!u.ok) failed = u
      }
      toast(failed ? errText(failed, t('error.undo.generic')) : t('common.toast.restored.label'))
      reload?.()
    },
  })
}

// deleteWithUndo deletes `path` and, on success, offers the Undo in the toast.
//
// `reload` is called after a successful restore — the caller's own list refresh,
// because the row has to reappear where it was. It is also called on a delete, by
// the caller, exactly as before: this helper does not take over that half, so a
// screen's existing optimistic behaviour is untouched.
//
// Returns the response, so every call site keeps its own error handling.
export async function deleteWithUndo(path, { label, reload } = {}) {
  const r = await json('DELETE', path)
  if (!r.ok) return r
  const id = r.data?.trash_id
  offerUndo(id ? [id] : [], { label, reload })
  return r
}
