import { useEffect, useState } from 'react'
import { api, Refusal, type TableSeen } from '../api'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Icon, Problem } from '../ui'
import type { Laying } from './laying'
import { Mini } from './Mini'

/** Asks which table something goes on: a new one, or one of the person's, the last changed first. */
export function PutOnTable({
  laying,
  words,
  onDone,
  onClose,
}: {
  laying: Laying
  words: Words
  /** It is there. Of a table that was there already, what takes it back. */
  onDone: (table: { id: string; name: string }, back?: () => Promise<unknown>) => void
  onClose: () => void
}) {
  const w = words.tables
  const [tables, setTables] = useState<TableSeen[]>()
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const fail = (e: unknown) => setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
  useEffect(() => {
    api.tables().then((r) => setTables(r.tables), fail)
    // oxlint-disable-next-line react/exhaustive-deps
  }, [])
  async function put(t?: TableSeen) {
    if (busy) return
    setBusy(true)
    try {
      const name = (laying.name ?? '').slice(0, 120)
      if (!t) return onDone(await api.addTable(name, laying.what))
      const { cards, there } = await api.layOnTable(t.id, laying.what)
      const fresh = cards.slice(there).map((c) => ({ id: c.id, off: true }))
      onDone(t, () => (fresh.length ? api.changeTable(t.id, { cards: fresh }) : Promise.resolve()))
    } catch (e) {
      fail(e)
      setBusy(false)
    }
  }
  const row =
    'flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-control px-2 py-1 text-start text-body text-default hover:bg-hover'
  return (
    <Dialog title={w.lay} words={words} onClose={onClose} menu>
      <Problem>{problem}</Problem>
      <ul aria-busy={busy} className="-mx-2 max-h-[50dvh] overflow-y-auto">
        <li>
          <button type="button" data-focus className={row} onClick={() => void put()}>
            <span className="flex h-9 w-14 shrink-0 items-center justify-center rounded-chip border border-dashed border-strong text-muted">
              <Icon name="plus" />
            </span>
            <span className="min-w-0 truncate">{w.new}</span>
          </button>
        </li>
        {tables
          ?.filter((t) => t.cards || t.name || t.written)
          .map((t) => (
            <li key={t.id}>
              <button type="button" className={row} onClick={() => void put(t)}>
                <span className="h-9 w-14 shrink-0 overflow-hidden rounded-chip border border-default bg-canvas">
                  <Mini dots={t.dots} className="size-full" />
                </span>
                <span className="min-w-0 truncate">{t.name || t.about || w.untitled}</span>
              </button>
            </li>
          ))}
      </ul>
    </Dialog>
  )
}
