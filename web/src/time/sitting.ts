import type { Item, Piece } from '../api'
import type { Player } from '../player/player'
import { isEpisode } from '../reader/episodes'

// Going through what fits in the time a person has (OpenSpec: reading, "Going through it, to its end"): which piece they
// are at and how much of each was read or heard. It lives on this device until the next day; the server has the place in
// every article and episode, as always. What is heard goes on by itself to what is heard next; the screens open the articles.

export type Run = {
  /** The day it began: it is not there the next. */
  day: string
  pieces: Piece[]
  /** Where each begins and ends in what it is of, from 0 to 1. */
  spans: [from: number, to: number][]
  /** The piece one is at; past the last one, it is over. */
  at: number
  /** How much of each was read or heard here, from 0 to 1. */
  done: number[]
}

export type Sitting = {
  shown: () => Run | null
  watch: (fn: () => void) => () => void
  begin: (pieces: Piece[]) => void
  /** Goes to a piece; one to hear begins at once. */
  go: (at: number) => void
  /** Goes on from the piece one is at, which was done to its end or is left as it is. */
  next: (done?: boolean) => void
  /** The person is at this point of an article, from 0 to 1. */
  read: (id: number, at: number) => void
  /** What was heard came to its end: whether it was of this, which then goes on itself, unless it is to stop there. */
  over: (item: Item, stops: boolean) => boolean
  /** Something changed in the articles and episodes: each is as fn makes it. */
  change: (fn: (items: Item[]) => Item[]) => void
  /** Leaves it, for good. */
  end: () => void
}

const key = 'otr.sitting'
const today = () => new Date().toLocaleDateString('sv')

/** What is kept on the device goes with the session. */
export const forgetSitting = () => localStorage.removeItem(key)

function saved(): Run | null {
  try {
    const run: Run | null = JSON.parse(localStorage.getItem(key) ?? 'null')
    return run?.day === today() && Array.isArray(run.pieces) ? run : null
  } catch {
    return null
  }
}

function span({ item, minutes, of }: Piece): [from: number, to: number] {
  const from = isEpisode(item)
    ? (item.position ?? 0) / (item.duration || 1)
    : item.left && item.minutes
      ? Math.max(0, 1 - item.left / item.minutes)
      : 0
  return [from, of ? from + ((1 - from) * minutes) / of : 1]
}

export function createSitting(player: Player, server: { item: (id: number) => Promise<{ item: Item }> }): Sitting {
  let shown = saved()
  const watchers = new Set<() => void>()
  /** The texts of the articles to hear, at hand before their turn: a phone with its screen off lets no sound start later. */
  const texts = new Map<number, Item>()

  function set(run: Run | null) {
    shown = run
    if (run) localStorage.setItem(key, JSON.stringify(run))
    else forgetSitting()
    watchers.forEach((fn) => fn())
  }
  const current = () => shown?.pieces[shown.at]

  function fetchText(id: number) {
    return server.item(id).then(({ item }) => {
      texts.set(id, item)
      return item
    })
  }
  function hear({ item }: Piece) {
    const now = player.shown().now
    if (now?.item.id === item.id) return player.play(now.item)
    if (isEpisode(item)) {
      const [from, to] = shown!.spans[shown!.at]
      return player.play(item, Math.floor((from + (to - from) * shown!.done[shown!.at]) * (item.duration ?? 0)))
    }
    const text = texts.get(item.id)
    if (text) return player.say(text, text.place ?? 0)
    fetchText(item.id).then(
      // The person may have gone elsewhere meanwhile.
      (text) => current()?.item.id === item.id && player.shown().now === now && player.say(text, text.place ?? 0),
      () => {}, // the button that plays it is there
    )
  }
  /** Notes how far the piece one is at has come, to a hundredth. */
  function note(id: number, at: number) {
    const piece = current()
    if (!shown || piece?.item.id !== id) return
    const [from, to] = shown.spans[shown.at]
    const done = Math.floor(Math.min(1, Math.max(0, (at - from) / (to - from || 1))) * 100 + 1e-6) / 100
    if (done > shown.done[shown.at]) set({ ...shown, done: shown.done.with(shown.at, done) })
  }

  player.watch(() => {
    const now = player.shown().now
    const piece = current()
    if (!now?.length || piece?.as !== 'listen' || now.item.id !== piece.item.id) return
    note(now.item.id, now.at / now.length)
    if (piece.of && now.state === 'playing' && shown!.done[shown!.at] >= 1) sitting.next(true)
  })

  const sitting: Sitting = {
    shown() {
      // Left open overnight, it is over.
      return shown && shown.day !== today() ? null : shown
    },
    watch(fn) {
      watchers.add(fn)
      return () => watchers.delete(fn)
    },
    begin(pieces) {
      for (const p of pieces) if (p.as === 'listen' && !isEpisode(p.item)) fetchText(p.item.id).catch(() => {})
      set({ day: today(), pieces, spans: pieces.map(span), at: 0, done: pieces.map(() => 0) })
      sitting.go(0)
    },
    go(at) {
      if (!shown) return
      set({ ...shown, at })
      const piece = current()
      if (piece?.as === 'listen') hear(piece)
    },
    next(done = false) {
      if (!shown) return
      const was = current()
      // First it is no longer there: stopping its sound says where it was.
      set({ ...shown, at: shown.at + 1, ...(done && { done: shown.done.with(shown.at, 1) }) })
      const piece = current()
      if (was?.as === 'listen' && player.shown().now?.item.id === was.item.id) {
        // At the end nothing is left in the player; it keeps the place.
        if (piece) player.pause()
        else player.close()
      }
      if (piece?.as === 'listen') hear(piece)
    },
    read: note,
    over(item, stops) {
      const piece = current()
      if (!shown || piece?.as !== 'listen' || piece.item.id !== item.id) return false
      if (stops) set({ ...shown, at: shown.at + 1, done: shown.done.with(shown.at, 1) })
      else sitting.next(true)
      return true
    },
    change(fn) {
      if (!shown) return
      const items = fn(shown.pieces.map((p) => p.item))
      set({ ...shown, pieces: shown.pieces.map((p, i) => ({ ...p, item: items[i] })) })
    },
    end: () => set(null),
  }
  return sitting
}
