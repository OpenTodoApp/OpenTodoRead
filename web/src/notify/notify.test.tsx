import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Device, Source, Watcher } from '../api'
import { emptyReader } from '../reader/emptyReader'
import { App } from '../App'
import { en } from '../i18n/words'
import { WatcherDialog } from '../reader/WatcherDialog'
import { hurdle } from './device'
import { takeSource } from '../reader/route'

const KEY = 'BAEC' // any bytes: the browser of the test does not look
let devices: Device[]
let watchers: Watcher[]
let sources: Source[]
/** What the browser does when the server sends a test, and what its service answers. */
let delivered: () => void
let refused: number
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
    if (url === '/api/v1/sources' && method === 'GET') return json({ sources, categories: [] })
    if (url === '/api/v1/push/test') {
      if (refused-- > 0) return new Response('{"error":{"code":"not_sent","message":"no"}}', { status: 502 })
      delivered()
    }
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
  const listening = new Set<(e: { data: unknown }) => void>()
  delivered = () => listening.forEach((on) => on({ data: 'tried' }))
  const registration = {
    update: async () => {},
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
      addEventListener: (_: string, on: (e: { data: unknown }) => void) => listening.add(on),
      removeEventListener: (_: string, on: (e: { data: unknown }) => void) => listening.delete(on),
    },
  })
  return { ask, unsubscribe }
}

beforeEach(() => {
  devices = [{ id: 'd2', name: 'iPhone', allowedAt: '2026-12-20T09:00:00Z', problem: '429' }]
  watchers = [{ id: 'w1', name: 'SQLite', words: 'sqlite', notify: false, new: 0 }]
  sources = [
    {
      id: 's1',
      name: 'Weekly',
      url: 'https://weekly.test/feed',
      kind: 'feed',
      unread: 0,
      health: 'ok',
      notify: false,
    },
  ] as unknown as Source[]
  calls.length = 0
  refused = 0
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
    expect(screen.getByText(en.notifyWay())).toBeTruthy()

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
    expect(await screen.findByText(en.notifyTried.arrived)).toBeTruthy()

    fireEvent.click(here)
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('false'))
    expect(calls.at(-1)).toEqual({ method: 'DELETE', url: '/api/v1/push/devices/d1' })
    expect(unsubscribe).toHaveBeenCalled()
  })

  const press = async () => {
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    fireEvent.click(here)
    fireEvent.click(await screen.findByRole('button', { name: en.notifySend }))
  }
  const sent = () => calls.map((c) => c.url)

  it('gives the browser a new address when a test does not arrive, and says so if that one is lost too', async () => {
    const { unsubscribe } = browser('granted')
    delivered = () => {}
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      await press()
      expect(await screen.findByText(en.notifyTried.sending)).toBeTruthy()
      for (let i = 0; i < 2; i++) await act(() => vi.advanceTimersByTimeAsync(10_500))
      expect(await screen.findByText(en.notifyTried.lost)).toBeTruthy()
    } finally {
      vi.useRealTimers()
    }
    expect(unsubscribe).toHaveBeenCalledOnce()
    const once = ['/api/v1/push/device', '/api/v1/push/test']
    expect(sent()).toEqual([...once, ...once])
  })

  it('tries a refused address once more with a new one', async () => {
    browser('granted')
    refused = 1
    await press()
    expect(await screen.findByText(en.notifyTried.arrived)).toBeTruthy()
  })

  it('never says a refused test was sent', async () => {
    browser('granted')
    refused = 2
    await press()
    expect((await screen.findByRole('alert')).textContent).toBe(en.notifyTried.refused)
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

  it('has a source notify, and stops it', async () => {
    browser('granted')
    settings()
    const add = await screen.findByRole('combobox', { name: en.notifyAddSource })
    fireEvent.change(add, { target: { value: 's1' } })
    const change = (notify: boolean) => ({
      method: 'POST',
      url: '/api/v1/sources/bulk',
      body: { ids: ['s1'], notify },
    })
    expect(calls).toEqual([change(true)])
    fireEvent.click(await screen.findByRole('switch', { name: /Weekly/ }))
    expect(calls.at(-1)).toEqual(change(false))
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

describe('in the phone app', () => {
  const agent = navigator.userAgent
  const as = (userAgent: string) =>
    Object.defineProperty(navigator, 'userAgent', { configurable: true, value: userAgent })
  afterEach(() => {
    as(agent)
    Reflect.deleteProperty(window, 'ReadApp')
  })

  /** An app that answers what the test says to each want, one it does not name with nothing. */
  function phone(answers: Record<string, string>, mark = 'OpenTodoRead/1.0 (Android) Notify/1') {
    as(`Mozilla/5.0 ${mark}`)
    const wants: string[] = []
    Object.assign(window, {
      ReadApp: {
        postMessage: (text: string) => {
          const m = JSON.parse(text) as { kind: string; want?: string }
          if (m.kind !== 'notify') return
          wants.push(m.want!)
          const detail = answers[m.want!]
          if (detail) queueMicrotask(() => dispatchEvent(new CustomEvent('read-notify', { detail })))
        },
      },
    })
    return wants
  }
  const turnOn = async () => {
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    fireEvent.click(here)
    return here
  }

  it('has the app ask the server, tries it and ends it', async () => {
    const wants = phone({ state: 'off', ask: 'granted', on: 'on', test: 'shown' })
    const here = await turnOn()
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('true'))
    expect(calls).toEqual([{ method: 'PUT', url: '/api/v1/push/device', body: { app: true } }])
    expect(screen.getByText(en.notifyWay('android'))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.notifySend }))
    expect(await screen.findByText(en.notifyTriedApp.arrived)).toBeTruthy()
    fireEvent.click(here)
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('false'))
    expect(wants).toEqual(['state', 'ask', 'on', 'test', 'off'])
  })

  it('says it when the phone says no, and tells the server nothing', async () => {
    phone({ state: 'off', ask: 'denied' })
    await turnOn()
    expect((await screen.findByRole('alert')).textContent).toBe(en.notifyBlockedApp)
    expect(calls).toEqual([])
  })

  it('keeps no device when the app cannot ask the server', async () => {
    phone({ state: 'off', ask: 'granted', on: 'failed' })
    await turnOn()
    expect((await screen.findByRole('alert')).textContent).toBe(en.notifyFailedApp)
    expect(calls.at(-1)).toEqual({ method: 'DELETE', url: '/api/v1/push/devices/d1' })
  })

  it('asks for an update of an app that does not know how', async () => {
    phone({}, 'OpenTodoRead/0.9 (Android)')
    settings()
    expect(await screen.findByText(en.notifyHurdle('app'))).toBeTruthy()
  })
})

it('takes the source of a notification from the address, once', () => {
  history.replaceState(null, '', '/?source=s1')
  expect(takeSource()).toBe('s1')
  expect(location.search).toBe('')
})
