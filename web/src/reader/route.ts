import { useEffect, useState } from 'react'
import { inSettings, push } from '../settings/route'
import type { Place } from './place'

// The reader's addresses, in one place: the pages beside the list (/sources, /statistics, /routes, /galaxy, /explore, /listen), the place it opens on
// (/?source=ID or /?watcher=ID), an article to open (/?item=ID) and an open article as a step in the history, so Back closes it.
// Settings have their own (settings/route.ts) and lie over the reader: what is under them stays until they are left.

/** A page in place of the list and the article. */
export type Page = '/sources' | '/statistics' | '/routes' | '/galaxy' | '/explore' | '/listen'

export function pageAt(): Page | null {
  const at = location.pathname
  if (/^\/routes(\/\d+)?$/.test(at)) return '/routes'
  return at === '/sources' || at === '/statistics' || at === '/galaxy' || at === '/explore' || at === '/listen'
    ? at
    : null
}

/** The route shown, at /routes/ID. */
const routeAt = () => Number(location.pathname.match(/^\/routes\/(\d+)$/)?.[1]) || undefined

/** The page shown and, on the routes, which one; following the address: Back and Forward change it, and choosing one
 * makes a step. */
export function usePage(): [Page | null, (to: Page | null, route?: number) => void, number | undefined] {
  const [{ page, route }, setAt] = useState(() => ({ page: pageAt(), route: routeAt() }))
  useEffect(() => {
    const back = () => inSettings() || setAt({ page: pageAt(), route: routeAt() })
    addEventListener('popstate', back)
    return () => removeEventListener('popstate', back)
  }, [])
  function go(to: Page | null, route?: number) {
    setAt({ page: to, route })
    const address = route ? `${to}/${route}` : to
    if (inSettings()) return push(address ?? '/')
    if (address && location.pathname !== address) history.pushState(null, '', address)
    if (!to && pageAt()) history.replaceState(null, '', '/')
  }
  return [page, go, route]
}

/** /?source=ID opens the reader on one source, all of its articles: Settings › Sources links there. */
export function placeAt(): Place {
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

/** Calls close when Back leaves an article. */
export function useArticleBack(close: () => void) {
  useEffect(() => {
    const back = () => {
      if (!history.state?.article && !inSettings()) close()
    }
    addEventListener('popstate', back)
    return () => removeEventListener('popstate', back)
  }, [close])
}
