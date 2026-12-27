import { api, Refusal, type Item, type State } from '../api'

/** Articles read while the server could not be reached, by id, and those skipped, by minus their id: told to it once it
 * answers (OpenSpec: shell, "Reading offline"). They are on the device, and go with the session. */
const KEY = 'otr.reads'

function waiting(): number[] {
  try {
    const all: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(all) ? all.filter((n) => typeof n === 'number') : []
  } catch {
    return []
  }
}

function setWaiting(ids: number[]) {
  try {
    if (ids.length) localStorage.setItem(KEY, JSON.stringify(ids))
    else localStorage.removeItem(KEY)
  } catch {
    /* no storage here: the article stays unread */
  }
}

/** Takes note of an article read, skipped, or neither after all, when err says that the server could not be reached. Gives
 * whether that settles it. */
export function readOffline(id: number, state: State, err: unknown): boolean {
  if (!(err instanceof Refusal && err.code === 'offline')) return false
  const over = state === 'read' || state === 'skipped'
  const ids = waiting()
  const others = ids.filter((x) => Math.abs(x) !== id)
  if (!over && others.length === ids.length) return false // read on the server: only it can take that back
  setWaiting(over ? [...others, state === 'read' ? id : -id] : others)
  return true
}

/** The list as it is with what was read offline, which the server does not know yet. */
export function withReads<T extends Item>(items: T[]): T[] {
  const ids = waiting()
  if (ids.length === 0) return items
  return items.map((i) =>
    ids.includes(i.id)
      ? { ...i, read: true, state: 'read' }
      : ids.includes(-i.id)
        ? { ...i, read: true, state: 'skipped' }
        : i,
  )
}

/** Tells the server what was read offline, and up to where. What it refuses (an article gone since) is let go. */
export async function sendReads() {
  for (const id of waiting()) {
    try {
      await api.setItem(Math.abs(id), { state: id > 0 ? 'read' : 'skipped' })
    } catch (err) {
      if (lost(err)) throw err
    }
    setWaiting(waiting().filter((x) => x !== id))
  }
  for (const [id, place] of Object.entries(places())) await tellPlace(Number(id), place)
}

/** Whether the server was not told: to say again later. What it refuses is an article gone since. */
const lost = (err: unknown) =>
  !(err instanceof Refusal) || err.code === 'offline' || err.status === 401 || err.status >= 500

export function forgetReads() {
  setWaiting([])
  setPlaces({})
}

/** Where the person stopped in what they read without a network, by article: told to the server like the reads. */
const PLACES = 'otr.places'

function places(): Record<string, number> {
  try {
    return (JSON.parse(localStorage.getItem(PLACES) ?? '{}') ?? {}) as Record<string, number>
  } catch {
    return {}
  }
}

function setPlaces(all: Record<string, number>) {
  try {
    if (Object.keys(all).length) localStorage.setItem(PLACES, JSON.stringify(all))
    else localStorage.removeItem(PLACES)
  } catch {
    /* no storage here: the place stays the old one */
  }
}

/** The place in an article as this device knows it: one the server was not told yet comes first. */
export const placeOf = (item: Item): number => places()[item.id] ?? item.place ?? 0

/** Whether this device knows a place that the server was not told yet. */
export const waits = (id: number): boolean => id in places()

/** Tells the server a place, or keeps it here until it answers. */
export async function tellPlace(id: number, place: number) {
  setPlaces({ ...places(), [id]: place })
  try {
    await api.setPlace(id, place)
  } catch (err) {
    if (lost(err)) throw err
  }
  const now = places()
  if (now[id] !== place) return // moved on meanwhile
  delete now[id]
  setPlaces(now)
}
