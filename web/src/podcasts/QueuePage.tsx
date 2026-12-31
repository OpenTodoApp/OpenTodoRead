import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import type { Item } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { usePlayer, useShown } from '../player/usePlayer'
import { useQueue } from '../player/useQueue'
import { Dialog } from '../reader/Dialog'
import { isEpisode, minutesOf } from '../reader/episodes'
import { useHold } from '../reader/useHold'
import { EntryBar } from '../reader/EntryBar'
import { Button, Icon, Switch } from '../ui'
import { Cover } from './Cover'
import { EpisodeSheet, lengthOf, PlayRound, Track, useHears, type Acts } from './EpisodeRow'
import { Page } from './PodcastsPage'

/** The minutes of sound one can ask for at once. */
const fits = [15, 30, 60]

/** What is lined up to hear, in its order: a handle moves a row, by pointer, finger or arrow keys. */
export function QueuePage({
  words,
  lang,
  onBack,
  onListen,
  ...acts
}: Acts & { words: Words; lang: string; onBack: () => void }) {
  const { items, known, stops, queue } = useQueue()
  const player = usePlayer()
  const { now, speed } = useShown(player)
  const hears = useHears(onListen)
  const [clearing, setClearing] = useState(false)
  // While one is dragged, the rows are as they will be.
  const [drag, setDrag] = useState<{ id: number; items: Item[] }>()
  const [said, setSaid] = useState('')
  const box = useRef<HTMLUListElement>(null)
  useEffect(() => void queue?.load(), [queue])
  const shown = drag?.items ?? items
  const minutes = Math.ceil(items.reduce((sum, i) => sum + (minutesOf(i) ?? 0), 0) / speed)

  function onGrab(e: PointerEvent<HTMLButtonElement>, id: number) {
    if (e.button !== 0) return
    e.currentTarget.setPointerCapture(e.pointerId)
    setDrag({ id, items })
  }
  function onDrag(e: PointerEvent) {
    if (!drag) return
    const rows = [...(box.current?.children ?? [])]
    const to = rows.findIndex((r) => e.clientY < r.getBoundingClientRect().bottom)
    const at = to < 0 ? rows.length - 1 : to
    const from = drag.items.findIndex((i) => i.id === drag.id)
    if (at === from) return
    // Past the middle of a taller row, or two rows would change places at every move.
    const over = rows[at].getBoundingClientRect()
    const own = rows[from].getBoundingClientRect().height
    if (at > from ? e.clientY < over.bottom - own : e.clientY > over.top + own) return
    setDrag({ id: drag.id, items: drag.items.toSpliced(from, 1).toSpliced(at, 0, drag.items[from]) })
  }
  function onDrop() {
    if (!drag) return
    queue?.move(
      drag.id,
      drag.items.findIndex((i) => i.id === drag.id),
    )
    setDrag(undefined)
  }
  function onKey(e: KeyboardEvent, item: Item, at: number) {
    const to = at + (e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0)
    if (to === at || to < 0 || to >= items.length) return
    e.preventDefault()
    queue?.move(item.id, to)
    setSaid(words.queueMoved(item.title, to + 1, items.length))
  }

  return (
    <Page label={words.upNext}>
      <Button variant="ghost" className="-ms-3 max-lg:min-h-11" onClick={onBack}>
        <Icon name="arrow-left" /> {words.podcasts}
      </Button>
      <div>
        <header className="mt-4 flex min-h-11 items-center gap-1">
          <h1 className="page-title">{words.upNext}</h1>
          <HelpLink words={words} page="listen" topic={words.upNext} />
          {items.length > 0 && (
            <Button variant="ghost" className="ms-auto -me-3 max-lg:min-h-11" onClick={() => setClearing(true)}>
              {words.queueClear}
            </Button>
          )}
        </header>
        {items.length > 0 && (
          <p className="mt-1 text-meta text-muted tabular-nums">
            {words.queueLeft(items.length, minutes, speed === 1 ? '' : speed.toLocaleString(lang))}
          </p>
        )}
        {now && items.length > 0 && (
          <div className="mt-5 max-w-72">
            <Switch label={words.queueStops} checked={stops} onChange={(on) => queue?.setStops(on)} />
          </div>
        )}
        {known && items.length === 0 && (
          <p className="mt-8 font-serif text-[1.375rem] text-strong">{words.queueEmpty}</p>
        )}
        <ul ref={box} className="-mx-2 mt-6 flex flex-col">
          {shown.map((item, at) => (
            <Row
              key={item.id}
              item={item}
              words={words}
              lang={lang}
              hears={hears(item)}
              moved={drag?.id === item.id}
              grip={{
                onPointerDown: (e) => onGrab(e, item.id),
                onPointerMove: onDrag,
                onPointerUp: onDrop,
                onPointerCancel: () => setDrag(undefined),
                onKeyDown: (e) => onKey(e, item, at),
              }}
              onPlay={() => queue?.play(item)}
              {...acts}
            />
          ))}
        </ul>
        <p role="status" className="sr-only">
          {said}
        </p>
        {known && player?.shown().plays.episodes && (
          <div role="group" aria-label={words.queueFit} className="mt-8 flex flex-wrap items-center gap-2">
            <span className="me-1 text-meta text-muted">{words.queueFit}</span>
            {fits.map((n) => (
              <Button
                key={n}
                size="sm"
                className="rounded-full px-3.5 max-lg:min-h-11"
                onClick={() => queue?.fill(Math.round(n * speed))}
              >
                {words.minutes(n)}
              </Button>
            ))}
          </div>
        )}
      </div>
      {clearing && (
        <Dialog title={words.queueClearAsk} words={words} onClose={() => setClearing(false)}>
          <p className="text-body text-default">{words.queueClearBody}</p>
          <div className="flex flex-wrap justify-end gap-2">
            <Button onClick={() => setClearing(false)}>{words.cancel}</Button>
            <Button
              variant="danger"
              onClick={() => {
                queue?.clear()
                setClearing(false)
              }}
            >
              {words.queueClear}
            </Button>
          </div>
        </Dialog>
      )}
    </Page>
  )
}

function Row({
  item,
  words,
  lang,
  hears: { mine, on, done, press },
  moved,
  grip,
  onPlay,
  onOpen,
  decide,
}: Omit<Acts, 'onListen'> & {
  item: Item
  words: Words
  lang: string
  hears: ReturnType<ReturnType<typeof useHears>>
  moved: boolean
  grip: {
    onPointerDown: (e: PointerEvent<HTMLButtonElement>) => void
    onPointerMove: (e: PointerEvent) => void
    onPointerUp: () => void
    onPointerCancel: () => void
    onKeyDown: (e: KeyboardEvent) => void
  }
  onPlay: () => void
}) {
  const [sheet, setSheet] = useState<'later' | true | false>(false)
  const hold = useHold(() => setSheet(true))
  const length = lengthOf(item, words)
  return (
    <li
      data-id={item.id}
      className={`relative flex has-aria-expanded:z-overlay items-center gap-3 rounded-card px-2 py-2.5 select-none ${moved ? 'z-raised bg-pop shadow-3' : mine ? 'bg-accent-soft' : ''}`}
    >
      <button
        type="button"
        aria-label={words.queueMove(item.title)}
        aria-keyshortcuts="ArrowUp ArrowDown"
        {...grip}
        className="relative z-raised -ms-1 grid h-11 w-7 shrink-0 cursor-grab touch-none place-items-center rounded-control text-muted hover:text-strong active:cursor-grabbing"
      >
        <Icon name="grip-vertical" />
      </button>
      {isEpisode(item) ? (
        <Cover of={{ name: item.source, picture: item.picture }} className="size-12 rounded-control" />
      ) : (
        <span className="grid size-12 shrink-0 place-items-center rounded-control bg-sunken text-muted">
          <Icon name="book-open" />
        </span>
      )}
      <div {...hold} className="min-w-0 flex-1">
        <p className="flex gap-1 text-meta text-default">
          <span className="truncate">{item.source}</span>
          {length && <span className="shrink-0">· {length}</span>}
        </p>
        <h2 className="mt-0.5 font-serif text-[1.125rem] leading-snug text-strong">
          <button
            type="button"
            onClick={() => onOpen(item)}
            className="cursor-pointer text-left outline-none after:absolute after:inset-0 after:rounded-card focus-visible:after:outline-2 focus-visible:after:outline-focus"
          >
            <span className="line-clamp-2">{item.title}</span>
          </button>
        </h2>
        {done > 0 && <Track done={done} className="mt-1.5 max-w-48" />}
        <EntryBar
          item={item}
          words={words}
          lang={lang}
          decide={decide(item)}
          onMore={(menu) => setSheet(menu ?? true)}
          className="flush mt-0.5"
        />
      </div>
      <span className="relative z-raised flex shrink-0 items-center">
        {(press ?? !isEpisode(item)) && (
          <PlayRound title={item.title} words={words} on={on} onClick={on && press ? press : onPlay} />
        )}
      </span>
      {sheet && (
        <EpisodeSheet
          item={item}
          words={words}
          lang={lang}
          decide={decide}
          start={sheet}
          onClose={() => setSheet(false)}
        />
      )}
    </li>
  )
}
