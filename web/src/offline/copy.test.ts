import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Refusal, type Item } from '../api'
import { placeOf, readOffline, sendReads, tellPlace, withReads } from './reads'

/** The browser's caches, as far as the copy uses them. */
function fakeCaches() {
  const all = new Map<string, Map<string, Response>>()
  const at = (r: string | Request) => (typeof r === 'string' ? r : new URL(r.url).pathname + new URL(r.url).search)
  const open = async (name: string) => {
    if (!all.has(name)) all.set(name, new Map())
    const c = all.get(name)!
    return {
      match: async (r: string | Request) => c.get(at(r))?.clone(),
      put: async (r: string | Request, res: Response) => void c.set(at(r), res),
      delete: async (r: string | Request) => c.delete(at(r)),
      keys: async () => [...c.keys()].map((k) => ({ url: `http://localhost${k}` })),
    }
  }
  return { all, api: { open, delete: async (name: string) => all.delete(name) } }
}

const image = '/api/v1/image?u=a&s=1'

async function setUp() {
  const caches = fakeCaches()
  vi.stubGlobal('caches', caches.api)
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: Object.assign(new EventTarget(), { controller: { postMessage: vi.fn() } }),
  })
  const calls: string[] = []
  const want = {
    articles: [{ id: 1, version: 'a' }],
    kept: [{ id: 7, version: 'k' }],
    sources: ['s1'],
  }
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}`)
    const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
    if (url === '/api/v1/offline') return json(want)
    if (url === '/api/v1/items/1') return json({ item: { id: 1, content: `<p>x</p><img src="${image}">` } })
    if (url === '/api/v1/items/3') return json({ item: { id: 3, content: 'Two lines […]', page: 'wanted' } })
    if (url === '/api/v1/items/2') return json({ error: { code: 'not_found', message: '' } }, 404)
    if (url === '/api/v1/memory/7')
      return json({ kept: { id: 7, content: '<img src="https://elsewhere.test/i.png">' } })
    if (url === '/api/v1/memory/categories') return json({ categories: [], unplaced: 1 })
    if (url === '/api/v1/labels') return json({ labels: [{ label: 'Home/Garden', unread: 0 }] })
    if (url === image) return new Response('12345', { headers: { 'Content-Type': 'image/png' } })
    return json({ items: [], kept: [] })
  })
  const copy = await import('./copy')
  const { renderHook, act } = await import('@testing-library/react')
  const hook = renderHook(
    ({ me }) => {
      copy.useCopy(me)
      return copy.useCopyState()
    },
    { initialProps: { me: true } },
  )
  const pass = async () => {
    copy.refreshCopy(0)
    await act(async () => void (await vi.advanceTimersByTimeAsync(50)))
  }
  return { caches, calls, want, copy, hook, pass, act }
}

beforeEach(() => {
  vi.resetModules()
  vi.useFakeTimers()
  localStorage.clear()
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('the copy on this device', () => {
  it('takes the articles with their images, the memory and the lists, once', async () => {
    const { calls, hook, pass, caches } = await setUp()
    await pass()
    expect(hook.result.current).toMatchObject({ articles: 2, working: false })
    expect([...caches.all.get('otr-images-1')!.keys()]).toEqual([image])
    expect(calls).toContain('GET /api/v1/items?show=unread&source=s1&order=chosen')
    expect(calls).toContain('GET /api/v1/memory?')
    expect(calls).toContain('GET /api/v1/memory?category=Home%2FGarden&pages=true')
    expect(calls.some((c) => c.startsWith('GET /api/v1/items?show=all&label=Home%2FGarden'))).toBe(true)
    calls.length = 0
    await pass()
    expect(calls).toEqual([
      'GET /api/v1/today?lang=en',
      'GET /api/v1/offline',
      'GET /api/v1/sources',
      'GET /api/v1/labels',
      'GET /api/v1/entities',
      'GET /api/v1/watchers',
      'GET /api/v1/items?show=unread',
      'GET /api/v1/items?show=recent',
      'GET /api/v1/items?show=toread',
      'GET /api/v1/items?show=unread&source=s1&order=chosen',
    ])
  })

  it('takes again what changed, and lets go of the rest after some days', async () => {
    const { calls, want, hook, pass, caches } = await setUp()
    await pass()
    calls.length = 0
    want.articles[0].version = 'b'
    await pass()
    expect(calls).toContain('GET /api/v1/items/1')
    expect(calls).not.toContain(`GET ${image}`)
    want.articles = []
    await pass()
    expect(hook.result.current.articles).toBe(2)
    vi.setSystemTime(Date.now() + 4 * 86_400_000)
    await pass()
    expect(hook.result.current.articles).toBe(1)
    expect(caches.all.get('otr-images-1')!.size).toBe(0)
  })

  it('looks again soon for an article the server is still reading whole', async () => {
    const { calls, want, pass, act } = await setUp()
    want.articles[0].id = 3
    await pass()
    calls.length = 0
    want.articles[0].version = 'whole'
    await act(async () => void (await vi.advanceTimersByTimeAsync(46_000)))
    expect(calls).toContain('GET /api/v1/items/3')
  })

  it('goes on past an article that is gone', async () => {
    const { want, hook, pass } = await setUp()
    want.articles.unshift({ id: 2, version: 'x' })
    await pass()
    expect(hook.result.current.articles).toBe(2)
  })

  it('writes nothing once signed out, and nothing while it is off', async () => {
    const { copy, calls, hook, pass, caches, act } = await setUp()
    await pass()
    await act(async () => copy.turnCopy(false))
    expect(caches.all.size).toBe(0)
    expect(hook.result.current).toMatchObject({ on: false, articles: 0 })
    calls.length = 0
    await pass()
    expect(calls).toEqual([])
    hook.rerender({ me: false })
    await act(async () => copy.turnCopy(true))
    await pass()
    expect(calls).toEqual([])
  })
})

describe('reading without a network', () => {
  it('tells the server later, and shows the article as read meanwhile', async () => {
    const off = new Refusal(0, 'offline', '')
    expect(readOffline(1, 'read', new Refusal(500, 'internal', ''))).toBe(false)
    expect(readOffline(1, 'read', off)).toBe(true)
    expect(readOffline(2, 'read', off)).toBe(true)
    expect(readOffline(2, 'started', off)).toBe(true)
    expect(readOffline(3, 'started', off)).toBe(false)
    expect(withReads([{ id: 1 }, { id: 2 }] as Item[]).map((i) => !!i.read)).toEqual([true, false])
    const calls: string[] = []
    vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
      calls.push(`${init.method} ${url} ${String(init.body)}`)
      return new Response(null, { status: 204 })
    })
    await sendReads()
    await sendReads()
    expect(calls).toEqual(['PATCH /api/v1/items/1 {"state":"read"}'])
  })

  it('keeps the place in an article until the server knows it', async () => {
    const calls: string[] = []
    let answer = () => Promise.reject(new TypeError('no network')) as Promise<Response>
    vi.stubGlobal('fetch', (url: string, init: RequestInit) => {
      calls.push(`${url} ${String(init.body)}`)
      return answer()
    })
    await expect(tellPlace(4, 120)).rejects.toThrow()
    await expect(tellPlace(5, 90)).rejects.toThrow()
    expect(placeOf({ id: 4, place: 7 } as Item)).toBe(120)
    calls.length = 0
    answer = async () => new Response(null, { status: calls[0].includes('/4 ') && calls.length === 1 ? 204 : 404 })
    await sendReads() // the second article is gone since: it is let go
    await sendReads()
    expect(calls).toEqual(['/api/v1/items/4 {"place":120}', '/api/v1/items/5 {"place":90}'])
    expect(placeOf({ id: 4, place: 7 } as Item)).toBe(7)
  })
})
