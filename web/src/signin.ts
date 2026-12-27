import { useEffect, useState } from 'react'
import { inApp } from './appShell'
import type { Words } from './i18n/words'

// Signing in with the owner's provider (OpenSpec: accounts). It is a trip of the whole page: to the server, to the
// provider and back, where `signin` in the address says how it ended, unless it signed in.

export const START = '/api/v1/oidc/start'

/** Whether this page can make the trip: the phone apps make it in the system's browser, and say that they can. */
export const canSignIn = () => !inApp() || / SignIn\/1\b/.test(navigator.userAgent)

/** Whether the provider can be connected here: that trip belongs to this page's session, so not in the phone apps. */
export const canConnect = () => !inApp()

export type Ended = keyof Words['ssoEnded']

/** How the trip ended, once: the address forgets it, so that loading the page again does not say it again. */
export function useEnded(words: Words): Ended | undefined {
  const [ended] = useState(() => {
    const said = new URLSearchParams(location.search).get('signin') ?? ''
    return Object.hasOwn(words.ssoEnded, said) ? (said as Ended) : undefined
  })
  useEffect(() => {
    const at = new URL(location.href)
    if (!at.searchParams.has('signin')) return
    at.searchParams.delete('signin')
    history.replaceState(history.state, '', at)
  }, [])
  return ended
}
