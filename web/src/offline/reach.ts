import { useEffect, useSyncExternalStore } from 'react'

/** Whether what is on the screen comes from the server. When it does not, the service worker answers with the copy on
 * this device, and the person is told so (OpenSpec: shell, "Reading offline"). The browser knows only of the device's
 * network: a server that is off, or behind a VPN that is, shows in its answers. */
export type Reach = 'server' | 'no-network' | 'no-server'

/** What the service worker puts on an answer that is the device's copy (public/sw.js). */
const COPY = 'Otr-Copy'
const LOOK_AGAIN = 15_000

let silent = false
const listeners = new Set<() => void>()

function setSilent(now: boolean) {
  if (silent === now) return
  silent = now
  for (const l of listeners) l()
}

/** Takes note of how a request ended: with an answer, or with none. */
export const heard = (answer?: Response) => setSilent(!answer || answer.headers.has(COPY))

export const reach = (): Reach => (!navigator.onLine ? 'no-network' : silent ? 'no-server' : 'server')

export function onReach(changed: () => void) {
  // A network that is back is given the benefit of the doubt: the next request says.
  const online = () => {
    silent = false
    changed()
  }
  listeners.add(changed)
  addEventListener('online', online)
  addEventListener('offline', changed)
  return () => {
    listeners.delete(changed)
    removeEventListener('online', online)
    removeEventListener('offline', changed)
  }
}

/** Asked past every copy. */
const look = () => fetch('/api/v1/status', { cache: 'no-store' }).then(heard, () => heard())

/** What the person is reading from; while the server is silent it is asked again now and then. */
export function useReach(): Reach {
  const now = useSyncExternalStore(onReach, reach)
  useEffect(() => {
    if (now !== 'no-server') return
    const again = () => document.visibilityState === 'visible' && void look()
    const t = setInterval(again, LOOK_AGAIN)
    document.addEventListener('visibilitychange', again)
    return () => {
      clearInterval(t)
      document.removeEventListener('visibilitychange', again)
    }
  }, [now])
  return now
}
