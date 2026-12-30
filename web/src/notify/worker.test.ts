import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it, vi } from 'vitest'

// The part of the service worker (public/sw.js) that shows, opens and renews, run on a worker of the test's own.
type Handler = (e: unknown) => void

type Page = { postMessage: (m: unknown) => void; focus: () => Promise<unknown> }

function worker(open: Page[] = [], there: { data: unknown }[] = []) {
  const on: Record<string, Handler> = {}
  const shown: [string, NotificationOptions][] = []
  const opened: string[] = []
  const subscribed = { toJSON: () => ({ endpoint: 'https://push.test/new', keys: { p256dh: 'p', auth: 'a' } }) }
  const self = {
    addEventListener: (type: string, handler: Handler) => (on[type] = handler),
    registration: {
      showNotification: async (title: string, options: NotificationOptions) => void shown.push([title, options]),
      getNotifications: async () => there,
      pushManager: { subscribe: async () => subscribed },
    },
    clients: { matchAll: async () => open, openWindow: async (at: string) => void opened.push(at) },
  }
  const fetched = vi.fn(async () => new Response())
  const code = readFileSync(join(import.meta.dirname, '../../public/sw.js'), 'utf8')
  new Function('self', 'navigator', 'fetch', code)(self, { languages: ['de', 'it-IT', 'en'] }, fetched)
  const say = async (type: string, event: object) => {
    let work: unknown
    on[type]({ ...event, waitUntil: (w: unknown) => (work = w) })
    await work
  }
  return { say, shown, opened, fetched }
}

it('shows what a watcher found in place of its last notification', async () => {
  const { say, shown } = worker()
  await say('push', { data: { json: () => ({ watcher: 'w1', title: 'SQLite', body: 'Why SQLite (+2)' }) } })
  expect(shown[0][0]).toBe('SQLite')
  expect(shown[0][1]).toMatchObject({
    body: 'Why SQLite (+2)',
    tag: 'w1',
    renotify: true,
    data: { opens: '/?watcher=w1' },
  })
})

it('replaces a recent one quietly, and one that has been there for an hour as a new one', async () => {
  const minutesAgo = (n: number) => [{ data: { opens: '/?watcher=w1', at: Date.now() - n * 60_000 } }]
  const renotify = async (there: { data: unknown }[]) => {
    const { say, shown } = worker([], there)
    await say('push', { data: { json: () => ({ watcher: 'w1', title: 'SQLite', body: 'Again' }) } })
    return shown[0][1] as NotificationOptions & { renotify: boolean }
  }
  const recent = minutesAgo(5)
  expect(await renotify(recent)).toMatchObject({ renotify: false, data: recent[0].data })
  expect(await renotify(minutesAgo(61))).toMatchObject({ renotify: true })
})

it('tells the open pages that a test came', async () => {
  const page = { postMessage: vi.fn(), focus: vi.fn() }
  const { say } = worker([page])
  await say('push', { data: { json: () => ({}) } })
  expect(page.postMessage).toHaveBeenCalledWith('tried')
})

it('shows a test, and what it cannot read, in the person’s language', async () => {
  const { say, shown } = worker()
  await say('push', { data: { json: () => ({}) } })
  await say('push', { data: null })
  for (const [title, options] of shown) {
    expect(title).toBe('OpenTodo Read')
    expect(options.body).toBe('Le notifiche arrivano su questo dispositivo.')
  }
  expect(shown).toHaveLength(2)
})

it('opens what the watcher found, in the window already open if there is one', async () => {
  const notification = { close: vi.fn(), data: { opens: '/?watcher=w1' } }
  const closed = worker()
  await closed.say('notificationclick', { notification })
  expect(closed.opened).toEqual(['/?watcher=w1'])
  expect(notification.close).toHaveBeenCalled()

  const page = { postMessage: vi.fn(), focus: vi.fn(async () => undefined) }
  const open = worker([page])
  await open.say('notificationclick', { notification })
  expect(page.postMessage).toHaveBeenCalledWith({ touched: '/?watcher=w1' })
  expect(page.focus).toHaveBeenCalled()
  expect(open.opened).toEqual([])
})

it('opens the article, or the source when several came', async () => {
  const { say, shown } = worker()
  await say('push', { data: { json: () => ({ item: 7, title: 'Weekly', body: 'A story' }) } })
  await say('push', { data: { json: () => ({ source: 's1', title: 'Weekly', body: 'A story (+4)' }) } })
  expect(shown.map(([, o]) => [o.tag, (o.data as { opens: string }).opens])).toEqual([
    ['item-7', '/?item=7'],
    ['s1', '/?source=s1'],
  ])
})

it('opens a notification shown by the version before', async () => {
  const old = worker()
  await old.say('notificationclick', { notification: { close: vi.fn(), data: { watcher: 'w1' } } })
  expect(old.opened).toEqual(['/?watcher=w1'])
})

it('tells the server when the browser changes where it is notified', async () => {
  const { say, fetched } = worker()
  await say('pushsubscriptionchange', { oldSubscription: { options: {} } })
  expect(fetched).toHaveBeenCalledWith(
    '/api/v1/push/device',
    expect.objectContaining({
      method: 'PUT',
      body: JSON.stringify({ endpoint: 'https://push.test/new', p256dh: 'p', auth: 'a' }),
    }),
  )
})
