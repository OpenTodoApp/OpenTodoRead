import type { Item } from '../api'
import { isEpisode } from '../reader/episodes'
import type { Player } from './player'

// What is lined up to hear, one after the other: the server keeps the order for every device, and this one goes on to the
// next when what plays is over. What plays need not be in the queue; then the first is next.

export type QueueShown = {
  items: Item[]
  /** Whether the server said what is in it. */
  known: boolean
  /** Whether hearing stops when what plays is over, once. */
  stops: boolean
  /** How many changes did not reach the server: each is a moment to say so. */
  failed: number
}

export type Queue = {
  shown: () => QueueShown
  watch: (fn: () => void) => () => void
  load: () => Promise<void>
  /** Lines up items in their order: at the end, or next to what plays. */
  add: (items: Item[], next?: boolean) => void
  /** Moves one to a place, from 0. */
  move: (id: number, to: number) => void
  leave: (id: number) => void
  /** Lines up episodes that fit in some minutes of sound. */
  fill: (minutes: number) => void
  clear: () => void
  /** Plays one: an episode at once, an article once its text is here. */
  play: (item: Item) => void
  setStops: (on: boolean) => void
}

export type QueueServer = {
  queue: () => Promise<{ items: Item[] }>
  lineUp: (ids: number[], after?: number) => Promise<{ items: Item[] }>
  leaveQueue: (id: number) => Promise<{ items: Item[] }>
  fillQueue: (minutes: number) => Promise<{ items: Item[] }>
  clearQueue: () => Promise<{ items: Item[] }>
  /** An article with its text. */
  item: (id: number) => Promise<{ item: Item }>
}

/** Whether this device can play it. */
export const playable = (player: Player, item: Item) => {
  const { episodes, articles } = player.shown().plays
  return isEpisode(item) ? episodes : articles || (!!item.spoken && episodes)
}

/** led says whether something else goes on from what was heard, as what fits in the time one has; told whether hearing was
 * to stop there. */
export function createQueue(
  player: Player,
  server: QueueServer,
  led: (item: Item, stops: boolean) => boolean = () => false,
): Queue {
  let shown: QueueShown = { items: [], known: false, stops: false, failed: 0 }
  const watchers = new Set<() => void>()
  let turn = 0

  function set(change: Partial<QueueShown>) {
    shown = { ...shown, ...change }
    watchers.forEach((fn) => fn())
  }
  /** Shows the queue as it will be, then as the server says it is; the last thing asked has the last word. */
  async function ask(answer: Promise<{ items: Item[] }>, soon?: Item[], quiet = false) {
    const mine = ++turn
    if (soon) set({ items: soon })
    try {
      const { items } = await answer
      if (mine === turn && items) set({ items, known: true })
    } catch {
      if (!quiet) set({ failed: shown.failed + 1 })
      if (mine === turn && soon) await ask(server.queue(), undefined, true)
    }
  }
  const at = (id?: number) => shown.items.findIndex((i) => i.id === id)
  const playing = () => player.shown().now?.item.id

  const queue: Queue = {
    shown: () => shown,
    watch(fn) {
      watchers.add(fn)
      return () => watchers.delete(fn)
    },
    load: () => ask(server.queue(), undefined, true),
    add(items, next = false) {
      const now = playing()
      const ids = items.map((i) => i.id).filter((id) => !next || id !== now)
      if (ids.length === 0) return
      const rest = shown.items.filter((i) => !ids.includes(i.id))
      const after = next ? (rest.find((i) => i.id === now)?.id ?? 0) : undefined
      const to = next ? rest.findIndex((i) => i.id === after) + 1 : rest.length
      void ask(server.lineUp(ids, after), rest.toSpliced(to, 0, ...items.filter((i) => ids.includes(i.id))))
    },
    move(id, to) {
      const item = shown.items[at(id)]
      if (!item || at(id) === to) return
      const rest = shown.items.filter((i) => i.id !== id)
      void ask(server.lineUp([id], rest[to - 1]?.id ?? 0), rest.toSpliced(to, 0, item))
    },
    leave: (id) =>
      void ask(
        server.leaveQueue(id),
        shown.items.filter((i) => i.id !== id),
      ),
    fill: (minutes) => void ask(server.fillQueue(minutes)),
    clear: () => void ask(server.clearQueue(), []),
    play(item) {
      if (isEpisode(item)) return player.play(item)
      const was = player.shown().now
      server.item(item.id).then(
        (r) => {
          // The person may have chosen something else meanwhile.
          if (player.shown().now === was) player.say(r.item, r.item.place ?? 0)
        },
        () => set({ failed: shown.failed + 1 }),
      )
    },
    setStops: (on) => set({ stops: on }),
  }

  // The next begins in the same moment the last one ends: a phone with its screen off lets no sound start later.
  player.onOver((item) => {
    const here = at(item.id)
    const rest = shown.items.filter((i) => i.id !== item.id)
    const next = [...rest.slice(Math.max(here, 0)), ...rest.slice(0, Math.max(here, 0))].find((i) =>
      playable(player, i),
    )
    if (!led(item, shown.stops) && next && !shown.stops) queue.play(next)
    if (shown.stops) set({ stops: false })
    if (here >= 0) queue.leave(item.id)
  })
  // A row says what is left of an episode as it plays.
  player.onHeard((id, got) => {
    if (at(id) < 0 || !('position' in got) || got.finished) return
    set({ items: shown.items.map((i) => (i.id === id ? { ...i, position: got.position } : i)) })
  })
  return queue
}
