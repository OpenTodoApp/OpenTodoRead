// Read's service worker: the app opens and reads without a network (OpenSpec: shell, "Reading offline").
// The app's files: the page and the icons from the network first, then the last copy; the hashed assets from the
// copy, as they never change. The reading data (the five, the lists, the articles opened, the memory, the sources, the pins): from the
// network first, and the last answer when there is none, marked as a copy for the page to say so (web/src/offline/reach.ts). Writes always go to the network. Signing out, or any answer that says
// the session is over, deletes the reading data from the device.
const SHELL = 'otr-shell-1'
const DATA = 'otr-data-1'
// The images of the articles kept on the device: the app puts them there (web/src/offline/copy.ts).
const IMAGES = 'otr-images-1'
// The sounds made of articles: the app puts and plays them (web/src/offline/sounds.ts).
const SOUNDS = 'otr-sounds-1'
const READING = /^\/api\/v1\/(status|today|fronts|items|memory|routes|sources|pins|labels|watchers|entities)(\/|$)/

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
      .then((keys) =>
        Promise.all(keys.filter((k) => ![SHELL, DATA, IMAGES, SOUNDS].includes(k)).map((k) => caches.delete(k))),
      )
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
  // Asked past every copy: what the server has now (web/src/update/useNewer.ts).
  if (req.cache === 'no-store') return
  // A shared collection's feed opened in a tab, or a download, is not the app's page.
  if (req.mode === 'navigate' && /^\/(feed|api|shared)\//.test(url.pathname)) return
  // An episode's sound is read in parts, for hours: the browser's own to load, and never kept.
  if (url.pathname.startsWith('/api/v1/items/') && url.pathname.endsWith('/audio')) return
  // The file an article came from is up to 50 MB, and its pages are drawn as they arrive: not kept either.
  if (/^\/api\/v1\/items\/\d+\/file$/.test(url.pathname)) return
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

// A watcher found something, on a server that this browser was allowed by (OpenSpec: watchers). What comes is encrypted by
// that server for this browser. Browsers ask that every message is shown, so this one always is. One of the same
// watcher takes the place of the last: quietly just after it, and as a new one once that has been there for an hour, or
// what a computer keeps in its list for days would hide every later one.
const QUIET = 3_600_000
self.addEventListener('push', (e) => {
  let m = {}
  try {
    m = e.data.json()
  } catch {
    // Shown as a test: better than the browser's own "updated in the background".
  }
  e.waitUntil(m.watcher || m.item || m.source ? found(m) : tried())
})

// What a watcher found, a new article of a source, or several of one: each takes the place of its last. The tags are the
// server's (messageOf in internal/server/push.go) and the reader's (articleTag in src/notify/device.ts).
async function found(m) {
  const tag = m.watcher || (m.item ? `item-${m.item}` : m.source)
  const opens = m.watcher ? { watcher: m.watcher } : m.item ? { item: m.item } : { source: m.source }
  const [last] = await self.registration.getNotifications({ tag }).catch(() => [])
  const at = last?.data?.at
  const quiet = Date.now() - at < QUIET
  await self.registration.showNotification(m.title || 'OpenTodo Read', {
    body: m.body,
    tag,
    renotify: !quiet,
    icon: '/icon-192.png',
    badge: '/badge-96.png',
    data: { opens: `/?${new URLSearchParams(opens)}`, at: quiet ? at : Date.now() },
  })
}

// A test is always a new notification, and the settings are told that it came (web/src/notify/device.ts).
async function tried() {
  const says = {
    en: 'Notifications arrive on this device.',
    it: 'Le notifiche arrivano su questo dispositivo.',
    uk: 'Сповіщення надходять на цей пристрій.',
    ru: 'Уведомления приходят на это устройство.',
  }
  const spoken = (navigator.languages ?? [navigator.language]).map((l) => l.slice(0, 2)).find((l) => l in says)
  await self.registration.showNotification('OpenTodo Read', {
    body: says[spoken ?? 'en'],
    icon: '/icon-192.png',
    badge: '/badge-96.png',
  })
  for (const w of await self.clients.matchAll({ type: 'window', includeUncontrolled: true })) w.postMessage('tried')
}

// Touched, it opens what it is about: in the window already open, or in a new one.
self.addEventListener('notificationclick', (e) => {
  e.notification.close()
  const { opens, watcher } = e.notification.data ?? {}
  // One shown before an update of Read names its watcher.
  const touched = opens ?? (watcher && `/?watcher=${encodeURIComponent(watcher)}`)
  e.waitUntil(
    self.clients.matchAll({ type: 'window' }).then((open) => {
      if (!open.length) return self.clients.openWindow(touched ?? '/')
      if (touched) open[0].postMessage({ touched })
      return open[0].focus()
    }),
  )
})

// The browser changed where it is notified: the server is told at once, or notifications would stop until Read is opened.
self.addEventListener('pushsubscriptionchange', (e) => {
  const again = async () => {
    const sub = e.newSubscription ?? (await self.registration.pushManager.subscribe(e.oldSubscription.options))
    const { endpoint, keys } = sub.toJSON()
    await fetch('/api/v1/push/device', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ endpoint, p256dh: keys.p256dh, auth: keys.auth }),
    })
  }
  e.waitUntil(again())
})

const forget = () => Promise.all([DATA, IMAGES, SOUNDS].map((name) => caches.delete(name)))

async function networkFirst(req, name, fallback) {
  const cache = await caches.open(name)
  try {
    const res = await fetch(req)
    if (res.status === 401) await forget()
    else if (res.ok) await cache.put(fallback ?? req, res.clone()).catch(() => {}) // no room: read it all the same
    return res
  } catch (err) {
    const copy = await cache.match(fallback ?? req)
    if (!copy) throw err
    if (name !== DATA) return copy
    const headers = new Headers(copy.headers)
    headers.set('Otr-Copy', '1')
    return new Response(copy.body, { status: copy.status, headers })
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
