import { useEffect, useState } from 'react'
import { api, type Category, type Kept, type LabelCount, type Mark } from '../api'
import type { Words } from '../i18n/words'
import { isAsked } from '../memory/Asked'
import { GoBackOver } from '../memory/GoBackOver'
import { Button, Icon, Problem } from '../ui'
import { Nothing } from './LibraryPage'
import { KeptLine } from './LibraryRow'

/** How many of the things kept last show before all of them are asked for. */
const few = 12

type Holds = { categories: Category[]; unplaced: boolean; kept: Kept[] }

/** What is kept, read again each time it is come back to: it may have changed on the way. */
export function KeptPane({
  words,
  lang,
  labels,
  away,
  onOut,
  ...go
}: Go & {
  words: Words
  lang: string
  labels: LabelCount[]
  /** An article is open over it. */
  away: boolean
  onOut: (e: unknown) => string
}) {
  const [holds, setHolds] = useState<Holds>()
  const [marks, setMarks] = useState<Mark[]>([])
  const [sitting, setSitting] = useState(false)
  const [problem, setProblem] = useState('')
  // Read again after a change in it.
  const [turn, setTurn] = useState(0)
  useEffect(() => {
    if (away) return
    let gone = false
    Promise.all([api.categories(), api.memory()]).then(
      ([c, m]) => {
        if (gone) return
        setProblem('')
        setHolds({
          categories: c.categories,
          unplaced: c.unplaced > 0,
          kept: m.kept.slice(0, few),
        })
      },
      (e) => gone || setProblem(onOut(e)),
    )
    return () => {
      gone = true
    }
  }, [away, onOut, turn])
  useEffect(() => {
    if (away || sitting) return
    api.givenBack(6).then(
      (r) => setMarks((r.marks ?? []).filter((m) => !isAsked(m)).slice(0, 3)),
      () => {}, // the rest is whole without them
    )
  }, [away, sitting])
  return (
    <>
      <Problem>{problem}</Problem>
      {holds && (
        <KeptFront
          words={words}
          lang={lang}
          marks={marks}
          labels={labels}
          {...holds}
          {...go}
          onGoBackOver={() => setSitting(true)}
          onChanged={() => setTurn((n) => n + 1)}
        />
      )}
      {sitting && (
        <GoBackOver
          words={words}
          category=""
          onRead={(id) => {
            setSitting(false)
            go.onOpenKept(id)
          }}
          onClose={() => setSitting(false)}
        />
      )}
    </>
  )
}

/** Where what is kept leads. */
type Go = {
  onOpenKept: (id: number) => void
  /** Opens the list of a category, '-' for what has none, '' for everything. */
  onShelf: (path: string) => void
  onCollection: (label: string) => void
  onGalaxy: () => void
  demo?: boolean
}

/** The part of the library with what is kept: its categories and the collections by name, a few highlights given back,
 * and what was kept last. */
export function KeptFront({
  words,
  lang,
  now,
  categories,
  labels,
  marks,
  kept,
  unplaced,
  onOpenKept,
  onShelf,
  onCollection,
  onGoBackOver,
  onGalaxy,
  demo,
  onChanged,
}: Go &
  Holds & {
    words: Words
    lang: string
    now?: number
    labels: LabelCount[]
    marks: Mark[]
    /** Goes back over a few highlights, one at a time. */
    onGoBackOver: () => void
    /** Something kept changed, or was taken out. */
    onChanged: () => void
  }) {
  const w = words.library
  const tops = categories.filter((c) => !c.path.includes('/'))
  const shelf = (key: string, icon: 'library' | 'layers', name: string, run: () => void) => (
    <li key={key} className="min-w-0 max-lg:shrink-0">
      <button
        type="button"
        onClick={run}
        className="flex min-h-9 max-w-full cursor-pointer items-center gap-1.5 rounded-control text-start text-body text-default hover:text-strong hover:underline pointer-coarse:min-h-11"
      >
        <Icon name={icon} size="xs" className="shrink-0 text-muted" />
        <span className="truncate">{name}</span>
      </button>
    </li>
  )
  return (
    <>
      {tops.length + labels.length > 0 && (
        <ul
          aria-label={w.shelves}
          className="mt-4 flex flex-wrap gap-x-5 max-lg:-mx-5 max-lg:flex-nowrap max-lg:scroll-px-5 max-lg:overflow-x-auto max-lg:px-5 max-lg:[scrollbar-width:none]"
        >
          {tops.map((c) => shelf(`c ${c.path}`, 'library', c.path, () => onShelf(c.path)))}
          {labels.map((l) => shelf(`l ${l.label}`, 'layers', l.label, () => onCollection(l.label)))}
        </ul>
      )}
      {kept.length === 0 && <Nothing title={words.nothingKept}>{words.nothingKeptBody}</Nothing>}
      {marks.length > 0 && (
        <section aria-label={words.fromYourMemory} className="mt-10">
          <div className={`grid gap-8 ${marks.length > 1 ? 'lg:grid-cols-3 lg:gap-6' : ''}`}>
            {marks.map((m, i) => (
              <figure
                key={m.id}
                className={`relative flex min-w-0 flex-col gap-2 border-s-2 border-accent ps-4 ${i > 0 ? 'max-lg:hidden' : ''}`}
              >
                <blockquote className="line-clamp-6 font-serif text-[1.125rem] leading-[1.45] text-strong">
                  {m.quote}
                </blockquote>
                <figcaption className="text-meta text-muted">
                  <button
                    type="button"
                    onClick={() => onOpenKept(m.keptId)}
                    className="block max-w-full cursor-pointer truncate text-start outline-none after:absolute after:inset-0 after:rounded-chip hover:text-strong focus-visible:after:outline-2 focus-visible:after:outline-offset-4 focus-visible:after:outline-focus"
                  >
                    {m.title}
                  </button>
                </figcaption>
              </figure>
            ))}
          </div>
          <Button variant="ghost" className="mt-4 -ms-3 max-lg:min-h-11" onClick={onGoBackOver}>
            {words.goBackOver} <Icon name="chevron-right" size="sm" />
          </Button>
        </section>
      )}
      {kept.length > 0 && (
        <>
          <section className="mt-8">
            <h2 className="text-meta font-semibold text-muted">{w.keptLast}</h2>
            <ul className="mt-1">
              {kept.map((k) => (
                <KeptLine
                  key={k.id}
                  kept={k}
                  words={words}
                  lang={lang}
                  now={now}
                  demo={demo}
                  onOpen={onOpenKept}
                  onChanged={onChanged}
                />
              ))}
            </ul>
          </section>
          <nav aria-label={words.exploreWays} className="mt-6 flex flex-wrap gap-2">
            <Button className="max-lg:min-h-11" onClick={() => onShelf('')}>
              <Icon name="library" /> {words.memoryAll}
            </Button>
            {unplaced && tops.length > 0 && (
              <Button className="max-lg:min-h-11" onClick={() => onShelf('-')}>
                <Icon name="inbox" /> {words.unplaced}
              </Button>
            )}
            <Button className="max-lg:min-h-11" onClick={onGalaxy}>
              <Icon name="orbit" /> {words.galaxy.title}
            </Button>
          </nav>
        </>
      )}
    </>
  )
}
