import { useEffect, useRef, useState } from 'react'
import { api, type Care, type FolderFor, type Mended, type Source } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** How many broken sources are mended at once. */
const atOnce = 4

/** The fix of a care group, for all of its sources in sight: broken ones are tried again and looked for at a new address,
 * noisy ones get less room in the five, silent and unread ones are unfollowed once the person is sure. */
export function Fix({
  words,
  group,
  sources,
  busy,
  onChange,
  onMended,
  onFail,
}: {
  words: Words
  group: Exclude<Care, 'loved'>
  sources: Source[]
  busy: boolean
  onChange: (what: { weight: number } | { unfollow: true }, note: string) => void
  onMended: (note: string) => void
  onFail: (e: unknown) => void
}) {
  const [sure, setSure] = useState(false)
  const [done, setDone] = useState<number | null>(null)
  const gone = useRef(false)
  useEffect(() => {
    gone.current = false
    return () => void (gone.current = true)
  }, [])
  const n = sources.length

  async function mend() {
    setDone(0)
    const ends: Record<Mended, number> = { works: 0, moved: 0, still: 0 }
    const waiting = sources.map((s) => s.id)
    let refused: unknown
    await Promise.all(
      Array.from({ length: atOnce }, async () => {
        for (let id = waiting.shift(); id && !gone.current; id = waiting.shift()) {
          try {
            ends[(await api.mendSource(id)).outcome]++
          } catch (e) {
            // One that cannot be tried does not stop the others.
            refused = e
            ends.still++
          }
          setDone((d) => (d ?? 0) + 1)
        }
      }),
    )
    if (gone.current) return
    setDone(null)
    if (ends.works + ends.moved === 0 && refused) onFail(refused)
    else onMended(words.tidy.mended(ends.works, ends.moved, ends.still))
  }

  if (group === 'broken')
    return (
      <Button size="sm" className="max-lg:min-h-11" disabled={busy || done !== null} onClick={() => void mend()}>
        <Icon name="rotate-ccw" size="xs" />
        <span role="status" className="tabular-nums">
          {done === null ? words.tidy.mend(n) : words.tidy.mending(done, n)}
        </span>
      </Button>
    )
  if (group === 'noisy')
    return (
      <Button
        size="sm"
        className="max-lg:min-h-11"
        disabled={busy}
        onClick={() => onChange({ weight: -1 }, words.tidy.quieter(n))}
      >
        {words.tidy.lessRoom(n)}
      </Button>
    )
  return (
    <Button
      size="sm"
      variant={sure ? 'danger' : undefined}
      className="max-lg:min-h-11"
      disabled={busy}
      onClick={() => (sure ? onChange({ unfollow: true }, words.unfollowedN(n)) : setSure(true))}
    >
      {sure ? words.unfollowNSure(n) : words.unfollowN(n)}
    </Button>
  )
}

/** The folders proposed for the sources without one: each can be left out, and one press moves the rest. */
export function Folders({
  words,
  known,
  busy,
  onMove,
}: {
  words: Words
  /** The proposals, given by the workbench instead of asked. */
  known?: FolderFor[]
  busy: boolean
  onMove: (folders: { folder: string; ids: string[] }[], n: number) => void
}) {
  const [found, setFound] = useState<FolderFor[]>(known ?? [])
  const [out, setOut] = useState<Set<string>>(new Set())
  useEffect(() => {
    if (known) return
    let gone = false
    // A help beside the list: when it cannot be had, the page says nothing of it.
    api.foldersForLoose().then(
      (r) => gone || setFound(r.folders ?? []),
      () => {},
    )
    return () => void (gone = true)
  }, [known])
  if (found.length === 0) return null
  const taken = found
    .map((f) => ({ folder: f.folder, ids: f.sources.map((s) => s.id).filter((id) => !out.has(id)) }))
    .filter((f) => f.ids.length > 0)
  const n = taken.reduce((sum, f) => sum + f.ids.length, 0)
  return (
    <section aria-label={words.tidy.folders} className="flex flex-col gap-3 border-b border-default pb-4">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="min-w-40 flex-1 text-body font-semibold text-strong">{words.tidy.folders}</h2>
        <Button
          size="sm"
          variant="primary"
          className="max-lg:min-h-11"
          disabled={busy || n === 0}
          onClick={() => onMove(taken, n)}
        >
          {words.tidy.move(n)}
        </Button>
      </div>
      <ul className="flex flex-col gap-3">
        {found.map((f) => (
          <li key={f.folder} className="flex flex-col gap-1.5 sm:flex-row sm:gap-4">
            <span className="flex items-center gap-2 text-body text-default sm:w-36 sm:shrink-0 sm:self-start sm:min-h-9">
              <Icon name="folder" size="sm" className="text-muted" />
              <span className="truncate">{f.folder}</span>
            </span>
            <span className="flex min-w-0 flex-1 flex-wrap gap-1.5">
              {f.sources.map((s) => {
                const on = !out.has(s.id)
                return (
                  <button
                    key={s.id}
                    type="button"
                    aria-pressed={on}
                    onClick={() => {
                      const next = new Set(out)
                      if (on) next.add(s.id)
                      else next.delete(s.id)
                      setOut(next)
                    }}
                    className={`flex min-h-9 max-w-full cursor-pointer items-center gap-1.5 rounded-full border px-3 text-body pointer-coarse:min-h-11 ${on ? 'border-accent bg-accent-soft text-on-accent-soft' : 'border-default text-muted hover:bg-hover'}`}
                  >
                    <Icon name={on ? 'check' : 'plus'} size="xs" />
                    <span className="truncate">{s.name}</span>
                  </button>
                )
              })}
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}

export type Order = 'folder' | 'writes' | 'unread' | 'silent' | 'name'
export const orders: Order[] = ['folder', 'writes', 'unread', 'silent', 'name']

const share = (s: Source) => (s.articles30 ? (s.opened30 ?? 0) / s.articles30 : 2)
const by: Record<Order, (a: Source, b: Source) => number> = {
  // Folders as the person put them, the sources without one last.
  folder: (a, b) => Number(a.folder === '') - Number(b.folder === ''),
  writes: (a, b) => (b.articles30 ?? 0) - (a.articles30 ?? 0),
  // Those that write nothing are not unread: they come last.
  unread: (a, b) => share(a) - share(b) || (b.articles30 ?? 0) - (a.articles30 ?? 0),
  silent: (a, b) => (a.last ?? '').localeCompare(b.last ?? ''),
  name: (a, b) => a.name.localeCompare(b.name),
}
export const sorted = (list: Source[], order: Order) => [...list].sort(by[order])
