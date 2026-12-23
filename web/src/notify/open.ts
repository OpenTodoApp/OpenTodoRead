import { useEffect } from 'react'

// A notification touched leads to what its watcher found, at /?watcher=ID: the service worker opens that address, or
// says it to the window already open.

/** Goes there when the service worker says so. */
export function useNotificationTouched() {
  useEffect(() => {
    const on = (e: MessageEvent) => {
      const id = (e.data as { watcher?: unknown } | null)?.watcher
      if (typeof id !== 'string') return
      history.pushState(null, '', `/?watcher=${encodeURIComponent(id)}`)
      dispatchEvent(new PopStateEvent('popstate'))
    }
    navigator.serviceWorker?.addEventListener('message', on)
    return () => navigator.serviceWorker?.removeEventListener('message', on)
  }, [])
}
