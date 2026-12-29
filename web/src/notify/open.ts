import { useEffect } from 'react'

// A notification touched leads to what its watcher found, at /?watcher=ID, to an article (/?item=ID) or to a source
// (/?source=ID): the service worker opens that address, or says it to the window already open.

/** Goes there when the service worker says so. */
export function useNotificationTouched() {
  useEffect(() => {
    const on = (e: MessageEvent) => {
      const at = (e.data as { touched?: unknown } | null)?.touched
      if (typeof at !== 'string' || !at.startsWith('/?')) return
      history.pushState(null, '', at)
      dispatchEvent(new PopStateEvent('popstate'))
    }
    navigator.serviceWorker?.addEventListener('message', on)
    return () => navigator.serviceWorker?.removeEventListener('message', on)
  }, [])
}
