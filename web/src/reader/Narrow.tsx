import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, type Listed, type Month, type Source } from '../api'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon, Problem } from '../ui'
import { levels } from './collections'
import { Dialog } from './Dialog'

/** What a list is narrowed to besides its part and its words: one source or a folder of them, a collection, and the month
 * it begins with. */
export type Narrow = Pick<Listed, 'source' | 'folder' | 'label' | 'month'>

const row =
  'flex min-h-9 w-full min-w-0 cursor-pointer items-center gap-2.5 rounded-control px-2 text-start text-body text-default hover:bg-hover pointer-coarse:min-h-11'

/** A filter by its name; once it is set, what it is set to, and the cross that takes it away. Its choices open beside it,
 * on a phone from the bottom. */
function Filter({
  words,
  name,
  value,
  onClear,
  className = '',
  children,
}: {
  words: Words
  name: string
  value?: string
  onClear: () => void
  className?: string
  children: (close: () => void) => ReactNode
}) {
  const [open, setOpen] = useState(false)
  return (
    <span
      className={`flex max-w-full min-w-0 items-center rounded-full text-body ${value ? 'bg-accent-soft text-accent' : 'text-default first:-ms-3'} ${className}`}
    >
      <button
        type="button"
        aria-haspopup="dialog"
        aria-label={value ? `${name}: ${value}` : undefined}
        onClick={() => setOpen(true)}
        className={`flex min-h-9 min-w-0 cursor-pointer items-center gap-1 rounded-full ps-3 pointer-coarse:min-h-11 ${value ? 'pe-1' : `pe-2 hover:bg-hover ${open ? 'bg-selected' : ''}`}`}
      >
        <span className="max-w-48 truncate">{value ?? name}</span>
        {!value && <Icon name="chevron-right" size="xs" className="rotate-90 text-muted" />}
      </button>
      {value && (
        <button
          type="button"
          aria-label={words.narrow.clear(value)}
          onClick={onClear}
          className="grid size-9 shrink-0 cursor-pointer place-items-center rounded-full hover:bg-hover pointer-coarse:size-11"
        >
          <Icon name="x" size="xs" />
        </button>
      )}
      {open && (
        <Dialog title={name} words={words} onClose={() => setOpen(false)} menu>
          {children(() => setOpen(false))}
        </Dialog>
      )}
    </span>
  )
}

/** One source, or a folder with all of its own: written in the field, or found among the folders. */
export function SourceFilter({
  words,
  sources,
  at,
  onPick,
}: {
  words: Words
  sources: Source[]
  at: Narrow
  onPick: (to: Pick<Narrow, 'source' | 'folder'>) => void
}) {
  const [typed, setTyped] = useState('')
  const value = at.source ? sources.find((s) => s.id === at.source)?.name : at.folder
  const folders = useMemo(() => {
    const by = new Map<string, Source[]>()
    const wanted = typed.trim().toLocaleLowerCase()
    for (const s of sources) {
      const has = (text: string) => text.toLocaleLowerCase().includes(wanted)
      if (wanted && !has(s.name) && !has(s.folder)) continue
      by.set(s.folder, [...(by.get(s.folder) ?? []), s])
    }
    return [...by]
  }, [sources, typed])
  if (!sources.length) return null
  return (
    <Filter
      words={words}
      name={words.narrow.source}
      value={value}
      onClear={() => onPick({ source: undefined, folder: undefined })}
    >
      {(close) => {
        const pick = (to: Pick<Narrow, 'source' | 'folder'>) => {
          close()
          setTyped('')
          onPick({ source: undefined, folder: undefined, ...to })
        }
        return (
          <>
            {sources.length > 8 && (
              <input
                type="search"
                aria-label={words.narrow.findSource}
                placeholder={words.narrow.findSource}
                value={typed}
                onChange={(e) => setTyped(e.target.value)}
                className="h-9 w-full shrink-0 rounded-control bg-sunken px-3 text-body text-default placeholder:text-faint max-lg:h-11"
              />
            )}
            <ul className="-mx-2">
              {folders.map(([folder, its]) => (
                <li key={folder} className="mb-1">
                  {folder && (
                    <button
                      type="button"
                      aria-pressed={at.folder === folder}
                      className={`${row} font-medium`}
                      onClick={() => pick({ folder })}
                    >
                      <Icon name="folder" size="sm" className="shrink-0 text-muted" />
                      <span className="min-w-0 flex-1 truncate">{folder}</span>
                      {at.folder === folder && <Icon name="check" size="sm" className="text-accent" />}
                    </button>
                  )}
                  <ul>
                    {its.map((s) => (
                      <li key={s.id}>
                        <button
                          type="button"
                          aria-pressed={at.source === s.id}
                          className={row}
                          onClick={() => pick({ source: s.id })}
                        >
                          <span
                            aria-hidden
                            data-hue={hueOf(s.name)}
                            className="mx-1 size-2 shrink-0 rounded-full bg-hue-solid"
                          />
                          <span className="min-w-0 flex-1 truncate">{s.name}</span>
                          {at.source === s.id && <Icon name="check" size="sm" className="text-accent" />}
                        </button>
                      </li>
                    ))}
                  </ul>
                </li>
              ))}
            </ul>
          </>
        )
      }}
    </Filter>
  )
}

/** One of the person's collections. */
export function CollectionFilter({
  words,
  collections,
  at,
  onPick,
}: {
  words: Words
  collections: string[]
  at?: string
  onPick: (label?: string) => void
}) {
  if (!collections.length) return null
  return (
    <Filter words={words} name={words.narrow.collection} value={at && levels(at)} onClear={() => onPick()}>
      {(close) => (
        <ul className="-mx-2">
          {collections.map((c) => (
            <li key={c}>
              <button
                type="button"
                aria-pressed={at === c}
                className={row}
                onClick={() => {
                  close()
                  onPick(c)
                }}
              >
                <span aria-hidden data-hue={hueOf(c)} className="mx-0.5 size-2 shrink-0 rounded-full bg-hue-solid" />
                <span className="min-w-0 flex-1 truncate">{levels(c)}</span>
                {at === c && <Icon name="check" size="sm" className="text-accent" />}
              </button>
            </li>
          ))}
        </ul>
      )}
    </Filter>
  )
}

/** The name of a month, "March 2026" or "marzo 2026", from 2026-03. */
export function monthName(month: string, lang: string): string {
  return new Date(`${month}-15T12:00:00`).toLocaleDateString(lang, { month: 'long', year: 'numeric' })
}

/** The month a list begins with. */
export function MonthFilter({
  words,
  lang,
  of,
  at,
  oldest = false,
  onPick,
  className,
}: {
  words: Words
  lang: string
  /** The list, whose months are asked for. */
  of: Listed
  at?: string
  /** The list goes on from there to today, and not back. */
  oldest?: boolean
  onPick: (month?: string) => void
  className?: string
}) {
  return (
    <Filter
      words={words}
      name={words.narrow.date}
      value={at && words.narrow[oldest ? 'from' : 'upTo'](monthName(at, lang))}
      onClear={() => onPick()}
      className={className}
    >
      {(close) => (
        <MonthPick
          words={words}
          lang={lang}
          of={of}
          at={at}
          onPick={(month) => {
            close()
            onPick(month)
          }}
        />
      )}
    </Filter>
  )
}

/** The months a list has something of, a year under the other, last first. */
export function MonthPick({
  words,
  lang,
  of,
  at,
  onPick,
}: {
  words: Words
  lang: string
  of: Listed
  at?: string
  onPick: (month: string) => void
}) {
  const [months, setMonths] = useState<Month[]>()
  const [problem, setProblem] = useState('')
  const key = JSON.stringify({ ...of, month: undefined })
  useEffect(() => {
    let over = false
    api.months(JSON.parse(key) as Listed).then(
      (r) => !over && setMonths(r.months),
      () => !over && setProblem(words.offline),
    )
    return () => {
      over = true
    }
  }, [key, words.offline])
  const years = [...new Set(months?.map((m) => m.month.slice(0, 4)))]
  return (
    <div className="flex min-h-24 flex-col gap-3 pb-1">
      <Problem>{problem}</Problem>
      {months?.length === 0 && <p className="text-body text-muted">{words.narrow.noDates}</p>}
      {years.map((year) => (
        <section key={year} aria-label={year}>
          <h3 className="mb-0.5 text-meta text-muted tabular-nums">{year}</h3>
          <div className="-mx-2 grid grid-cols-4 gap-0.5">
            {months!
              .filter((m) => m.month.startsWith(year))
              .toReversed()
              .map(({ month }) => {
                const name = new Date(`${month}-15T12:00:00`)
                  .toLocaleDateString(lang, { month: 'short' })
                  .replace('.', '')
                return (
                  <Button
                    key={month}
                    variant="ghost"
                    size="sm"
                    aria-label={`${name} ${year}`}
                    aria-pressed={at === month}
                    className={`justify-start px-2 font-normal pointer-coarse:min-h-11 ${at === month ? 'bg-accent text-on-accent hover:bg-accent' : 'text-default'}`}
                    // In its place in the year, whichever months have nothing.
                    style={{ gridColumnStart: ((Number(month.slice(5)) - 1) % 4) + 1 }}
                    onClick={() => onPick(month)}
                  >
                    {name}
                  </Button>
                )
              })}
          </div>
        </section>
      ))}
    </div>
  )
}
