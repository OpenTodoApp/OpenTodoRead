// Read's service worker: the app opens and reads without a network (OpenSpec: shell, "Reading offline").
// The app's files: the page and the icons from the network first, then the last copy; the hashed assets from the
// copy, as they never change. The reading data (the five, the lists, the articles opened, the memory, the sources): from the network
// first, and the last answer when there is none. Writes always go to the network. Signing out, or any answer that says
// the session is over, deletes the reading data from the device.
const SHELL = 'otr-shell-1'
const DATA = 'otr-data-1'
// The images of the articles kept on the device: the app puts them there (web/src/offline/copy.ts).
const IMAGES = 'otr-images-1'
const READING = /^\/api\/v1\/(status|today|items|memory|routes|sources|labels|watchers|entities)(\/|$)/

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(SHELL).then((c) => c.addAll(['/', '/appearance.js', '/manifest.json', '/icon.svg'])))
  // Changes never pass here, where the browser lets them skip it: one sent while the page closes, such as where an
  // episode was left, would be lost on the way.
  e.addRoutes?.({ condition: { requestMethod: 'PATCH' }, source: 'network' })?.catch(() => {})
  self.skipWaiting()
})

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => ![SHELL, DATA, IMAGES].includes(k)).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  )
})

self.addEventListener('message', (e) => {
  if (e.data === 'forget') e.waitUntil(forget())
})

self.addEventListener('fetch', (e) => {
  const req = e.request
  const url = new URL(req.url)
  if (req.method !== 'GET' || url.origin !== self.location.origin) return
  // A shared collection's feed opened in a tab, or a download, is not the app's page.
  if (req.mode === 'navigate' && /^\/(feed|api)\//.test(url.pathname)) return
  // An episode's sound is read in parts, for hours: the browser's own to load, and never kept.
  if (url.pathname.startsWith('/api/v1/items/') && url.pathname.endsWith('/audio')) return
  if (req.mode === 'navigate') e.respondWith(networkFirst(req, SHELL, '/'))
  else if (url.pathname.startsWith('/assets/')) e.respondWith(cacheFirst(req))
  else if (url.pathname === '/api/v1/image')
    e.respondWith(
      caches
        .open(IMAGES)
        .then((c) => c.match(req))
        .then((copy) => copy ?? fetch(req)),
    )
  else if (READING.test(url.pathname)) e.respondWith(networkFirst(req, DATA))
  else if (!url.pathname.startsWith('/api/') && url.pathname !== '/mcp') e.respondWith(networkFirst(req, SHELL))
})

const forget = () => Promise.all([caches.delete(DATA), caches.delete(IMAGES)])

async function networkFirst(req, name, fallback) {
  const cache = await caches.open(name)
  try {
    const res = await fetch(req)
    if (res.status === 401) await forget()
    else if (res.ok) await cache.put(fallback ?? req, res.clone()).catch(() => {}) // no room: read it all the same
    return res
  } catch (err) {
    const copy = await cache.match(fallback ?? req)
    if (copy) return copy
    throw err
  }
}

async function cacheFirst(req) {
  const cache = await caches.open(SHELL)
  const copy = await cache.match(req)
  if (copy) return copy
  const res = await fetch(req)
  if (res.ok) await cache.put(req, res.clone())
  return res
}
