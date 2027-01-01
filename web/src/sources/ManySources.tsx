import { useEffect, useMemo, useState } from 'react'
import { api, Refusal, type Looked, type Starter } from '../api'
import type { Words } from '../i18n/words'
import { Button, Field, Icon, Problem } from '../ui'
import { SourceAvatar, siteOf } from './parts'

/** How many sources of a selection are ticked at first: a few to read, not a pile. */
const ticked = 5

type Row = Looked & { off?: boolean }
export type Seen = { rows: Looked[]; total: number; left?: number; listed?: boolean }

/** Many sources before they are followed: those of a text or a file as Read finds them, or a selection on a subject.
 * All that can be followed is ticked, and one press follows it. */
export function ManySources({
  words,
  text,
  subject,
  folders,
  seen,
  onBack,
  onOne,
  onFollowed,
}: {
  words: Words
  text?: string
  subject?: Starter
  folders: string[]
  /** What is found, as already known (the workbench). */
  seen?: Seen
  onBack: () => void
  /** Looks at one address alone, which asks for a name and a password. */
  onOne: (address: string) => void
  /** How many were followed, and the folder when it is one for all. */
  onFollowed: (n: number, folder: string) => void
}) {
  const [rows, setRows] = useState<Row[]>(() => (subject ? fromSubject(subject) : (seen?.rows ?? [])))
  const [total, setTotal] = useState(subject ? subject.sources.length : (seen?.total ?? 0))
  const [left, setLeft] = useState(seen?.left ?? 0)
  const [listed, setListed] = useState(!!seen?.listed)
  const [looking, setLooking] = useState(!subject && (!seen || seen.rows.length < seen.total))
  // Nothing written: each goes in the folder proposed for it.
  const [folder, setFolder] = useState(subject?.name ?? '')
  const [from, setFrom] = useState(0)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')

  useEffect(() => {
    if (!text || seen) return
    const stop = new AbortController()
    api
      .lookAtMany(
        text,
        from,
        (total, left, listed) => {
          setTotal(from + total)
          setLeft(left)
          setListed(listed)
        },
        (s) => setRows((was) => (was.some((r) => r.address === s.address) ? was : [...was, s])),
        stop.signal,
      )
      .catch((err: unknown) => stop.signal.aborted || setProblem(whyNot(err, words)))
      .finally(() => stop.signal.aborted || setLooking(false))
    return () => stop.abort()
    // Once for a text, and once more for each next part of it: another text is another component.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [text, from])

  const free = (r: Row) => !r.problem && !r.following
  const chosen = rows.filter((r) => free(r) && !r.off)
  const all = chosen.length > 0 && chosen.length === rows.filter(free).length
  const turn = (which: (r: Row) => boolean, on: boolean) =>
    setRows((was) => was.map((r) => (free(r) && which(r) ? { ...r, off: !on } : r)))
  // A file comes in its folders; what is found one at a time stays where it came, with what cannot be followed last.
  const groups = useMemo(() => {
    const by = new Map<string, Row[]>()
    for (const r of rows) {
      const g = r.problem ? '!' : listed ? `/${r.folder ?? ''}` : '/'
      by.set(g, [...(by.get(g) ?? []), r])
    }
    return [...by].sort(([a], [b]) => Number(a === '!') - Number(b === '!'))
  }, [rows, listed])
  const headed = listed && groups.filter(([g]) => g !== '!').length > 1

  async function follow() {
    setBusy(true)
    setProblem('')
    try {
      const into = folder.trim()
      const done = await api.followMany(
        chosen.map((r) => ({
          url: r.url,
          title: r.title,
          siteUrl: r.siteUrl,
          list: r.list,
          watch: r.watch,
          proxy: r.proxy,
          folder: into || r.folder,
        })),
      )
      onFollowed(done.added, into)
    } catch (err) {
      setProblem(whyNot(err, words))
      setBusy(false)
    }
  }

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        void follow()
      }}
    >
      <div className="flex min-h-9 items-center justify-between gap-3">
        <p role="status" tabIndex={-1} data-focus className="outline-none text-h3 font-semibold text-strong">
          {subject
            ? subject.name
            : looking
              ? words.several.looking(rows.length, total)
              : words.several.found(rows.filter(free).length)}
        </p>
        {rows.some(free) && (
          <Button variant="ghost" size="sm" className="-me-3 max-lg:min-h-11" onClick={() => turn(() => true, !all)}>
            {all ? words.several.noneOf : words.several.all}
          </Button>
        )}
      </div>
      {looking && total > 0 && (
        <div aria-hidden className="-mt-2 h-1 overflow-hidden rounded-full bg-stat-track">
          <div
            className="h-full rounded-full bg-accent transition-[width] duration-300 ease-calm"
            style={{ width: `${(rows.length / total) * 100}%` }}
          />
        </div>
      )}
      {rows.length > 0 && (
        <div className="-mx-2 flex max-h-[min(23rem,50dvh)] flex-col overflow-y-auto">
          {groups.map(([g, some]) => (
            <section key={g}>
              {headed && g !== '!' && (
                <label className="sticky top-0 z-10 flex min-h-11 cursor-pointer items-center gap-3 bg-surface px-2 text-meta font-semibold text-strong">
                  <input
                    type="checkbox"
                    checked={some.every((r) => !free(r) || !r.off)}
                    onChange={(e) => turn((r) => (r.folder ?? '') === g.slice(1), e.target.checked)}
                    className="size-4 shrink-0 accent-accent"
                  />
                  {g.slice(1) || words.noFolder}
                  <span className="font-normal text-muted tabular-nums">{some.length}</span>
                </label>
              )}
              <ul>
                {some.map((r) => (
                  <One
                    key={r.address}
                    words={words}
                    row={r}
                    folder={!folder.trim() && !listed ? r.folder : undefined}
                    onTurn={(on) => turn((x) => x.address === r.address, on)}
                    onOne={onOne}
                  />
                ))}
              </ul>
            </section>
          ))}
          <div
            aria-hidden
            className="pointer-events-none sticky bottom-0 h-6 shrink-0 bg-linear-to-t from-surface to-transparent"
          />
        </div>
      )}
      {left > 0 && !looking && (
        <Button
          size="sm"
          className="self-start max-lg:min-h-11"
          onClick={() => {
            setLooking(true)
            setFrom(rows.length)
          }}
        >
          {words.several.left(left)}
        </Button>
      )}
      {rows.some(free) && (
        <>
          <Field
            label={words.folder}
            value={folder}
            maxLength={60}
            placeholder={
              listed ? words.several.asInFile : rows.some((r) => r.folder) ? words.several.asFound : undefined
            }
            onChange={(e) => setFolder(e.target.value)}
            list="many-folders"
          />
          <datalist id="many-folders">
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
        </>
      )}
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onBack}>{words.back}</Button>
        <Button variant="primary" type="submit" disabled={busy || chosen.length === 0}>
          {words.followN(chosen.length)}
        </Button>
      </div>
    </form>
  )
}

function One({
  words,
  row: r,
  folder,
  onTurn,
  onOne,
}: {
  words: Words
  row: Row
  folder?: string
  onTurn: (on: boolean) => void
  onOne: (address: string) => void
}) {
  const site = siteOf(r.siteUrl || r.url || r.address)
  const name = r.title || (r.problem ? r.address.replace(/^https?:\/\/(www\.)?/, '') : site)
  const says = r.problem
    ? r.problem === 'closed_site'
      ? words.several.closedShort(r.network ?? site)
      : (words.several.problem[r.problem] ?? words.several.problem.unreachable)
    : r.following
      ? words.followingAlready
      : r.waiting
        ? words.several.waitingShort
        : [r.perDay ? words.previewWrites(r.perDay, 0).replace(/\.$/, '') : '', folder, site]
            .filter(Boolean)
            .join(' · ')
  return (
    <li className="flex items-center [contain-intrinsic-size:auto_3.5rem] [content-visibility:auto]">
      <label className="flex min-h-14 min-w-0 flex-1 cursor-pointer items-center gap-3 rounded-control px-2 py-2 hover:bg-hover has-[:disabled]:cursor-default has-[:disabled]:hover:bg-transparent">
        {r.problem ? (
          <span aria-hidden className="grid w-15 shrink-0 place-items-center text-muted">
            <Icon name={r.problem === 'login_wanted' ? 'key-round' : 'x'} size="sm" />
          </span>
        ) : (
          <>
            <input
              type="checkbox"
              checked={!!r.following || !r.off}
              disabled={r.following}
              onChange={(e) => onTurn(e.target.checked)}
              className="size-4 shrink-0 accent-accent"
            />
            <SourceAvatar name={name} />
          </>
        )}
        <span className="flex min-w-0 flex-1 flex-col">
          <span className={`truncate text-body ${r.problem ? 'text-default' : 'font-medium text-strong'}`}>{name}</span>
          <span className="truncate text-meta text-muted">{says}</span>
        </span>
      </label>
      {r.problem === 'login_wanted' && (
        <Button size="sm" variant="ghost" className="max-lg:min-h-11" onClick={() => onOne(r.address)}>
          {words.several.signIn}
        </Button>
      )}
    </li>
  )
}

const fromSubject = (s: Starter): Row[] => {
  let n = 0
  return s.sources.map((x) => ({ ...x, address: x.url, off: !x.following && ++n > ticked }))
}

function whyNot(err: unknown, words: Words): string {
  if (!(err instanceof Refusal)) return words.offline
  return err.code === 'no_addresses'
    ? words.several.none
    : (words.sourceRefused[err.code] ?? (err.message || words.offline))
}
