import { useSyncExternalStore } from 'react'
import { inApp } from '../appShell'

// Whether two fingers enlarge the whole page (spec design-system, "Zoom only when it is wanted"), as OpenTodo's "Allow
// pinch zoom" (its web/src/lib/touchZoom.ts): a choice of this device. Until the person chooses, a page in a browser
// zooms as any page, and Read as an app (the phone apps, or on the home screen) does not: there a pinch is an accident,
// and nothing on the screen says how to come back.

const key = 'otr.zoom'
const viewport = 'width=device-width, initial-scale=1, viewport-fit=cover'

const asApp = () =>
  inApp() ||
  (typeof matchMedia === 'function' && matchMedia('(display-mode: standalone)').matches) ||
  (navigator as { standalone?: boolean }).standalone === true

function read(): boolean {
  let kept: string | null = null
  try {
    kept = localStorage.getItem(key)
  } catch {
    /* not allowed: the usual */
  }
  return kept === null ? !asApp() : kept === 'on'
}

/** Both are needed: Safari ignores the viewport's word and follows `touch-action` (index.css, from data-no-zoom). */
function apply(allowed: boolean) {
  document.documentElement.toggleAttribute('data-no-zoom', !allowed)
  document
    .querySelector('meta[name="viewport"]')
    ?.setAttribute('content', allowed ? viewport : `${viewport}, maximum-scale=1, user-scalable=no`)
}

let now = read()
apply(now)
const watchers = new Set<() => void>()

function show(allowed: boolean) {
  now = allowed
  apply(now)
  for (const w of watchers) w()
}

export function setZoom(allowed: boolean) {
  show(allowed)
  try {
    localStorage.setItem(key, allowed ? 'on' : 'off')
  } catch {
    /* no room, or not allowed: it still applies until the app is closed */
  }
}

// Another window of Read on the same device.
addEventListener('storage', (e) => {
  if (e.key === key || e.key === null) show(read())
})

export function useZoom(): boolean {
  return useSyncExternalStore(
    (w) => {
      watchers.add(w)
      return () => watchers.delete(w)
    },
    () => now,
  )
}
