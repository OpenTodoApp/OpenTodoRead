import { useId } from 'react'
import type { Item, Signal, Source, Today } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { ItemRow } from './ItemRow'
import type { Place } from './place'
import { Bar } from './Reasons'
import { signalIcon } from './reasons'

/** The day around the five ("La giornata accanto", chosen by the maintainer): from how many articles they come and what
 * counted, who is next, and where the others are, each a way in. It fills the article's column until one opens; on a
 * phone, or with one column, it follows the five. */
export function Day({
  words,
  lang,
  today,
  sources,
  now,
  onOpen,
  onCorrect,
  onAgain,
  onHow,
  onPlace,
  after = false,
}: {
  words: Words
  lang: string
  today: Today
  sources: Source[]
  now?: number
  onOpen: (item: Item) => void
  onCorrect: (item: Item, more: boolean) => void
  onAgain: () => void
  onHow: () => void
  onPlace: (p: Place) => void
  /** Under the five, on their edge, rather than in a column of its own. */
  after?: boolean
}) {
  const counted = whatCounted(today)
  const others = stillToRead(today, sources)
  // Drawn twice, beside the five and after them, with one of the two in view.
  const id = useId()
  // On a phone each part is a card on the ground, as in OpenTodo's phone app; the lists are groups of rows (phone-look).
  const heading = 'text-body font-semibold text-strong'
  const label = `${heading} max-lg:text-meta max-lg:font-medium max-lg:text-muted max-lg:px-4`
  return (
    <div
      className={`flex flex-col gap-8 py-6 max-lg:gap-6 max-lg:px-0 max-lg:py-2 ${after ? 'px-3' : 'mx-auto max-w-[36rem] px-5 lg:px-8'}`}
    >
      <section
        aria-labelledby={`${id}a`}
        className="flex flex-col gap-3 max-lg:mx-3 max-lg:rounded-phone-card max-lg:bg-surface max-lg:p-4"
      >
        <div className="flex items-center">
          <h2 id={`${id}a`} className={`flex-1 ${heading}`}>
            {words.howIChose}
          </h2>
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon"
            aria-label={words.chooseAgain}
            title={words.chooseAgain}
            onClick={onAgain}
          >
            <Icon name="rotate-ccw" size="sm" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon -me-2"
            aria-label={words.changeWhatCounts}
            title={words.changeWhatCounts}
            onClick={onHow}
          >
            <Icon name="settings" size="sm" />
          </Button>
        </div>
        {today.fresh.articles > 0 ? (
          <p className="flex flex-wrap items-baseline gap-x-2 text-meta text-muted">
            <span className="text-h1 text-strong tabular-nums">{today.fresh.articles}</span>
            {words.arrived(today.fresh.articles, today.fresh.sources)}
            <Icon name="arrow-right" size="sm" className="mx-1 self-center" />
            <span className="text-h1 text-accent tabular-nums">{today.picks.length}</span>
            {words.forYou}
          </p>
        ) : (
          <p className="text-meta text-muted">{words.nothingArrived}</p>
        )}
        {today.by === 'rules' ? (
          <ul className="flex flex-col gap-2.5">
            {(counted.length > 1 ? counted : []).map((c) => (
              <li key={c.kind} className="flex items-center gap-3 text-meta text-default">
                <Icon name={signalIcon[c.kind]} size="sm" className="shrink-0 text-muted" />
                <span className="min-w-0 flex-1 truncate">{words.signalName[c.kind]}</span>
                <Bar share={c.share} wide />
              </li>
            ))}
          </ul>
        ) : (
          <p className="flex items-center gap-2 text-meta text-default">
            <Icon name="sparkles" size="sm" className="shrink-0 text-muted" />
            {today.by === 'ai' ? words.chosenByAI : words.chosenByAgent}
          </p>
        )}
        {today.note && <p className="text-meta text-muted">{today.note}</p>}
      </section>
      {today.upcoming.length > 0 && (
        <section aria-labelledby={`${id}b`} className="flex flex-col gap-1 max-lg:gap-1.5">
          <h2 id={`${id}b`} className={label}>
            {words.upcoming}
          </h2>
          <ul className="phone-group lg:-mx-3">
            {today.upcoming.map((it) => (
              <ItemRow
                key={it.id}
                item={it}
                words={words}
                lang={lang}
                now={now}
                onOpen={onOpen}
                onCorrect={onCorrect}
              />
            ))}
          </ul>
        </section>
      )}
      {others.length > 0 && (
        <section aria-labelledby={`${id}c`} className="flex flex-col gap-1 max-lg:gap-1.5">
          <h2 id={`${id}c`} className={label}>
            {words.stillToRead}
          </h2>
          <ul className="phone-group lg:-mx-3">
            {others.map((o) => (
              <li key={o.name}>
                <button
                  type="button"
                  onClick={() => onPlace(o.place)}
                  className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-left text-body text-default hover:bg-selected-row max-lg:rounded-none max-lg:px-4"
                >
                  <Icon name={o.place.folder ? 'folder' : 'rss'} size="sm" className="shrink-0 text-muted" />
                  <span className="min-w-0 flex-1 truncate">{o.name}</span>
                  <span className="text-meta text-muted tabular-nums">{o.n}</span>
                  <Icon name="chevron-right" size="sm" className="shrink-0 text-muted" />
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}

/** What the signals weighed over all the picks, each as a share of the strongest. */
export function whatCounted(today: Today): { kind: Signal['kind']; share: number }[] {
  const sum = new Map<Signal['kind'], number>()
  for (const p of today.picks)
    for (const s of p.signals) if (s.weight > 0) sum.set(s.kind, (sum.get(s.kind) ?? 0) + s.weight)
  const top = Math.max(...sum.values())
  return [...sum].map(([kind, n]) => ({ kind, share: n / top })).sort((a, b) => b.share - a.share)
}

/** Where the unread articles beyond the picks are: by folder, and by source for those in none, the fullest first. */
export function stillToRead(today: Today, sources: Source[], most = 6): { name: string; n: number; place: Place }[] {
  const chosen = new Map<string, number>()
  for (const p of today.picks) if (!p.read) chosen.set(p.sourceId, (chosen.get(p.sourceId) ?? 0) + 1)
  const all = new Map<string, { name: string; n: number; place: Place }>()
  for (const s of sources) {
    const key = s.folder ? `f ${s.folder}` : `s ${s.id}`
    const row = all.get(key) ?? {
      name: s.folder || s.name,
      n: 0,
      place: s.folder ? { show: 'unread', folder: s.folder } : { show: 'unread', source: s.id },
    }
    row.n += Math.max(0, s.unread - (chosen.get(s.id) ?? 0))
    all.set(key, row)
  }
  return [...all.values()]
    .filter((r) => r.n > 0)
    .sort((a, b) => b.n - a.n)
    .slice(0, most)
}
