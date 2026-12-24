import { useEffect, useState } from 'react'
import { slide } from './motion'

/** Where the app is: the reader, or a settings section (`/settings`, `/settings/<section>`), as OpenTodo's addresses. */
export type Route = { view: 'reader' } | { view: 'settings'; section?: string }

export function parse(path: string): Route {
  const m = /^\/settings(?:\/([a-z-]+))?\/?$/.exec(path)
  return m ? { view: 'settings', section: m[1] } : { view: 'reader' }
}

export function pathOf(r: Route): string {
  return r.view === 'reader' ? '/' : r.section ? `/settings/${r.section}` : '/settings'
}

/** Goes to an address of the app, keeping Back in the browser. */
export function push(path: string): void {
  history.pushState(null, '', path)
  dispatchEvent(new PopStateEvent('popstate'))
}

/** Goes to a route, keeping Back in the browser. */
export function go(r: Route): void {
  push(pathOf(r))
}

/** Whether the address is one of the settings: they lie over the reader, which stays as it was. */
export const inSettings = () => parse(location.pathname).view === 'settings'

/** How deep a route is: the reader, the settings, one section of them. Beside the list of sections, which stays, the
 * settings and a section are as deep. */
function depth(r: Route): number {
  if (r.view === 'reader') return 0
  return r.section && !(typeof matchMedia === 'function' && matchMedia(WIDE).matches) ? 2 : 1
}

export function useRoute(): Route {
  const [route, setRoute] = useState(() => parse(location.pathname))
  useEffect(() => {
    let shown = parse(location.pathname)
    const on = (e: PopStateEvent) => {
      const next = parse(location.pathname)
      // A swipe that the browser animates itself is not animated twice.
      const by = e.hasUAVisualTransition ? 0 : depth(next) - depth(shown)
      shown = next
      // The address again, not `next`: by the time a slide starts, there may be a newer one.
      slide(by, () => setRoute(parse(location.pathname)))
    }
    addEventListener('popstate', on)
    return () => removeEventListener('popstate', on)
  }, [])
  return route
}

/** From where the list of sections is beside a section. */
const WIDE = '(min-width: 64rem)'

/** Whether the screen is at least as wide as the query says; false where there is no matchMedia (tests). */
export function useWide(query = WIDE): boolean {
  const [wide, setWide] = useState(() => typeof matchMedia === 'function' && matchMedia(query).matches)
  useEffect(() => {
    if (typeof matchMedia !== 'function') return
    const m = matchMedia(query)
    const on = () => setWide(m.matches)
    m.addEventListener('change', on)
    return () => m.removeEventListener('change', on)
  }, [query])
  return wide
}
