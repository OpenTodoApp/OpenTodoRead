import { useState, type PointerEvent } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { useQueue } from '../player/useQueue'
import { usePlayer, useShown } from '../player/usePlayer'
import { CardSheet } from '../reader/CardSheet'
import { isEpisode, minutesOf } from '../reader/episodes'
import type { Decide } from '../reader/ItemRow'
import { EntryBar } from '../reader/EntryBar'
import { stateOf } from '../reader/state'
import { Swipe } from '../reader/Swipe'
import { useHold } from '../reader/useHold'
import { Icon } from '../ui'
import { Cover } from './Cover'

/** What pressing an episode does, on every page of the podcasts. */
export type Acts = {
  onOpen: (item: Item) => void
  /** Hears it at once; absent where this device or the demo cannot. */
  onListen: (item: Item) => (() => void) | undefined
  decide: (item: Item) => Decide
}

/** Whether the player is on an episode, where it is, and what its button does. */
export function useHears(onListen: Acts['onListen']) {
  const player = usePlayer()
  const { now } = useShown(player)
  return (item: Item) => {
    const mine = now?.item.id === item.id ? now : undefined
    const on = mine?.state === 'playing' || mine?.state === 'loading'
    const length = mine?.length || item.duration || 0
    const at = mine ? mine.at : (item.position ?? 0)
    return {
      mine: Boolean(mine),
      on,
      /** How much of it was heard, from 0 to 1. */
      done: length ? Math.min(1, at / length) : 0,
      press: on ? () => player?.pause() : isEpisode(item) ? onListen(item) : undefined,
    }
  }
}

/** How long it is, or what is left of it. */
export function lengthOf(item: Item, words: Words): string {
  const minutes = minutesOf(item)
  if (!minutes) return ''
  return (item.position && !item.read ? words.minutesLeft : words.minutes)(minutes)
}

export function PlayRound({
  title,
  words,
  on,
  onClick,
}: {
  title: string
  words: Words
  on: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      aria-label={`${on ? words.pause : words.listen}: ${title}`}
      onClick={onClick}
      className={`grid shrink-0 cursor-pointer place-items-center rounded-full size-11 border border-default bg-surface text-strong hover:bg-hover`}
    >
      <Icon name={on ? 'pause' : 'play'} size="md" className="fill-current" />
    </button>
  )
}

/** How much of an episode was heard. The words beside it say it. */
export const Track = ({ done, className = '' }: { done: number; className?: string }) => (
  <span aria-hidden="true" className={`block h-1 overflow-hidden rounded-full bg-current/15 text-strong ${className}`}>
    <span className="block h-full rounded-full bg-current text-accent" style={{ width: `${done * 100}%` }} />
  </span>
)

/** What can be decided of an episode, in its sheet. */
export function EpisodeSheet({
  item,
  words,
  lang,
  decide,
  start,
  onClose,
}: Pick<Acts, 'decide'> & {
  item: Item
  words: Words
  lang: string
  /** Where it opens: at the times to put it off to, or at everything. */
  start: 'later' | true
  onClose: () => void
}) {
  return (
    <CardSheet
      item={item}
      words={words}
      lang={lang}
      reasons={[]}
      decide={decide(item)}
      start={start === 'later' ? start : undefined}
      onClose={onClose}
    />
  )
}

/** An episode in a list: its cover, its title in the type of what is read, and the button that plays it. Its sheet, behind
 * the dots or a held finger, has by name what can be decided; a finger swipes it, as every other row. */
export function EpisodeRow({
  item,
  words,
  lang,
  day,
  hears,
  onOpen,
  decide,
}: Omit<Acts, 'onListen'> & {
  item: Item
  words: Words
  lang: string
  /** On its podcast's own page the day it came out takes the place of the podcast's name, and the button of the cover. */
  day?: string
  hears: ReturnType<typeof useHears>
}) {
  const [sheet, setSheet] = useState<'later' | true | false>(false)
  const hold = useHold(() => setSheet(true))
  const { on, done, press } = hears(item)
  const choice = decide(item)
  const over = item.read && !on
  const length = lengthOf(item, words)
  const queued = useQueue().items.some((i) => i.id === item.id)
  const play =
    over && stateOf(item) === 'read' ? (
      <Icon name="check" label={words.heard} className="mx-3.5 text-accent" />
    ) : (
      press && <PlayRound title={item.title} words={words} on={on} onClick={press} />
    )
  const grab = (e: PointerEvent<HTMLElement>) => {
    if (!(e.target as Element).closest('[data-act], dialog')) choice.onGrab?.(item, e)
  }
  return (
    <li data-id={item.id} onPointerDown={grab} className="min-w-0">
      <div {...hold} className="relative has-aria-expanded:z-overlay">
        <Swipe
          words={words}
          className="rounded-card"
          onLater={() => choice.onLater(item, 'someday')}
          onSkip={() => choice.onSkip(item)}
        >
          <article className="relative flex items-center gap-4 rounded-card">
            {day === undefined ? (
              <Cover of={{ name: item.source, picture: item.picture }} className="size-16 rounded-card" />
            ) : (
              <span data-act className="relative z-raised w-11 shrink-0">
                {play}
              </span>
            )}
            <div className="min-w-0 flex-1">
              <p className="flex gap-1 text-meta text-default">
                <span className="truncate">{day ?? item.source}</span>
                {length && <span className="shrink-0">· {length}</span>}
                {queued && (
                  <Icon
                    name="list-music"
                    size="xs"
                    label={words.inQueue}
                    className="ms-0.5 shrink-0 self-center text-accent"
                  />
                )}
              </p>
              <h3 className={`mt-0.5 font-serif text-[1.1875rem] leading-snug ${over ? 'text-muted' : 'text-strong'}`}>
                {/* It covers the whole row; what else can be pressed lies over it. */}
                <button
                  type="button"
                  onClick={() => onOpen(item)}
                  className="cursor-pointer text-left outline-none after:absolute after:-inset-2 after:rounded-card focus-visible:after:outline-2 focus-visible:after:outline-focus"
                >
                  <span className="line-clamp-2">{item.title}</span>
                </button>
              </h3>
              {done > 0 && !over && <Track done={done} className="mt-2 max-w-48" />}
              <EntryBar
                item={item}
                words={words}
                lang={lang}
                decide={choice}
                onMore={(menu) => setSheet(menu ?? true)}
                className="flush mt-1"
              />
            </div>
            <span data-act className="relative z-raised flex shrink-0 items-center">
              {day === undefined && play}
            </span>
          </article>
        </Swipe>
      </div>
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
