import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Device, Watcher } from '../api'
import { emptyReader } from '../reader/emptyReader'
import { App } from '../App'
import { en } from '../i18n/words'
import { WatcherDialog } from '../reader/WatcherDialog'
import { hurdle } from './device'

const KEY = 'BAEC' // any bytes: the browser of the test does not look
let devices: Device[]
let watchers: Watcher[]
const calls: { method: string; url: string; body?: unknown }[] = []

function server() {
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const body = init.body ? JSON.parse(String(init.body)) : undefined
    if (method !== 'GET') calls.push({ method, url, ...(body ? { body } : {}) })
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url.includes('show=listening')) return json({ items: [] })
    if (url === '/api/v1/push') return json({ key: KEY, devices })
    if (url === '/api/v1/push/device') {
      const device: Device = { id: 'd1', name: 'Linux', allowedAt: '2026-12-23T09:00:00Z', here: true }
      devices = [...devices, device]
      return json({ device })
    }
    if (url === '/api/v1/watchers' && method === 'GET') return json({ watchers })
    if (method === 'DELETE' || method === 'PATCH' || url === '/api/v1/push/test')
      return new Response(null, { status: 204 })
    return emptyReader(url, method) ?? json({})
  })
}

/** A browser with Web Push, where the person answers what the test says. */
function browser(answer: NotificationPermission) {
  let sub: object | null = null
  const unsubscribe = vi.fn(async () => {
    sub = null
    return true
  })
  const registration = {
    pushManager: {
      getSubscription: async () => sub,
      subscribe: async () =>
        (sub = {
          endpoint: 'https://push.test/1',
          options: {},
          toJSON: () => ({ keys: { p256dh: 'p', auth: 'a' } }),
          unsubscribe,
        }),
    },
  }
  const ask = vi.fn(async () => answer)
  vi.stubGlobal('PushManager', class {})
  vi.stubGlobal('Notification', { requestPermission: ask, permission: 'default' })
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: {
      ready: Promise.resolve(registration),
      getRegistration: async () => registration,
      addEventListener() {},
      removeEventListener() {},
    },
  })
  return { ask, unsubscribe }
}

beforeEach(() => {
  devices = [{ id: 'd2', name: 'iPhone', allowedAt: '2026-12-20T09:00:00Z', problem: '429' }]
  watchers = [{ id: 'w1', name: 'SQLite', words: 'sqlite', notify: false, new: 0 }]
  calls.length = 0
  server()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  Reflect.deleteProperty(navigator, 'serviceWorker')
  localStorage.clear()
  history.replaceState(null, '', '/')
})

function settings() {
  history.replaceState(null, '', '/settings/notifications')
  render(
    <App
      words={en}
      load={async () => ({ version: '1', demo: false, setup: false, me: { email: 'a@b.c', name: 'Ada' } })}
    />,
  )
}

const dialog = (watcher?: Watcher) =>
  render(
    <WatcherDialog
      words={en}
      watcher={watcher}
      typed="sqlite"
      demo={false}
      onClose={() => {}}
      onSaved={() => {}}
      onRemoved={() => {}}
    />,
  )

describe('the settings', () => {
  it('allows this device, tries it and turns it off', async () => {
    const { ask, unsubscribe } = browser('granted')
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    expect(here.getAttribute('aria-checked')).toBe('false')
    expect(screen.getByText(en.notifyCarried)).toBeTruthy()

    fireEvent.click(here)
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('true'))
    expect(ask).toHaveBeenCalledOnce()
    expect(calls).toEqual([
      {
        method: 'PUT',
        url: '/api/v1/push/device',
        body: { endpoint: 'https://push.test/1', p256dh: 'p', auth: 'a' },
      },
    ])

    fireEvent.click(screen.getByRole('button', { name: en.notifySend }))
    expect(await screen.findByText(en.notifyTried)).toBeTruthy()

    fireEvent.click(here)
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('false'))
    expect(calls.at(-1)).toEqual({ method: 'DELETE', url: '/api/v1/push/devices/d1' })
    expect(unsubscribe).toHaveBeenCalled()
  })

  it('says it when the person or the browser says no', async () => {
    browser('denied')
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    fireEvent.click(here)
    expect((await screen.findByRole('alert')).textContent).toBe(en.notifyBlocked)
    expect(here.getAttribute('aria-checked')).toBe('false')
    expect(calls).toEqual([])
  })

  it('switches a watcher, and removes another device', async () => {
    browser('granted')
    settings()
    fireEvent.click(await screen.findByRole('switch', { name: /SQLite/ }))
    expect(calls).toEqual([{ method: 'PATCH', url: '/api/v1/watchers/w1', body: { notify: true } }])
    expect(screen.getByText(new RegExp(en.notifyProblem))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.remove }))
    await waitFor(() => expect(screen.queryByText('iPhone')).toBeNull())
  })

  it('asks for this device when a watcher is the first to notify', async () => {
    devices = []
    const { ask } = browser('granted')
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    fireEvent.click(await screen.findByRole('switch', { name: /SQLite/ }))
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('true'))
    expect(ask).toHaveBeenCalledOnce()
    expect(calls.map((c) => c.url).sort()).toEqual(['/api/v1/push/device', '/api/v1/watchers/w1'])
  })

  it('says why a browser cannot', async () => {
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    expect(here).toHaveProperty('disabled', true)
    expect(screen.getByText(en.notifyHurdle(hurdle()!))).toBeTruthy()
  })
})

describe('the dialog', () => {
  it('asks the browser when ticked, and keeps it with the watcher', async () => {
    const { ask } = browser('granted')
    dialog()
    fireEvent.click(screen.getByRole('checkbox', { name: en.watcherNotify }))
    await waitFor(() => expect(calls.map((c) => c.url)).toEqual(['/api/v1/push/device']))
    expect(ask).toHaveBeenCalledOnce()
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(calls.at(-1)?.body).toMatchObject({ words: 'sqlite', notify: true }))
  })

  it('is off until ticked', async () => {
    const { ask } = browser('granted')
    dialog(watchers[0])
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(calls.at(-1)).toMatchObject({ method: 'PATCH', body: { notify: false } }))
    expect(ask).not.toHaveBeenCalled()
  })
})
