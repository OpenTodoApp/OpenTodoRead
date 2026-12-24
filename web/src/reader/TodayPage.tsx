import { useState, type ReactNode } from 'react'
import type { Item, Mark, Person } from '../api'
import type { Words } from '../i18n/words'
import { Button, Face, Icon } from '../ui'
import { isEpisode, minutesOf } from './episodes'
import type { Decide } from './ItemRow'
import { Piece } from './Piece'

/** Today as a page that begins and ends ("La soglia", chosen by the maintainer): what was left halfway in one line, one
 * article large, the others of the five small, one highlight given back from the memory, and then it is over. Nothing
 * is counted and nothing is to be emptied; why these five is one touch away. The first article still to read is the
 * large one; those read stay, quieter, until the next five. */
export function TodayPage({
  words,
  lang,
  me,
  now,
  picks,
  halfway,
  marks,
  more,
  decide,
  onOpen,
  onListen,
  onCorrect,
  onResume,
  onLetGo,
  onOpenKept,
  onMore,
  onExplore,
  onWhy,
  onAdd,
  onMenu,
  children,
}: {
  words: Words
  lang: string
  me: Person
  now?: number
  /** The articles in view, without those skipped or put off. */
  picks: Item[]
  /** What was left before its end. */
  halfway?: Item
  /** The highlights of the day, one shown at a time. */
  marks: Mark[]
  /** Whether there are others to read after these. */
  more: boolean
  decide: (item: Item) => Decide
  onOpen: (item: Item) => void
  /** Hears an article at once; gives nothing for one that cannot be heard. */
  onListen: (item: Item) => (() => void) | undefined
  onCorrect: (item: Item, more: boolean) => void
  onResume: (item: Item) => void
  /** Takes what was left halfway off the page: it starts over the next time. */
  onLetGo: (item: Item) => void
  onOpenKept: (id: number) => void
  onMore: () => void
  onExplore: () => void
  /** Absent when these are not the choice of the day. */
  onWhy?: () => void
  /** With few sources and nothing left, following another is what comes next. */
  onAdd?: () => void
  onMenu: () => void
  /** What Read has to ask, before the end. */
  children?: ReactNode
}) {
  // The moment the page was opened on.
  const [opened] = useState(() => Date.now())
  const at = new Date(now ?? opened)
  const large = picks.find((p) => !p.read)
  const others = picks.filter((p) => p !== large)
  const piece = (it: Item, big = false) => (
    <Piece
      key={it.id}
      large={big}
      item={it}
      words={words}
      lang={lang}
      decide={decide(it)}
      onOpen={onOpen}
      onListen={onListen(it)}
      onCorrect={onCorrect}
    />
  )
  const end = (
    <footer
      className={`flex flex-col items-start gap-3 lg:flex-row lg:items-center lg:justify-between ${large ? 'mt-16 border-t border-soft pt-10' : 'mt-10'}`}
    >
      <h2 className="font-serif text-[1.375rem] leading-tight text-strong">{words.thatsAll}</h2>
      <div className="-ms-3 flex flex-wrap gap-1">
        {more && (
          <Button variant="ghost" className="max-lg:min-h-11" onClick={onMore}>
            {words.nextFive}
          </Button>
        )}
        <Button variant="ghost" className="max-lg:min-h-11" onClick={onExplore}>
          {words.exploreRest}
        </Button>
        {onWhy && (
          <Button variant="ghost" className="max-lg:min-h-11" onClick={onWhy}>
            {words.whyThese}
          </Button>
        )}
        {!more && !large && onAdd && (
          <Button variant="ghost" className="max-lg:min-h-11" onClick={onAdd}>
            {words.addSource}
          </Button>
        )}
      </div>
    </footer>
  )

  return (
    <div className="mx-auto w-full max-w-[62rem] px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] pb-10 lg:px-12 lg:pt-14 lg:pb-16">
      <header className="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
        <div className="relative min-w-0">
          <button
            type="button"
            aria-label={words.menu}
            aria-haspopup="dialog"
            onClick={onMenu}
            className="absolute -end-2 -top-2 grid size-11 cursor-pointer place-items-center rounded-full lg:hidden"
          >
            <Face of={me} />
          </button>
          <p className="text-body text-muted first-letter:uppercase">
            {at.toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long' })}
          </p>
          <h1 className="mt-1 font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.75rem]">
            {words.greeting(at.getHours(), me.name.trim().split(/\s+/)[0] ?? '')}
          </h1>
        </div>
        {halfway && <Resume words={words} item={halfway} onGo={onResume} onLetGo={onLetGo} />}
      </header>
      {large ? <ul className="mt-10 lg:mt-12">{piece(large, true)}</ul> : end}
      {others.length > 0 && (
        <ul
          aria-label={words.othersOfToday}
          className="mt-12 grid gap-x-12 gap-y-8 border-t border-soft pt-10 lg:grid-cols-2"
        >
          {others.map((it) => piece(it))}
        </ul>
      )}
      {marks.length > 0 && <GivenBack words={words} lang={lang} marks={marks} now={at} onOpenKept={onOpenKept} />}
      {children && <div className="mt-12 empty:hidden">{children}</div>}
      {large && end}
    </div>
  )
}

/** What was left before its end, one thing in one line. */
function Resume({
  words,
  item,
  onGo,
  onLetGo,
}: {
  words: Words
  item: Item
  onGo: (item: Item) => void
  onLetGo: (item: Item) => void
}) {
  const sound = isEpisode(item)
  const left = sound && minutesOf(item)
  return (
    <div className="flex min-w-0 items-center rounded-full border border-default bg-surface pe-1.5 lg:max-w-[26rem]">
      <button
        type="button"
        aria-label={words.goOnWith(item.title)}
        onClick={() => onGo(item)}
        className="flex min-h-12 min-w-0 flex-1 cursor-pointer items-center gap-3 rounded-full py-1.5 ps-1.5 text-left hover:bg-hover"
      >
        <span className="grid size-9 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
          <Icon name={sound ? 'play' : 'book-open'} size="sm" />
        </span>
        <span className="min-w-0 flex-1 truncate text-body text-strong">{item.title}</span>
        <span className="max-w-32 shrink-0 truncate text-meta text-muted">
          {left ? words.minutesLeft(left) : item.source}
        </span>
      </button>
      <Button
        variant="ghost"
        size="sm"
        className="ui-btn--icon ms-1 rounded-full max-lg:size-11"
        aria-label={words.letGo}
        onClick={() => onLetGo(item)}
      >
        <Icon name="x" size="sm" />
      </Button>
    </div>
  )
}

/** Something the person highlighted once, given back. */
function GivenBack({
  words,
  lang,
  marks,
  now,
  onOpenKept,
}: {
  words: Words
  lang: string
  marks: Mark[]
  now: Date
  onOpenKept: (id: number) => void
}) {
  const [at, setAt] = useState(0)
  const mark = marks[at % marks.length]
  return (
    <section aria-label={words.fromYourMemory} className="mt-14 border-t border-soft pt-12">
      <figure className="flex flex-col gap-5">
        <blockquote
          aria-live="polite"
          className="max-w-[34ch] font-serif text-[1.5rem] leading-[1.35] text-strong lg:text-[1.875rem]"
        >
          <span className="box-decoration-clone rounded-chip bg-highlight px-1 text-on-highlight">{mark.quote}</span>
        </blockquote>
        {mark.note && <p className="max-w-[52ch] text-body text-default">{mark.note}</p>}
        <figcaption className="text-body text-muted">
          {since(mark.createdAt, now, words, lang)} <span className="text-default">{mark.title}</span>
        </figcaption>
        <div className="-ms-3 flex gap-1">
          <Button variant="ghost" className="max-lg:min-h-11" onClick={() => onOpenKept(mark.keptId)}>
            <Icon name="book-open" /> {words.readAgain}
          </Button>
          {marks.length > 1 && (
            <Button variant="ghost" className="max-lg:min-h-11" onClick={() => setAt(at + 1)}>
              <Icon name="rotate-cw" /> {words.anotherOne}
            </Button>
          )}
        </div>
      </figure>
    </section>
  )
}

/** When it was highlighted, as one says it: by its month, with the year once it is another one. */
function since(iso: string, now: Date, words: Words, lang: string): string {
  const d = new Date(iso)
  if (now.getTime() - d.getTime() < 14 * 86_400_000) return words.highlightedLately
  const year = d.getFullYear() === now.getFullYear() ? undefined : 'numeric'
  return words.highlightedOn(d.toLocaleDateString(lang, { month: 'long', year }))
}
