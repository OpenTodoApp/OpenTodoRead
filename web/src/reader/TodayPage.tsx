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
  onGoBackOver,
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
  /** The highlights of the day, of which the first is shown. */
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
  /** Goes back over a few highlights, one at a time. */
  onGoBackOver: () => void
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
    <footer className="mt-16 flex flex-col items-start gap-4 border-t border-soft pt-14 pb-6">
      <h2 className="font-serif text-[1.75rem] leading-tight text-strong lg:text-[2rem]">{words.thatsAll}</h2>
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
          <h1 className="mt-1 font-serif text-[1.5rem] leading-[1.2] tracking-[-0.01em] text-strong lg:text-[1.75rem]">
            {words.greeting(at.getHours(), me.name.trim().split(/\s+/)[0] ?? '')}
          </h1>
        </div>
        {halfway && <Resume words={words} item={halfway} onGo={onResume} onLetGo={onLetGo} />}
      </header>
      {large && <ul className="mt-8 lg:mt-10">{piece(large, true)}</ul>}
      {others.length > 0 && (
        <ul
          aria-label={words.othersOfToday}
          className="mt-12 grid gap-x-12 gap-y-8 border-t border-soft pt-10 lg:grid-cols-2"
        >
          {others.map((it) => piece(it))}
        </ul>
      )}
      {marks.length > 0 && (
        <GivenBack
          words={words}
          lang={lang}
          marks={marks}
          now={at}
          onOpenKept={onOpenKept}
          onGoBackOver={onGoBackOver}
        />
      )}
      {children && <div className="mt-12 empty:hidden">{children}</div>}
      {end}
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
    <div className="-mx-2 flex min-w-0 items-center rounded-full lg:max-w-[26rem]">
      <button
        type="button"
        onClick={() => onGo(item)}
        className="flex min-h-11 min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-full px-2 text-left text-body text-default hover:bg-hover"
      >
        <Icon name={sound ? 'play' : 'book-open'} size="sm" className="shrink-0 text-accent" />
        <span className="shrink-0 text-accent">{words.pickUp}</span>
        <span className="min-w-0 truncate">{item.title}</span>
        {!!left && <span className="shrink-0 text-meta text-muted">{words.minutesLeft(left)}</span>}
      </button>
      <Button
        variant="ghost"
        size="sm"
        className="ui-btn--icon rounded-full max-lg:size-11"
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
  onGoBackOver,
}: {
  words: Words
  lang: string
  marks: Mark[]
  now: Date
  onOpenKept: (id: number) => void
  onGoBackOver: () => void
}) {
  const mark = marks[0]
  return (
    <section aria-label={words.fromYourMemory} className="mt-14 border-t border-soft pt-12">
      <figure className="flex flex-col gap-5">
        <blockquote
          aria-live="polite"
          className="max-w-[34ch] font-serif text-[1.5rem] leading-[1.35] text-strong lg:text-[1.875rem]"
        >
          <span className="box-decoration-clone rounded-chip bg-highlight px-1 text-on-highlight">{mark.quote}</span>
        </blockquote>
        {mark.note && (
          <p className="max-w-[52ch] border-s-2 border-highlight ps-3 font-serif text-[1.0625rem] leading-[1.6] text-default">
            {mark.note}
          </p>
        )}
        <figcaption className="text-body text-muted">
          {since(mark.createdAt, now, words, lang)}{' '}
          <button
            type="button"
            onClick={() => onOpenKept(mark.keptId)}
            className="cursor-pointer text-left text-default underline decoration-(--ot-line-strong) underline-offset-4 hover:text-strong max-lg:py-2.5"
          >
            {mark.title}
          </button>
        </figcaption>
        <Button variant="ghost" className="-ms-3 self-start max-lg:min-h-11" onClick={onGoBackOver}>
          {words.goBackOver} <Icon name="chevron-right" />
        </Button>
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
