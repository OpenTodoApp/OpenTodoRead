// Read's service worker: the app opens and reads without a network (OpenSpec change phone-offline).
// The app's files: the page and the icons from the network first, then the last copy; the hashed assets from the
// copy, as they never change. The reading data (the five, the lists, the articles opened, the memory, the sources): from the network
// first, and the last answer when there is none. Writes always go to the network. Signing out, or any answer that says
// the session is over, deletes the reading data from the device.
const SHELL = 'otr-shell-1'
const DATA = 'otr-data-1'
const READING = /^\/api\/v1\/(status|today|items|memory|routes|sources|labels|watchers|entities)(\/|$)/

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(SHELL).then((c) => c.addAll(['/', '/appearance.js', '/manifest.json', '/icon.svg'])))
  self.skipWaiting()
})

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== SHELL && k !== DATA).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  )
})

self.addEventListener('message', (e) => {
  if (e.data === 'forget') e.waitUntil(caches.delete(DATA))
})

self.addEventListener('fetch', (e) => {
  const req = e.request
  const url = new URL(req.url)
  if (req.method !== 'GET' || url.origin !== self.location.origin) return
  if (req.mode === 'navigate') e.respondWith(networkFirst(req, SHELL, '/'))
  else if (url.pathname.startsWith('/assets/')) e.respondWith(cacheFirst(req))
  else if (READING.test(url.pathname)) e.respondWith(networkFirst(req, DATA))
  else if (!url.pathname.startsWith('/api/') && url.pathname !== '/mcp') e.respondWith(networkFirst(req, SHELL))
})

async function networkFirst(req, name, fallback) {
  const cache = await caches.open(name)
  try {
    const res = await fetch(req)
    if (res.status === 401) await caches.delete(DATA)
    else if (res.ok) await cache.put(fallback ?? req, res.clone())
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
