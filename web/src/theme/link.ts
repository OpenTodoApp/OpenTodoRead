// A theme link opened on this server (/theme#t=…), as the library of open-todo.app makes them: the theme is in the part
// of the address that no browser sends. It is kept for this tab until the person has signed in, and read once.
const KEY = 'otr.theme-link'

/** At start: takes the link out of the address and goes to Appearance, which reads it. */
export function catchThemeLink(): void {
  if (!/^\/theme\/?$/.test(location.pathname)) return
  const payload = new URLSearchParams(location.hash.slice(1)).get('t')
  if (payload) sessionStorage.setItem(KEY, payload)
  history.replaceState(null, '', '/settings/appearance')
}

export function takeThemeLink(): string | null {
  const payload = sessionStorage.getItem(KEY)
  sessionStorage.removeItem(KEY)
  return payload
}
