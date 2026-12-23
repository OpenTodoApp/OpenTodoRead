import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it, vi } from 'vitest'

// The part of the service worker (public/sw.js) that shows, opens and renews, run on a worker of the test's own.
type Handler = (e: unknown) => void

function worker(open: { postMessage: (m: unknown) => void; focus: () => Promise<unknown> }[] = []) {
  const on: Record<string, Handler> = {}
  const shown: [string, NotificationOptions][] = []
  const opened: string[] = []
  const subscribed = { toJSON: () => ({ endpoint: 'https://push.test/new', keys: { p256dh: 'p', auth: 'a' } }) }
  const self = {
    addEventListener: (type: string, handler: Handler) => (on[type] = handler),
    registration: {
      showNotification: async (title: string, options: NotificationOptions) => void shown.push([title, options]),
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
  expect(shown[0][1]).toMatchObject({ body: 'Why SQLite (+2)', tag: 'w1', data: { watcher: 'w1' } })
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
  const notification = { close: vi.fn(), data: { watcher: 'w1' } }
  const closed = worker()
  await closed.say('notificationclick', { notification })
  expect(closed.opened).toEqual(['/?watcher=w1'])
  expect(notification.close).toHaveBeenCalled()

  const page = { postMessage: vi.fn(), focus: vi.fn(async () => undefined) }
  const open = worker([page])
  await open.say('notificationclick', { notification })
  expect(page.postMessage).toHaveBeenCalledWith({ watcher: 'w1' })
  expect(page.focus).toHaveBeenCalled()
  expect(open.opened).toEqual([])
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
