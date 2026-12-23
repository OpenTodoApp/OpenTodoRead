import { api, Refusal, type Item } from '../api'

/** Articles read while the server could not be reached: told to it once it answers (OpenSpec: shell, "Reading
 * offline"). They are on the device, and go with the session. */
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

/** Takes note of an article read, or not read after all, when err says that the server could not be reached. Gives
 * whether that settles it. */
export function readOffline(id: number, read: boolean | undefined, err: unknown): boolean {
  if (!(err instanceof Refusal && err.code === 'offline') || read === undefined) return false
  const ids = waiting()
  const others = ids.filter((x) => x !== id)
  if (!read && others.length === ids.length) return false // read on the server: only it can take that back
  setWaiting(read ? [...others, id] : others)
  return true
}

/** The list as it is with what was read offline, which the server does not know yet. */
export function withReads<T extends Item>(items: T[]): T[] {
  const ids = waiting()
  return ids.length === 0 ? items : items.map((i) => (ids.includes(i.id) ? { ...i, read: true } : i))
}

/** Tells the server what was read offline. What it refuses (an article gone since) is let go. */
export async function sendReads() {
  for (const id of waiting()) {
    try {
      await api.setItem(id, { read: true })
    } catch (err) {
      if (!(err instanceof Refusal) || err.code === 'offline' || err.status === 401 || err.status >= 500) throw err
    }
    setWaiting(waiting().filter((x) => x !== id))
  }
}

export const forgetReads = () => setWaiting([])
