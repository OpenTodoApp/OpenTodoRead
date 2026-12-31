import { useEffect, useSyncExternalStore } from 'react'
import { api, type Copy, type Item, type Kept } from '../api'
import { onReach, reach } from './reach'
import { forgetReads, sendReads } from './reads'

/** The copy on this device: whole articles, with their images, to read without a network (OpenSpec: shell, "Reading
 * offline"). The server says what to keep (GET /api/v1/offline) and a version of each; this takes what is new, one
 * pass at a time, and lets go of the rest after a few days. The texts are kept by the service worker (public/sw.js),
 * which keeps every reading answer; the images are put here, in a cache it reads from. */
export const DATA = 'otr-data-1'
export const IMAGES = 'otr-images-1'
const INDEX = '/offline/index'
const OFF = 'otr.offline'

const MOST_IMAGES = 100 << 20 // bytes of images in all
const MOST_SOURCES = 40 // whose lists are kept too
const AT_ONCE = 3
const EVERY = 15 * 60_000
const KEEP_GONE = 3 * 86_400_000 // read or put back: still here for a few days
const KEEP_OPENED = 30 * 86_400_000 // opened here, and not among what the server says

/** One article on the device; cut while the server has yet to read the rest from its page. The size of an image is -1 while it is not taken, 0 when it cannot be. */
type Entry = { v: string; size: number; images: Record<string, number>; cut?: boolean; gone?: number }
type Index = { articles: Record<string, Entry>; kept: Record<string, Entry>; lists?: string; swept?: number }

export type CopyState = { on: boolean; can: boolean; working: boolean; articles: number; bytes: number }

const isOn = () => {
  try {
    return localStorage.getItem(OFF) !== 'off'
  } catch {
    return true
  }
}
/** Whether the person lets Read keep things on this device. */
export const keepsCopy = isOn
const can = () => typeof caches !== 'undefined' && 'serviceWorker' in navigator

let state: CopyState = { on: isOn(), can: can(), working: false, articles: 0, bytes: 0 }
const listeners = new Set<() => void>()
function set(change: Partial<CopyState>) {
  state = { ...state, ...change }
  for (const l of listeners) l()
}

const entries = (x: Index) => [...Object.values(x.articles), ...Object.values(x.kept)]
const taken = (e: Entry) => Object.values(e.images).reduce((n, b) => n + Math.max(0, b), 0)

function count(x: Index) {
  const all = entries(x)
  set({ articles: all.length, bytes: all.reduce((n, e) => n + e.size + taken(e), 0) })
}

async function readIndex(): Promise<Index> {
  const r = await (await caches.open(DATA)).match(INDEX)
  return r ? ((await r.json()) as Index) : { articles: {}, kept: {} }
}

async function writeIndex(x: Index) {
  await (await caches.open(DATA)).put(INDEX, new Response(JSON.stringify(x)))
  count(x)
}

/** The images of an article's safe HTML: all of them come through the server. */
export function imagesIn(html: string): string[] {
  const page = new DOMParser().parseFromString(html, 'text/html')
  const all = [...page.querySelectorAll('img')].map((i) => i.getAttribute('src') ?? '')
  return [...new Set(all.filter((src) => src.startsWith('/api/v1/image?')))]
}

/** Images wait for a better network when the person saves data or is on a mobile one, where the browser says so. */
export function imagesWait() {
  const c = (navigator as { connection?: { saveData?: boolean; type?: string } }).connection
  return !!c?.saveData || c?.type === 'cellular'
}

/** What an image needs of its answer: its type, and the policy that keeps an SVG from running anything. */
const safe = (h: Headers) =>
  Object.fromEntries(['Content-Type', 'Content-Security-Policy'].map((k) => [k, h.get(k) ?? '']))

class Stopped extends Error {}

/** One pass. going says whether the person is still here: nothing is written after they signed out. Gives whether the
 * server is still reading the rest of some article. */
async function pass(going: () => boolean) {
  const check = () => {
    if (!going()) throw new Stopped()
  }
  await sendReads()
  await api.todayAhead() // the day's five, chosen now if nobody looked yet
  const want = await api.offline()
  check()
  const index = await readIndex()
  const now = Date.now()
  let room = MOST_IMAGES - entries(index).reduce((n, e) => n + taken(e), 0)
  let since = 0

  async function takeImages(e: Entry) {
    if (imagesWait()) return
    const images = await caches.open(IMAGES)
    for (const [src, size] of Object.entries(e.images)) {
      if (size >= 0) continue
      if (room <= 0) return
      const r = await fetch(src)
      check()
      if (r.status === 401 || r.status >= 500) return // another time
      if (!r.ok) {
        e.images[src] = 0
        continue
      }
      const body = await r.blob()
      check()
      if (body.size > room) continue
      try {
        await images.put(src, new Response(body, { headers: safe(r.headers) }))
      } catch {
        room = 0 // the browser gives no more: the texts go on without images
        return
      }
      e.images[src] = body.size
      room -= body.size
    }
  }

  async function take(of: 'articles' | 'kept', c: Copy, read: (id: number) => Promise<Item | Kept>) {
    let e = index[of][c.id]
    if (!e || e.v !== c.version) {
      const it = await read(c.id)
      const html = it.content ?? ''
      check()
      const had = e?.images ?? {}
      e = { v: c.version, size: html.length, images: Object.fromEntries(imagesIn(html).map((s) => [s, had[s] ?? -1])) }
      if ('page' in it && it.page === 'wanted') e.cut = true
      index[of][c.id] = e
    }
    delete e.gone
    await takeImages(e)
    // Not for each one: an interrupted pass takes again the last few.
    if (++since % 10 === 0) await writeIndex(index)
  }

  const work = [
    ...want.articles.map((c) => () => take('articles', c, async (id) => (await api.itemAhead(id)).item)),
    ...want.kept.map((c) => () => take('kept', c, async (id) => (await api.kept(id)).kept)),
  ]
  try {
    await Promise.all(
      Array.from({ length: AT_ONCE }, async () => {
        for (let next = work.shift(); next; next = work.shift()) {
          check()
          try {
            await next()
          } catch (err) {
            // One that is gone or that the server fails on does not keep the others out.
            if (!passes(err)) {
              work.length = 0
              throw err
            }
          }
        }
      }),
    )
    // The lists that lead to them.
    await Promise.all([api.sources(), api.labels(), api.entities(), api.watchers()])
    await Promise.all([api.items({ show: 'unread' }), api.items({ show: 'recent' }), api.items({ show: 'toread' })])
    for (const source of want.sources.slice(0, MOST_SOURCES)) {
      check()
      await api.items({ show: 'unread', source })
    }
    const lists = want.kept.map((c) => `${c.id}:${c.version}`).join()
    if (lists !== index.lists) await memoryLists(check)
    index.lists = lists
    await letGo(index, want, now)
  } finally {
    if (going()) await writeIndex(index)
  }
  return want.articles.some((c) => index.articles[c.id]?.cut)
}

/** Whether an error is of one article only. */
function passes(err: unknown) {
  const status = (err as { status?: number }).status
  return status !== undefined && status !== 0 && status !== 401
}

async function memoryLists(check: () => void) {
  const [{ labels }] = await Promise.all([api.labels(), api.categories()])
  let before: string | undefined
  do {
    check()
    before = (await api.memory({ before })).next
  } while (before && +before > 0)
  for (const { label } of labels.slice(0, MOST_SOURCES)) {
    check()
    await api.items({ show: 'all', label })
    await api.memory({ category: label, pages: true })
  }
}

/** Lets go of what the server no longer names, a few days later, and once a day of what was opened long ago. */
async function letGo(index: Index, want: { articles: Copy[]; kept: Copy[] }, now: number) {
  const data = await caches.open(DATA)
  const images = await caches.open(IMAGES)
  for (const of of ['articles', 'kept'] as const) {
    const wanted = new Set(want[of].map((c) => String(c.id)))
    for (const [id, e] of Object.entries(index[of])) {
      if (wanted.has(id)) continue
      e.gone ??= now
      if (now - e.gone < KEEP_GONE) continue
      delete index[of][id]
      await data.delete(`/api/v1/${of === 'kept' ? 'memory' : 'items'}/${id}`)
    }
  }
  const used = new Set(entries(index).flatMap((e) => Object.keys(e.images)))
  const pathOf = (r: Request) => new URL(r.url).pathname + new URL(r.url).search
  for (const r of await images.keys()) if (!used.has(pathOf(r))) await images.delete(r)
  if (now - (index.swept ?? 0) < 86_400_000) return
  index.swept = now
  for (const r of await data.keys()) {
    const [, of, id] = /^\/api\/v1\/(items|memory)\/(\d+)$/.exec(pathOf(r)) ?? []
    if (pathOf(r) === INDEX || (id && index[of === 'items' ? 'articles' : 'kept'][id])) continue
    const date = Date.parse((await data.match(r))?.headers.get('Date') ?? '')
    if (now - date > KEEP_OPENED) await data.delete(r)
  }
}

let session = 0 // goes up when the person signs out or turns the copy off: what is running then stops
let started = false
let running = false
let again = false
let timer: ReturnType<typeof setTimeout> | undefined
let last = 0
let looks = 5 // times to look again within a minute for what the server is still reading

/** Brings the copy up to date in a moment: at the start, and when what to keep has changed. */
export function refreshCopy(wait = 3000) {
  if (!started || !state.can) return
  clearTimeout(timer)
  timer = setTimeout(() => void run(), wait)
}

async function run() {
  // Without the service worker in charge the texts would not stay; it is a moment after the first visit.
  if (!started || !navigator.onLine || !navigator.serviceWorker.controller) return
  if (running) {
    again = true
    return
  }
  running = true
  const mine = session
  const going = () => started && mine === session
  try {
    if (state.on) {
      set({ working: true })
      // One tab at a time.
      const work = () => pass(going)
      const cut = navigator.locks
        ? await navigator.locks.request('otr-offline', { ifAvailable: true }, (l) => (l ? work() : false))
        : await work()
      if (cut && looks-- > 0) refreshCopy(45_000)
      last = Date.now()
    } else await sendReads()
  } catch {
    // No network, no room or signed out: what was taken is in the index, and the next pass goes on from it.
  } finally {
    running = false
    set({ working: false })
    if (again) {
      again = false
      refreshCopy()
    }
  }
}

function start() {
  started = true
  const soon = () => refreshCopy()
  const back = () => reach() === 'server' && refreshCopy(0)
  const seen = () => document.visibilityState === 'visible' && Date.now() - last > EVERY && refreshCopy()
  const stop = onReach(back)
  document.addEventListener('visibilitychange', seen)
  navigator.serviceWorker.addEventListener('controllerchange', soon)
  const every = setInterval(seen, EVERY)
  void readIndex().then(count, () => {})
  refreshCopy()
  return () => {
    started = false
    session++
    clearTimeout(timer)
    clearInterval(every)
    stop()
    document.removeEventListener('visibilitychange', seen)
    navigator.serviceWorker.removeEventListener('controllerchange', soon)
  }
}

/** Keeps the copy up to date while someone is signed in. */
export function useCopy(signedIn: boolean) {
  useEffect(() => (signedIn && state.can ? start() : undefined), [signedIn])
}

/** The copy, for the settings. */
export const useCopyState = () =>
  useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    () => state,
  )

/** Turns the copy on or off on this device; off, what was taken goes at once. */
export async function turnCopy(on: boolean) {
  try {
    if (on) localStorage.removeItem(OFF)
    else localStorage.setItem(OFF, 'off')
  } catch {
    /* no storage here: it holds until the page closes */
  }
  session++
  set({ on })
  if (on) return refreshCopy(0)
  await Promise.all([caches.delete(DATA), caches.delete(IMAGES), caches.delete('otr-sounds-1')])
  set({ articles: 0, bytes: 0 })
}

/** Deletes everything on the device: the session is over. */
export function forgetCopy() {
  session++
  forgetReads()
  navigator.serviceWorker?.controller?.postMessage('forget')
  set({ articles: 0, bytes: 0 })
}
