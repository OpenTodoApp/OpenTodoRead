import { useState, type ReactNode } from 'react'
import type { Item, Person } from '../api'
import type { Words } from '../i18n/words'
import { Button, Face, Icon } from '../ui'
import { LibraryRow } from '../library/LibraryRow'
import { isEpisode, minutesOf } from './episodes'
import type { Decide } from './ItemRow'
import { Piece } from './Piece'
import { waits } from './state'

/** The buttons that go on from here. */
const act = 'rounded-full px-4 max-lg:min-h-11'

/** Today as a page that begins and ends ("La soglia", chosen by the maintainer): what was left halfway in one line, one
 * article large, the others of the five small, and then it is over. What is highlighted comes back in the memory, never
 * here. Nothing is counted and nothing is to be emptied; why these five is one touch away. The first article not opened yet is the
 * large one; what was read goes under the end, until the next five;
 * once all of it is read the end is the title of the page, with what comes next under it.
 * After days away it welcomes the person back, with five from all of them, and offers to skip the rest at its end.
 * A day that brought few goes on with what waits under To read. */
export function TodayPage({
  words,
  lang,
  me,
  now,
  picks,
  waiting = [],
  halfway,
  away,
  more,
  decide,
  onOpen,
  onVersion,
  onListen,
  onCorrect,
  onResume,
  onLetGo,
  onMore,
  busy,
  onExplore,
  onSkipRest,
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
  /** The person is back after so many days, and these are from all of them. */
  away?: number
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
  /** Five more are being chosen. */
  busy?: boolean
  onExplore: () => void
  /** Skips what else came in while they were away; absent when there is nothing. */
  onSkipRest?: () => void
  /** Absent when these are not the choice of the day. */
  onWhy?: () => void
  /** With few sources and nothing left, following another is what comes next. */
  onAdd?: () => void
  onMenu: () => void
  /** What Read has to ask, before the end. */
  children?: ReactNode
}) {
  const name = me.name.trim().split(/\s+/)[0] ?? ''
  // The moment the page was opened on.
  const [opened] = useState(() => Date.now())
  const at = new Date(now ?? opened)
  const large = picks.find(waits) ?? waiting.find((p) => !p.read)
  const toRead = waiting.filter((p) => p !== large)
  const others = picks.filter((p) => p !== large && !p.read)
  const done = picks.filter((p) => p !== large && p.read)
  // Once nothing waits the page begins with its end: that is what there is to say today.
  const over = !large && others.length === 0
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
  const why = onWhy && (
    <Button variant="ghost" className="shrink-0 whitespace-nowrap max-lg:min-h-11" onClick={onWhy}>
      {words.whyThese}
    </Button>
  )
  const next = (
    <div className="flex flex-wrap gap-2">
      {more && (
        <Button variant={over ? 'primary' : 'secondary'} className={act} disabled={busy} onClick={onMore}>
          {words.nextFive}
        </Button>
      )}
      <Button className={act} onClick={onExplore}>
        {words.exploreRest}
      </Button>
      {onSkipRest && (
        <Button className={act} onClick={onSkipRest}>
          {words.skipRest}
        </Button>
      )}
      {!more && over && onAdd && (
        <Button className={act} onClick={onAdd}>
          {words.addSource}
        </Button>
      )}
      {done.length === 0 && why}
    </div>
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
          <h1
            className={`mt-1 ${over ? 'page-title' : 'font-serif text-[1.5rem] leading-[1.2] tracking-[-0.01em] text-strong lg:text-[1.75rem]'}`}
          >
            {over ? words.thatsAll : away ? words.welcomeBack(name) : words.greeting(at.getHours(), name)}
          </h1>
          {!!away && !over && <p className="mt-1 text-body text-muted">{words.ofDaysAway(away)}</p>}
        </div>
        {halfway && <Resume words={words} item={halfway} onGo={onResume} onLetGo={onLetGo} />}
      </header>
      {large && <ul className="mt-8 lg:mt-10">{piece(large, true)}</ul>}
      {over && <div className="mt-6">{next}</div>}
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
      {!over && (
        <footer className="mt-16 flex flex-col items-start gap-5 border-t border-soft pt-14 pb-6">
          <h2 className="font-serif text-[1.75rem] leading-tight text-strong lg:text-[2rem]">{words.thatsAll}</h2>
          {next}
        </footer>
      )}
      {/* What was read is under the end, in the library's rows, with the way to why it was chosen. */}
      {done.length > 0 && (
        <section className="mt-14">
          <div className="-me-3 flex min-h-9 items-center justify-between gap-3">
            <h2 className="text-meta font-semibold text-muted">{words.readToday}</h2>
            {why}
          </div>
          <ul aria-label={words.readToday} className="mt-1">
            {done.map((it) => (
              <LibraryRow
                key={it.id}
                item={it}
                words={words}
                lang={lang}
                now={now}
                dated={false}
                selected={decide(it).selected}
                decide={decide(it)}
                onOpen={onOpen}
              />
            ))}
          </ul>
        </section>
      )}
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
