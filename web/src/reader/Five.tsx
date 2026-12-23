import { useState, type ReactNode } from 'react'
import type { Item, Chosen, Today } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { ItemRow, type Decide } from './ItemRow'
import { minutesOf } from './episodes'
import { putOff } from './place'

/** The five of today: how far you are and how long is left, then their cards, the same as in every list. The day they
 * come from is beside them (Day), or after them where there is one column; once the five are gone through, the end of
 * the day in a few lines. */
export function Five({
  words,
  lang,
  today,
  items,
  rest,
  active,
  now,
  decide,
  onOpen,
  onCorrect,
  onMore,
  onStop,
  onAdd,
  onMenu,
  children,
}: {
  words: Words
  lang: string
  today: Today
  /** The articles as the list has them now: a pick missing from them was skipped or put off. */
  items: Item[]
  /** Unread beyond the five. */
  rest: number
  active?: number
  now?: number
  decide: (item: Item) => Decide
  onOpen: (item: Item) => void
  onCorrect: (item: Item, more: boolean) => void
  onMore: () => void
  onStop: () => void
  /** With few sources and nothing left, following another is what comes next. */
  onAdd?: () => void
  /** On a phone the five are the page's top: the logo beside the title opens the sidebar. */
  onMenu?: () => void
  /** What follows the five where nothing is beside them. */
  children?: ReactNode
}) {
  // The words under the five that say how a finger decides, until it has once.
  const [swiped, setSwiped] = useState(() => localStorage.getItem(swipedKey) === '1')
  // The day the page was opened on, for the line under the title on a phone.
  const [opened] = useState(() => Date.now())
  const picks = today.picks.map((p) => {
    const now = items.find((i) => i.id === p.id)
    const merged: Chosen = now ? { ...p, ...now, why: p.why, reason: p.reason, signals: p.signals } : p
    // Skipped or put off, it leaves the page; read, it stays, quieter, and opens again.
    const gone = !now || !!p.skipped || putOff(now)
    return { pick: merged, gone, done: gone || now.read }
  })
  const visible = picks.filter((p) => !p.gone)
  const done = picks.filter((p) => p.done)
  const minutes = (list: { pick: Chosen }[]) => list.reduce((n, p) => n + (minutesOf(p.pick) ?? 1), 0)

  // On a computer the list's own header says it. On a phone, as every screen of OpenTodo's phone app: the bar with the
  // menu and the help, then the title large and the day under it (phone-look).
  const title = (
    <div className="lg:hidden">
      <div className="-mx-2 flex h-11 items-center justify-between">
        {onMenu ? (
          <Button
            variant="ghost"
            className="ui-btn--icon size-11"
            aria-label={words.menu}
            aria-haspopup="dialog"
            onClick={onMenu}
          >
            <Icon name="menu" />
          </Button>
        ) : (
          <span />
        )}
        <HelpLink words={words} page="five" topic={words.yourFive} />
      </div>
      <h1 className="mt-1 text-display text-strong">{words.yourPicks(picks.length)}</h1>
      <p className="text-prose text-muted first-letter:uppercase">
        {new Date(now ?? opened).toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long' })}
      </p>
    </div>
  )

  if (picks.length > 0 && done.length === picks.length)
    return (
      <End
        title={title}
        words={words}
        picks={picks.map((p) => p.pick)}
        items={items}
        read={visible.length}
        minutes={minutes(visible)}
        rest={rest}
        onMore={onMore}
        onStop={onStop}
        onAdd={onAdd}
      />
    )

  /** A finger that decided knows how: the hint goes. */
  function deciding(item: Item): Decide {
    const d = decide(item)
    const learned = () => {
      localStorage.setItem(swipedKey, '1')
      setSwiped(true)
    }
    return {
      ...d,
      onLater: (it, until) => {
        learned()
        d.onLater(it, until)
      },
      onSkip: (it) => {
        learned()
        d.onSkip(it)
      },
    }
  }

  return (
    <section aria-label={words.yourFive} className="pb-4 lg:px-1 lg:pe-0">
      <header className="flex flex-col gap-1.5 px-4 pb-2 max-lg:px-5 max-lg:pb-3 max-lg:pt-[env(safe-area-inset-top)] lg:px-3">
        {title}
        <p className="flex items-center gap-2 text-meta text-muted">
          <span role="img" aria-label={words.fiveDone(done.length, picks.length)} className="flex gap-1">
            {picks.map((p) => (
              <span
                key={p.pick.id}
                className={`h-1 w-4 rounded-full ${p.done ? 'bg-accent' : 'bg-stat-track max-lg:bg-(--ot-line-strong)'}`}
              />
            ))}
          </span>
          {words.minutesLeft(minutes(picks.filter((p) => !p.done)))}
        </p>
      </header>
      <ol className="phone-group">
        {visible.map(({ pick }) => (
          <ItemRow
            key={pick.id}
            item={pick}
            words={words}
            lang={lang}
            now={now}
            active={active === pick.id}
            onOpen={onOpen}
            onCorrect={onCorrect}
            decide={deciding(pick)}
          />
        ))}
      </ol>
      {!swiped && (
        <p className="hidden justify-center pt-3 pointer-coarse:flex">
          <span className="inline-flex items-center gap-1.5 rounded-full bg-pop px-3 py-1.5 text-hint text-default shadow-2 max-lg:bg-transparent max-lg:text-muted max-lg:shadow-none">
            <Icon name="arrow-right" size="xs" />
            {words.swipeHint}
          </span>
        </p>
      )}
      {children}
    </section>
  )
}

const swipedKey = 'otr.swiped'

/** The end of the day: what was read, in how long, what was kept, what the thumbs taught, what comes next. */
function End({
  title,
  words,
  picks,
  items,
  read,
  minutes,
  rest,
  onMore,
  onStop,
  onAdd,
}: {
  title: ReactNode
  words: Words
  picks: Chosen[]
  items: Item[]
  /** How many were read, not skipped nor put off. */
  read: number
  minutes: number
  rest: number
  onMore: () => void
  onStop: () => void
  onAdd?: () => void
}) {
  const kept = picks.filter((p) => (items.find((i) => i.id === p.id) ?? p).kept).length
  const said = picks.filter((p) => p.said !== undefined)
  return (
    <section aria-label={words.doneToday}>
      <div className="px-5 pt-[env(safe-area-inset-top)]">{title}</div>
      <div className="mx-auto flex w-full max-w-[32rem] flex-col items-center gap-5 px-4 py-10 text-center">
        <span className="grid size-14 place-items-center rounded-full bg-success-soft text-on-success-soft">
          <Icon name="check" />
        </span>
        <h2 className="font-serif text-[1.875rem] leading-tight text-strong">{words.doneToday}</h2>
        {/* Everything skipped or marked read at once: three zeros would say nothing. */}
        {read + kept > 0 && (
          <dl className="grid w-full grid-cols-3 gap-2">
            {[
              [read, words.statRead],
              [minutes, words.statMinutes],
              [kept, words.statKept],
            ].map(([v, k]) => (
              <div key={k} className="flex flex-col-reverse rounded-card bg-surface p-3">
                <dt className="text-meta text-muted">{k}</dt>
                <dd className="text-h1 text-strong tabular-nums">{v}</dd>
              </div>
            ))}
          </dl>
        )}
        <div className="flex w-full flex-col gap-2 rounded-card border border-default bg-surface p-4 text-left text-meta text-default">
          {said.map((p) => (
            <p key={p.id} className="flex items-start gap-2">
              <Icon name={p.said ? 'thumbs-up' : 'thumbs-down'} size="sm" className="mt-0.5 shrink-0 text-muted" />
              {p.said ? words.learnedMore(p.source) : words.learnedLess(p.source)}
            </p>
          ))}
          <p className="flex items-start gap-2">
            <Icon name="clock" size="sm" className="mt-0.5 shrink-0 text-muted" />
            {rest > 0 ? words.nextTomorrow(rest) : words.nothingLeftTomorrow}
          </p>
        </div>
        {rest > 0 && (
          <div className="flex gap-2">
            <Button onClick={onStop}>{words.enough}</Button>
            <Button variant="primary" onClick={onMore}>
              {words.nextFive}
            </Button>
          </div>
        )}
        {rest === 0 && onAdd && (
          <Button variant="primary" onClick={onAdd}>
            {words.addSource}
          </Button>
        )}
      </div>
    </section>
  )
}
