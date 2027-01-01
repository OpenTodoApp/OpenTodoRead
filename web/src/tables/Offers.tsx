import { useEffect, useState, type PointerEvent as Press } from 'react'
import { api, type TableCard } from '../api'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'

const nameIn = (c: TableCard) => `${c.kind} ${c.markId ?? ''}/${c.itemId ?? ''}/${c.keptId ?? ''}`

const same = (a: TableCard, b: TableCard) =>
  a.kind === b.kind &&
  (a.kind === 'quote' ? a.markId === b.markId : a.itemId ? a.itemId === b.itemId : a.keptId === b.keptId)

/** What could go on the table: the person's highlights and articles close to what is there, or those a search finds.
 * Pressed, one goes on the table; with a mouse it is dragged to its place. */
export function Offers({
  table,
  there,
  words,
  onAdd,
  onGrab,
  onProblem,
}: {
  table: string
  /** What is on the table: it is not offered again. */
  there: TableCard[]
  words: Words
  onAdd: (card: TableCard) => Promise<boolean>
  onGrab?: (card: TableCard, e: Press) => void
  onProblem: (e: unknown) => void
}) {
  const w = words.tables
  const [query, setQuery] = useState('')
  const [found, setFound] = useState<{ cards: TableCard[]; q: string; near: number }>()
  const [again, setAgain] = useState(0)

  useEffect(() => {
    const q = query.trim()
    let current = true
    const timer = setTimeout(
      () => {
        api.tableOffers(table, q).then((r) => {
          if (!current) return
          setFound({ cards: r.cards, q, near: r.near })
        }, onProblem)
      },
      q ? 250 : 0,
    )
    return () => {
      current = false
      clearTimeout(timer)
    }
    // What is near is asked for again when little is left, not under the pointer each time something is laid.
    // oxlint-disable-next-line react/exhaustive-deps
  }, [table, query, again])

  const free = (cards: TableCard[] = []) => cards.filter((c) => !there.some((t) => same(c, t)))
  const near = free(found?.cards.slice(0, found.near))
  const left = free(found?.cards.slice(found.near))
  async function add(c: TableCard) {
    if ((await onAdd(c)) && !query.trim() && near.length < 3 && left.length) setAgain((n) => n + 1)
  }
  const rows = (title: string, cards: TableCard[]) => (
    <>
      {title && <h3 className="px-3 pt-4 pb-1 text-meta font-semibold text-muted">{title}</h3>}
      <ul aria-label={title || w.add} className="pt-1">
        {cards.map((c) => (
          <li key={nameIn(c)}>
            <button
              type="button"
              onClick={() => void add(c)}
              onPointerDown={(e) => e.pointerType === 'mouse' && e.button === 0 && onGrab?.(c, e)}
              className="flex w-full cursor-pointer items-start gap-3 rounded-card px-3 py-2.5 text-start hover:bg-hover"
            >
              <span className="flex min-w-0 flex-1 flex-col gap-1">
                <span className="line-clamp-3 font-serif text-[0.96875rem] leading-[1.375rem] text-strong">
                  {c.kind === 'quote' ? <span className="marker-line">{c.words}</span> : c.title}
                </span>
                <span className="w-full truncate text-hint text-muted">{c.kind === 'quote' ? c.title : c.source}</span>
              </span>
              <Icon name="plus" size="sm" className="mt-1 text-muted" />
            </button>
          </li>
        ))}
      </ul>
    </>
  )
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <label className="search-box mx-3 shrink-0">
        <Icon name="search" size="sm" />
        <input
          type="search"
          autoFocus={!globalThis.matchMedia?.('(pointer: coarse)').matches}
          aria-label={w.find}
          placeholder={words.search}
          value={query}
          maxLength={200}
          onChange={(e) => setQuery(e.target.value)}
        />
      </label>
      {found && found.q && !left.length && (
        <p role="status" className="px-5 pt-4 text-body text-muted">
          {w.nothing}
        </p>
      )}
      <div className="min-h-0 flex-1 overflow-y-auto px-2 pb-3">
        {near.length > 0 && rows(w.near, near)}
        {left.length > 0 && rows(found?.q ? '' : w.yours, left)}
      </div>
    </div>
  )
}
