import { useEffect, useRef, useState } from 'react'
import { inSettings, push } from '../settings/route'
import type { Shelf } from '../api'
import type { Narrow } from './Narrow'
import type { Place } from './place'

// The reader's addresses, in one place: the pages beside the list (/library, /sources, /statistics, /galaxy, /tables, /collections, /tidy, /explore, /podcasts, /fronts/ID, /atlas, /time) and what is kept (/memory), the place it opens on
// (/?source=ID or /?watcher=ID), an article to open (/?item=ID) and an open article as a step in the history, so Back closes it.
// Settings have their own (settings/route.ts) and lie over the reader: what is under them stays until they are left.

/** A page in place of the list and the article. */
export type Page =
  | '/library'
  | '/sources'
  | '/statistics'
  | '/galaxy'
  | '/tables'
  | '/collections'
  | '/tidy'
  | '/explore'
  | '/podcasts'
  | '/fronts'
  | '/atlas'
  | '/time'

const pages = [
  '/library',
  '/sources',
  '/statistics',
  '/galaxy',
  '/tables',
  '/collections',
  '/tidy',
  '/explore',
  '/podcasts',
  '/atlas',
  '/time',
] as const

export function pageAt(): Page | null {
  if (memoryFront()) return '/library'
  if (podcastAt() !== undefined) return '/podcasts'
  if (frontAt()) return '/fronts'
  if (tableAt() !== undefined) return '/tables'
  if (nameAt()) return '/atlas'
  return pages.find((p) => p === location.pathname) ?? null
}

/** The podcast whose page is shown, by the id of its source; '' on the first page of the podcasts, which was /listen;
 * undefined elsewhere. */
function podcastAt(): string | undefined {
  const [, top, id = ''] = location.pathname.split('/')
  if (top === 'listen') return ''
  return top === 'podcasts' ? decodeURIComponent(id) : undefined
}

/** The front page shown, by its id. */
function frontAt(): string | undefined {
  const [, top, id] = location.pathname.split('/')
  return top === 'fronts' && id ? decodeURIComponent(id) : undefined
}

export const frontAddress = (id: string) => `/fronts/${encodeURIComponent(id)}`
/** The table shown, by its id; '' on the page of them all; undefined elsewhere. */
function tableAt(): string | undefined {
  const [, top, id = ''] = location.pathname.split('/')
  return top === 'tables' ? decodeURIComponent(id) : undefined
}
const tableAddress = (id: string) => (id ? `/tables/${encodeURIComponent(id)}` : '/tables')

/** The name whose page is shown, by its id; undefined on the first page of the atlas, and elsewhere. */
function nameAt(): number | undefined {
  const [, top, id] = location.pathname.split('/')
  return top === 'atlas' ? Number(id) || undefined : undefined
}

/** What is lined up to hear, in the place of a podcast's id. */
export const queueAt = 'next'

export const podcastAddress = (id: string) => (id ? `/podcasts/${encodeURIComponent(id)}` : '/podcasts')

/** The part of the library shown: one of its lists, or what is kept. */
export type Tab = Shelf | 'kept'
export const tabs: Tab[] = ['recent', 'toread', 'read', 'kept', 'new']

/** What is kept is the first page of the memory, and has its address; the last things touched are the library's own. */
export function tabAddress(tab: Tab, narrow: Narrow = {}): string {
  if (tab === 'kept') return '/memory'
  const q = new URLSearchParams(tab === 'recent' ? {} : { show: tab })
  for (const by of filters) if (narrow[by]) q.set(by, narrow[by])
  return q.size ? `/library?${q}` : '/library'
}
const filters = ['source', 'folder', 'label', 'month'] as const

/** What the library is narrowed to. */
function narrowAt(): Narrow {
  if (location.pathname !== '/library') return {}
  const q = new URLSearchParams(location.search)
  const narrow: Narrow = {}
  for (const by of filters) if (q.get(by)) narrow[by] = q.get(by)!
  if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(narrow.month ?? '')) delete narrow.month
  return narrow
}

/** What was a category of the memory is a collection, which is a list: its address still leads there. */
function collectionAt(): string | undefined {
  if (location.pathname !== '/memory') return undefined
  const q = new URLSearchParams(location.search)
  const name = q.get('category')
  return name && name !== '-' && !q.get('kept') && !q.get('about') ? name : undefined
}

const memoryFront = () => location.pathname === '/memory' && !memoryAt() && !collectionAt()

function tabAt(): Tab {
  if (memoryFront()) return 'kept'
  const show = new URLSearchParams(location.search).get('show')
  return tabs.find((t) => t === show) ?? 'recent'
}

/** Where the memory is: all of it (''), what is in no collection ('-'), one kept thing, or what is known of a subject; with none, on its
 * first page, which is part of the library. */
export type MemoryAt = { category?: string; kept?: number; about?: string }

export function memoryAt(): MemoryAt | undefined {
  if (location.pathname !== '/memory' || collectionAt()) return undefined
  const q = new URLSearchParams(location.search)
  const at = {
    category: q.get('category') ?? undefined,
    kept: Number(q.get('kept')) || undefined,
    about: q.get('about') || undefined,
  }
  return inside(at) ? at : undefined
}

const inside = (at: MemoryAt) => at.category !== undefined || !!at.kept || !!at.about

export function memoryAddress({ category, kept, about }: MemoryAt): string {
  const q = new URLSearchParams()
  if (category !== undefined) q.set('category', category)
  if (kept) q.set('kept', `${kept}`)
  if (about) q.set('about', about)
  return q.size ? `/memory?${q}` : '/memory'
}

const here = () => location.pathname + location.search

/** A step in the history that knows the address before it, for a way back inside the page (stepBack). */
const step = (address: string) => history.pushState({ from: here() }, '', address)

/** Goes back the way the person came when that is a step of Read, or was the address given; else does the other. */
export function stepBack(otherwise: () => void, only?: string) {
  const from: string | undefined = history.state?.from
  if (from && (!only || from === only)) history.back()
  else otherwise()
}

type At = {
  page: Page | null
  tab: Tab
  narrow: Narrow
  memory?: MemoryAt
  podcast?: string
  front?: string
  table?: string
  name?: number
}
const at = (): At => ({
  page: pageAt(),
  tab: tabAt(),
  narrow: narrowAt(),
  memory: memoryAt(),
  podcast: podcastAt(),
  front: frontAt(),
  table: tableAt(),
  name: nameAt(),
})

/** What is in place of the list and the article, following the address: a page and, in the library, which part, or the
 * memory. Back and Forward change it, and choosing one makes a step. onPlace gives back the list of a step come to
 * (usePlaceKept). */
export function usePage(onPlace: (place: Place) => void) {
  const [shown, setShown] = useState(at)
  const place = useRef(onPlace)
  useEffect(() => {
    place.current = onPlace
  })
  useEffect(() => {
    const back = (e: PopStateEvent) => {
      if (inSettings()) return
      setShown(at())
      const label = collectionAt()
      if (label) place.current({ show: 'all', label })
      else if (e.state?.place) place.current(e.state.place)
    }
    addEventListener('popstate', back)
    return () => removeEventListener('popstate', back)
  }, [])

  /** Shows what an address is of; instead takes the place of the step the person is on. */
  function show(to: Omit<At, 'tab' | 'narrow'> & { tab?: Tab; narrow?: Narrow }, address: string, instead = false) {
    setShown({ tab: 'recent', narrow: {}, ...to })
    if (inSettings()) return push(address)
    if (instead) history.replaceState(history.state, '', address)
    else if (here() !== address) step(address)
  }
  function go(to: Page | null) {
    if (to === '/podcasts') return goPodcast('')
    if (to === '/tables') return goTable('')
    if (to) return show({ page: to }, to)
    setShown({ page: null, tab: 'recent', narrow: {} })
    if (inSettings()) return push('/')
    // A list chosen from an article takes its step, so that Back is not on an article already left.
    if (history.state?.article) history.replaceState(null, '', '/')
    else if (location.pathname !== '/') step('/')
  }
  const goLibrary = (tab: Tab, instead?: boolean, narrow: Narrow = {}) =>
    show({ page: '/library', tab, narrow }, tabAddress(tab, narrow), instead)
  const goPodcast = (id: string, instead?: boolean) =>
    show({ page: '/podcasts', podcast: id }, podcastAddress(id), instead)
  const goFront = (id: string, instead?: boolean) => show({ page: '/fronts', front: id }, frontAddress(id), instead)
  const goTable = (id: string, instead?: boolean) => show({ page: '/tables', table: id }, tableAddress(id), instead)
  const goName = (id: number, instead?: boolean) => show({ page: '/atlas', name: id }, `/atlas/${id}`, instead)
  const goMemory = (to: MemoryAt, instead?: boolean) =>
    inside(to) ? show({ page: null, memory: to }, memoryAddress(to), instead) : goLibrary('kept', instead)
  /** Makes room for an article opened from a page: a step on the reader's own address, so Back is on the page. */
  function goArticle(id: number) {
    if (inSettings()) push('/')
    if (location.pathname !== '/') {
      if (history.state?.article) history.replaceState({ article: id }, '', '/')
      else history.pushState({ article: id }, '', '/')
    }
    setShown({ page: null, tab: 'recent', narrow: {} })
  }
  return { ...shown, go, goLibrary, goMemory, goPodcast, goFront, goTable, goName, goArticle }
}

/** Keeps the list shown in its step of the history, so that Back from a page is on that list and not on another. */
export function usePlaceKept(place: Place, shown: boolean, open?: number) {
  useEffect(() => {
    if (shown && !open && location.pathname === '/' && !history.state?.article)
      history.replaceState({ ...history.state, place }, '')
  }, [place, shown, open])
}

/** /?source=ID opens the reader on one source, all of its articles: Settings › Sources links there. A collection is
 * shown again when its page is loaded again. */
export function placeAt(): Place {
  const label = collectionAt() ?? (location.pathname === '/' && !location.search && history.state?.place?.label)
  if (label) return { show: 'all', label }
  const source = new URLSearchParams(location.search).get('source')
  return source ? { show: 'all', source } : { show: 'unread' }
}

/** /?item=ID is an article to open: the links Read puts in OpenTodo's tasks lead here. Read once, then dropped. */
export function takeItem(): number {
  const id = Number(new URLSearchParams(location.search).get('item'))
  if (id) history.replaceState(null, '', location.pathname)
  return id
}

/** /?watcher=ID is a watcher to show what it found: a touched notification leads here. Read once, then dropped. */
export function takeWatcher(): string {
  const id = new URLSearchParams(location.search).get('watcher') ?? ''
  if (id) history.replaceState(null, '', location.pathname)
  return id
}

/** /?source=ID come to while the reader is open, as a touched notification does, is a source to show. Read once, then
 * dropped; a step of the history that has its list is not one. */
export function takeSource(): string {
  const id = history.state?.place ? '' : (new URLSearchParams(location.search).get('source') ?? '')
  if (id) history.replaceState(null, '', location.pathname)
  return id
}

/** The address that opens an article in Read, as takeItem reads it. */
export const itemAddress = (id: number) => `${location.origin}/?item=${id}`

/** An open article is a step in the history, so Back (a phone's gesture, the Android app's) closes it. */
export function articleOpened(id: number) {
  if (history.state?.article) history.replaceState({ article: id }, '')
  else history.pushState({ article: id }, '')
}

/** Closes the article through the history when opening it made a step there, else at once. */
export function closeArticle(close: () => void) {
  if (history.state?.article) history.back()
  else close()
}

/** Calls close when Back leaves an article, and reopen when it comes to one. */
export function useArticleBack(close: () => void, reopen: (id: number) => void) {
  const again = useRef(reopen)
  useEffect(() => {
    again.current = reopen
  })
  useEffect(() => {
    const back = () => {
      if (inSettings()) return
      if (history.state?.article) again.current(history.state.article)
      else close()
    }
    addEventListener('popstate', back)
    return () => removeEventListener('popstate', back)
  }, [close])
}
