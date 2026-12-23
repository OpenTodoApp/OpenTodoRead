import { useEffect, useState } from 'react'

// A page left open runs the version it was opened with, while the server moves on (OpenSpec: shell, "A new version is
// ready"). The page names its code by content (/assets/index-….js): when the server's page names other code, there is a
// newer version. Nothing is asked of anyone but the server the page came from.

const EVERY = 15 * 60_000
/** Coming back to the page asks again, at most this often. */
const AT_MOST = 60_000

/** The code a page runs; undefined for one that is not a built app, such as the dev server's or a proxy's sign-in. */
const codeOf = (page: Document) =>
  page.querySelector('script[type="module"][src^="/assets/"]')?.getAttribute('src') ?? undefined

async function served(): Promise<string | undefined> {
  // no-store passes the service worker by (public/sw.js): its copy would say what the server had.
  const res = await fetch('/', { cache: 'no-store' })
  return res.ok ? codeOf(new DOMParser().parseFromString(await res.text(), 'text/html')) : undefined
}

/** The code the server has now when it is not what this page runs, and a way to put the news aside until the next. */
export function useNewer(): [newer: string | undefined, dismiss: () => void] {
  const [found, setFound] = useState<string>()
  const [dismissed, setDismissed] = useState<string>()

  useEffect(() => {
    const mine = codeOf(document)
    if (!mine) return
    let last = Date.now()
    let gone = false
    const look = () => {
      last = Date.now()
      served().then(
        (theirs) => {
          if (theirs && !gone) setFound(theirs === mine ? undefined : theirs)
        },
        () => {}, // no network: asked again later
      )
    }
    const back = () => {
      if (document.visibilityState === 'visible' && Date.now() - last >= AT_MOST) look()
    }
    const timer = setInterval(back, EVERY)
    document.addEventListener('visibilitychange', back)
    addEventListener('online', back)
    // A part of the app loaded when it is needed is gone from the server: another version took its place.
    addEventListener('vite:preloadError', look)
    return () => {
      gone = true
      clearInterval(timer)
      document.removeEventListener('visibilitychange', back)
      removeEventListener('online', back)
      removeEventListener('vite:preloadError', look)
    }
  }, [])

  return [found === dismissed ? undefined : found, () => setDismissed(found)]
}
