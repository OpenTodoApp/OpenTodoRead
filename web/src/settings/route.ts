import { useEffect, useState } from 'react'

/** Where the app is: the reader, or a settings section (`/settings`, `/settings/<section>`), as OpenTodo's addresses. */
export type Route = { view: 'reader' } | { view: 'settings'; section?: string }

export function parse(path: string): Route {
  const m = /^\/settings(?:\/([a-z-]+))?\/?$/.exec(path)
  return m ? { view: 'settings', section: m[1] } : { view: 'reader' }
}

export function pathOf(r: Route): string {
  return r.view === 'reader' ? '/' : r.section ? `/settings/${r.section}` : '/settings'
}

/** Goes to a route, keeping Back in the browser. */
export function go(r: Route, replace = false): void {
  if (replace) history.replaceState(null, '', pathOf(r))
  else history.pushState(null, '', pathOf(r))
  dispatchEvent(new PopStateEvent('popstate'))
}

export function useRoute(): Route {
  const [route, setRoute] = useState(() => parse(location.pathname))
  useEffect(() => {
    const on = () => setRoute(parse(location.pathname))
    addEventListener('popstate', on)
    return () => removeEventListener('popstate', on)
  }, [])
  return route
}

/** Whether the screen is at least as wide as the query says; false where there is no matchMedia (tests). */
export function useWide(query = '(min-width: 64rem)'): boolean {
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
