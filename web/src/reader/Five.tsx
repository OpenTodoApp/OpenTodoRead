import { useState } from 'react'
import type { Item, Chosen, Signal, Today } from '../api'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon, Logo, type IconName } from '../ui'
import { putOff } from './place'
import { Swipe } from './Swipe'

const signalIcon: Record<Signal['kind'], IconName> = {
  covered: 'newspaper',
  echo: 'library',
  taste: 'heart',
  rule: 'layers',
  recent: 'clock',
  source: 'thumbs-up',
}

/** The five of today as the morning's own small edition (design D, "Il mattino, più avanti", chosen by the
 * maintainer): the date, what came in and how long the five take, how far you are; each article numbered, with why it
 * is here and, open, every signal that chose it with its weight and what a thumb would change; the one that would
 * come next; and once the five are gone through, the end of the day in a few lines. */
export function Five({
  words,
  lang,
  today,
  items,
  rest,
  active,
  leaving = {},
  onOpen,
  onLater,
  onSkip,
  onCorrect,
  onAgain,
  onHow,
  onMore,
  onStop,
  onMenu,
}: {
  words: Words
  lang: string
  today: Today
  /** The articles as the list has them now: a pick missing from them was skipped or put off. */
  items: Item[]
  /** Unread beyond the five. */
  rest: number
  active?: number
  /** Articles folding away after a decision, to the side they went. */
  leaving?: Record<number, 'left' | 'right'>
  onOpen: (item: Item) => void
  onLater: (item: Item) => void
  onSkip: (item: Item) => void
  onCorrect: (item: Item, more: boolean) => void
  onAgain: () => void
  onHow: () => void
  onMore: () => void
  onStop: () => void
  /** On a phone the five are the page's top: the logo beside the date opens the sidebar. */
  onMenu?: () => void
}) {
  const [why, setWhy] = useState<number | null>(null)
  // The words under the five that say how a finger decides, until it has once.
  const [swiped, setSwiped] = useState(() => localStorage.getItem(swipedKey) === '1')
  const swipedOnce = (run: () => void) => () => {
    localStorage.setItem(swipedKey, '1')
    setSwiped(true)
    run()
  }
  const picks = today.picks.map((p) => {
    const now = items.find((i) => i.id === p.id)
    const merged: Chosen = now ? { ...p, ...now, why: p.why, signals: p.signals } : p
    // Skipped or put off, it leaves the page; read, it stays as a line that opens it again.
    const gone = !now || !!p.skipped || putOff(now)
    return { pick: merged, gone, done: gone || now.read }
  })
  const visible = picks.filter((p) => !p.gone)
  const done = picks.filter((p) => p.done)
  const minutes = (list: { pick: Chosen }[]) => list.reduce((n, p) => n + (p.pick.minutes ?? 1), 0)
  const date = new Date(today.pickedAt).toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long' })
  const by = today.by === 'ai' ? words.chosenByAI : today.by === 'agent' ? words.chosenByAgent : words.chosenByRules

  if (picks.length > 0 && done.length === picks.length)
    return (
      <End
        words={words}
        picks={picks.map((p) => p.pick)}
        items={items}
        read={visible.length}
        minutes={minutes(visible)}
        rest={rest}
        onMore={onMore}
        onStop={onStop}
      />
    )

  return (
    <section aria-label={words.yourFive} className="flex flex-col gap-5 px-2 pt-2 pb-6 lg:px-4">
      <header className="flex flex-col gap-3 px-2">
        <div className="flex items-center gap-2">
          {onMenu && (
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon -ms-2 lg:hidden"
              aria-label={words.menu}
              aria-haspopup="dialog"
              onClick={onMenu}
            >
              <Logo size={20} />
            </Button>
          )}
          <p className="text-meta font-medium tracking-wide text-muted uppercase">{date}</p>
        </div>
        <h2 className="font-serif text-[2rem] leading-[1.1] tracking-[-0.015em] text-strong lg:text-[2.5rem]">
          {words.yourFive}
        </h2>
        <p className="max-w-[40rem] text-body text-default">
          {words.fiveLead(today.fresh.articles, today.fresh.sources, minutes(picks), picks.length)}
        </p>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-meta text-muted">
          <span role="img" aria-label={words.fiveDone(done.length, picks.length)} className="flex gap-1">
            {picks.map((p) => (
              <span key={p.pick.id} className={`h-1.5 w-6 rounded-full ${p.done ? 'bg-accent' : 'bg-sunken'}`} />
            ))}
          </span>
          <span aria-hidden="true">{words.fiveDone(done.length, picks.length)}</span>
          <span className="inline-flex items-center gap-1.5">
            <Icon name="sparkles" size="xs" />
            {by}
          </span>
          <span className="ms-auto flex items-center gap-3">
            <Button variant="link" onClick={onAgain}>
              {words.chooseAgain}
            </Button>
            <Button variant="link" onClick={onHow}>
              {words.howIChoose}
            </Button>
          </span>
        </div>
        {today.note && <p className="text-hint text-muted">{today.note}</p>}
      </header>
      <ol className="flex flex-col gap-3">
        {visible.map(({ pick: p, done: read }, i) =>
          read ? (
            <li key={p.id}>
              <button
                type="button"
                onClick={() => onOpen(p)}
                className="flex w-full cursor-pointer items-center gap-3 rounded-card px-4 py-2 text-left text-meta text-muted hover:bg-hover"
              >
                <span className="grid size-6 shrink-0 place-items-center rounded-full bg-success-soft text-on-success-soft">
                  <Icon name="check" size="xs" />
                </span>
                <span className="truncate">{p.title}</span>
              </button>
            </li>
          ) : (
            <li
              key={p.id}
              className={`grid transition-[grid-template-rows,opacity,translate,margin] duration-(--duration-emphasis) ease-calm motion-reduce:transition-none ${
                leaving[p.id]
                  ? `-mb-3 grid-rows-[0fr] opacity-0 ${leaving[p.id] === 'left' ? '-translate-x-8' : 'translate-x-8'}`
                  : 'grid-rows-[1fr]'
              }`}
            >
              <Swipe
                words={words}
                className="min-h-0 rounded-card"
                onLater={swipedOnce(() => onLater(p))}
                onSkip={swipedOnce(() => onSkip(p))}
              >
                <div
                  className={`flex gap-4 rounded-card border bg-surface p-4 lg:p-5 ${active === p.id ? 'border-accent' : 'border-default'}`}
                >
                  <span aria-hidden="true" className="font-serif text-[2rem] leading-none text-faint tabular-nums">
                    {i + 1}
                  </span>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <span className="flex items-center gap-2 text-meta text-muted">
                      <span
                        aria-hidden="true"
                        data-hue={hueOf(p.source)}
                        className="size-2 shrink-0 rounded-full bg-hue-solid"
                      />
                      <span className="truncate text-default">{p.source}</span>
                      {p.minutes ? (
                        <>
                          <span aria-hidden="true">·</span>
                          <span className="shrink-0">{p.minutes} min</span>
                        </>
                      ) : null}
                    </span>
                    <button type="button" onClick={() => onOpen(p)} className="cursor-pointer text-left">
                      <h3 className="text-[1.1875rem] leading-[1.3] font-semibold text-strong hover:underline">
                        {p.title}
                      </h3>
                    </button>
                    {why !== p.id && p.summary && p.summary !== p.title && (
                      <p className="line-clamp-2 text-body text-muted">{p.summary}</p>
                    )}
                    <div className="flex flex-wrap items-center gap-2 pt-1">
                      <span className="inline-flex min-w-0 items-center gap-1.5 rounded-full bg-accent-soft px-2.5 py-0.5 text-meta text-accent">
                        <Icon name="sparkles" size="xs" className="shrink-0" />
                        <span className="truncate">{p.why}</span>
                      </span>
                      <button
                        type="button"
                        aria-expanded={why === p.id}
                        onClick={() => setWhy(why === p.id ? null : p.id)}
                        className="cursor-pointer text-meta text-accent hover:underline"
                      >
                        {words.whyThis}
                      </button>
                      <span className="ms-auto flex items-center gap-0.5">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="ui-btn--icon"
                          aria-label={words.later}
                          title={words.laterSomeday}
                          onClick={() => onLater(p)}
                        >
                          <Icon name="clock" size="sm" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="ui-btn--icon"
                          aria-label={words.skip}
                          title={words.skip}
                          onClick={() => onSkip(p)}
                        >
                          <Icon name="x" size="sm" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className={`ui-btn--icon ${p.said === true ? 'text-accent' : ''}`}
                          aria-label={words.moreLikeThis}
                          aria-pressed={p.said === true}
                          title={words.moreLikeThis}
                          onClick={() => onCorrect(p, true)}
                        >
                          <Icon name="thumbs-up" size="sm" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="ui-btn--icon"
                          aria-label={words.lessLikeThis}
                          aria-pressed={p.said === false}
                          title={words.lessLikeThis}
                          onClick={() => onCorrect(p, false)}
                        >
                          <Icon name="thumbs-down" size="sm" />
                        </Button>
                      </span>
                    </div>
                    {why === p.id && <Why words={words} pick={p} />}
                  </div>
                </div>
              </Swipe>
            </li>
          ),
        )}
        {!swiped && (
          <li className="hidden justify-center pointer-coarse:flex">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-pop px-3 py-1.5 text-hint text-default shadow-2">
              <Icon name="arrow-right" size="xs" />
              {words.swipeHint}
            </span>
          </li>
        )}
        {today.next && (
          <li className="flex items-center gap-4 rounded-card border border-dashed border-default px-4 py-3 text-meta text-muted">
            <span aria-hidden="true" className="font-serif text-[1.5rem] leading-none text-faint">
              {visible.length + 1}
            </span>
            <span className="min-w-0 flex-1">
              {words.nextUp}: <span className="text-default">{today.next.title}</span>
            </span>
          </li>
        )}
      </ol>
    </section>
  )
}

const swipedKey = 'otr.swiped'

/** Every signal that chose an article, as bars with their weight, and what a thumb would change. */
function Why({ words, pick }: { words: Words; pick: Chosen }) {
  const top = Math.max(1, ...pick.signals.map((s) => Math.abs(s.weight)))
  return (
    <div className="mt-1 flex flex-col gap-3 rounded-card bg-sunken p-3">
      {pick.signals.length === 0 ? (
        <p className="text-meta text-muted">{words.noSignals}</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {pick.signals.map((s) => (
            <li key={s.kind} className="flex items-center gap-2 text-meta text-default">
              <Icon name={signalIcon[s.kind]} size="xs" className="shrink-0 text-muted" />
              <span className="min-w-0 flex-1">{s.text}</span>
              <span className="h-1.5 w-20 shrink-0 overflow-hidden rounded-full bg-surface" title={String(s.weight)}>
                <span
                  className={`block h-full rounded-full ${s.weight < 0 ? 'bg-danger' : 'bg-accent'}`}
                  style={{ width: `${(Math.abs(s.weight) / top) * 100}%` }}
                />
              </span>
            </li>
          ))}
        </ul>
      )}
      <p className="text-meta text-muted">
        {words.thumbLess(pick.source)} {words.thumbMore(pick.source)}
      </p>
    </div>
  )
}

/** The end of the day: what was read, in how long, what was kept, what the thumbs taught, what comes next. */
function End({
  words,
  picks,
  items,
  read,
  minutes,
  rest,
  onMore,
  onStop,
}: {
  words: Words
  picks: Chosen[]
  items: Item[]
  /** How many were read, not skipped nor put off. */
  read: number
  minutes: number
  rest: number
  onMore: () => void
  onStop: () => void
}) {
  const kept = picks.filter((p) => (items.find((i) => i.id === p.id) ?? p).kept).length
  const said = picks.filter((p) => p.said !== undefined)
  return (
    <section
      aria-label={words.doneToday}
      className="mx-auto flex w-full max-w-[32rem] flex-col items-center gap-5 px-4 py-10 text-center"
    >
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
    </section>
  )
}
