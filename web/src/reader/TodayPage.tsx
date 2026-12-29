import { useState, type ReactNode } from 'react'
import type { Item, Person } from '../api'
import type { Words } from '../i18n/words'
import { Button, Face, Icon } from '../ui'
import { isEpisode, minutesOf } from './episodes'
import type { Decide } from './ItemRow'
import { Piece } from './Piece'
import { waits } from './state'

/** Today as a page that begins and ends ("La soglia", chosen by the maintainer): what was left halfway in one line, one
 * article large, the others of the five small, and then it is over. What is highlighted comes back in the memory, never
 * here. Nothing is counted and nothing is to be emptied; why these five is one touch away. The first article not opened yet is the
 * large one; the others stay, quieter once read, until the next five.
 * A day that brought few goes on with what waits under To read. */
export function TodayPage({
  words,
  lang,
  me,
  now,
  picks,
  waiting = [],
  halfway,
  more,
  decide,
  onOpen,
  onVersion,
  onListen,
  onCorrect,
  onResume,
  onLetGo,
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
  /** What the person put off or left before its end, on a day that brought few. */
  waiting?: Item[]
  /** What was left before its end. */
  halfway?: Item
  /** Whether there are others to read after these. */
  more: boolean
  decide: (item: Item) => Decide
  /** Opens another article on the news of one of them. */
  onVersion?: (id: number) => void
  onOpen: (item: Item) => void
  /** Hears an article at once; gives nothing for one that cannot be heard. */
  onListen: (item: Item) => (() => void) | undefined
  onCorrect: (item: Item, more: boolean) => void
  onResume: (item: Item) => void
  /** Takes what was left halfway off the page: it starts over the next time. */
  onLetGo: (item: Item) => void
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
  const large = picks.find(waits) ?? waiting.find((p) => !p.read)
  const toRead = waiting.filter((p) => p !== large)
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
      onVersion={onVersion}
      onListen={onListen(it)}
      onCorrect={onCorrect}
    />
  )
  const end = (
    <footer
      className={`flex flex-col items-start gap-4 ${large ? 'mt-16 border-t border-soft pt-14 pb-6' : 'mt-14 pb-2 lg:mt-16'}`}
    >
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
    <div className="page pb-10 lg:pb-16">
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
      {/* Once nothing waits the end comes first, and what was read is under it. */}
      {!large && end}
      {others.length > 0 && (
        <ul
          aria-label={words.othersOfToday}
          className="mt-12 grid gap-x-12 gap-y-8 border-t border-soft pt-10 lg:grid-cols-2"
        >
          {others.map((it) => piece(it))}
        </ul>
      )}
      {toRead.length > 0 && (
        <section className="mt-12 border-t border-soft pt-10">
          <h2 className="part-title">{words.library.tabs.toread}</h2>
          <ul className="mt-6 grid gap-x-12 gap-y-8 lg:grid-cols-2">{toRead.map((it) => piece(it))}</ul>
        </section>
      )}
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
