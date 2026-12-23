import type { Item } from '../api'
import { keepsCopy } from './copy'

// The sounds made of articles, on this device: they play without a network, and all of a sound is there before a phone
// locks its screen. They go with the session (public/sw.js), and the oldest give way to new ones.

const SOUNDS = 'otr-sounds-1'
const MOST = 30

/** Another voice, or another text, is another sound. */
const keyOf = (item: Item) =>
  `/sounds/${item.id}/${encodeURIComponent(item.spoken!.voice)}-${item.spoken!.seconds}-${item.spoken!.marks.length}`

/** The sounds at hand, by their key: what plays them cannot wait to look. */
const held = new Map<string, string>()

/** Where the sound of an episode or an article is played from. */
export const soundOf = (item: Item): string =>
  (item.spoken && held.get(keyOf(item))) || `/api/v1/items/${item.id}/audio`

/** Has the sound of an article at hand when it is on the device; with take, fetches it when it is not. */
export async function holdSound(item: Item, take: boolean): Promise<void> {
  if (!item.spoken || typeof caches === 'undefined') return
  const key = keyOf(item)
  if (held.has(key)) return
  const cache = await caches.open(SOUNDS)
  let copy = await cache.match(key)
  if (!copy) {
    if (!take || !keepsCopy()) return
    const res = await fetch(`/api/v1/items/${item.id}/audio`)
    if (!res.ok) return
    const all = await cache.keys()
    const old = all.filter((r) => new URL(r.url).pathname.startsWith(`/sounds/${item.id}/`))
    for (const r of [...old, ...all.slice(0, Math.max(0, all.length + 1 - MOST))]) await cache.delete(r)
    await cache.put(key, res)
    copy = await cache.match(key)
  }
  if (copy) held.set(key, URL.createObjectURL(await copy.blob()))
}

/** The article has no sound any more. */
export async function dropSound(item: Item): Promise<void> {
  if (!item.spoken || typeof caches === 'undefined') return
  const key = keyOf(item)
  const url = held.get(key)
  if (url) URL.revokeObjectURL(url)
  held.delete(key)
  await (await caches.open(SOUNDS)).delete(key)
}

/** The second at which a place of an article is said, and the place said at a second. The space before a paragraph is the
 * paragraph's. */
export const secondOf = (item: Item, place: number): number =>
  item.spoken!.marks.findLast((m) => m.place <= place + 1)?.at ?? 0
export const placeAt = (item: Item, second: number): number =>
  item.spoken!.marks.findLast((m) => m.at <= second)?.place ?? 0
