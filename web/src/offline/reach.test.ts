import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, expect, it, vi } from 'vitest'
import { api } from '../api'
import { onReach, reach } from './reach'

const fromServer = () => Promise.resolve(new Response('{"labels":[]}'))
const fromCopy = () => Promise.resolve(new Response('{"labels":[]}', { headers: { 'Otr-Copy': '1' } }))
const nothing = () => Promise.reject(new TypeError('no answer'))

afterEach(async () => {
  vi.stubGlobal('fetch', fromServer)
  await api.labels()
  vi.unstubAllGlobals()
})

it('knows that the server is silent from the answers, though the device has a network', async () => {
  const changed = vi.fn()
  const stop = onReach(changed)
  vi.stubGlobal('fetch', fromCopy)
  await api.labels()
  expect(reach()).toBe('no-server')
  vi.stubGlobal('fetch', fromServer)
  await api.labels()
  expect(reach()).toBe('server')
  vi.stubGlobal('fetch', nothing)
  await expect(api.labels()).rejects.toMatchObject({ code: 'offline' })
  expect(reach()).toBe('no-server')
  expect(changed).toHaveBeenCalledTimes(3)
  stop()
})

it('says that the device has no network when it has none, and believes one that is back', async () => {
  const stop = onReach(() => {})
  vi.stubGlobal('fetch', nothing)
  await api.labels().catch(() => {})
  const network = vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
  expect(reach()).toBe('no-network')
  network.mockRestore()
  dispatchEvent(new Event('online'))
  expect(reach()).toBe('server')
  stop()
})

// The part of the service worker (public/sw.js) that answers, run on a worker of the test's own.
function worker(fetched: () => Promise<Response>) {
  const on: Record<string, (e: unknown) => void> = {}
  const kept = new Map<string, Response>()
  const cache = {
    match: async (r: Request) => kept.get(r.url)?.clone(),
    put: async (r: Request, answer: Response) => void kept.set(r.url, answer),
  }
  const self = {
    addEventListener: (type: string, handler: (e: unknown) => void) => (on[type] = handler),
    location: { origin: 'https://read.test' },
  }
  const code = readFileSync(join(import.meta.dirname, '../../public/sw.js'), 'utf8')
  new Function('self', 'caches', 'fetch', code)(self, { open: async () => cache }, () => fetched())
  return async (path: string) => {
    let answer: Promise<Response> | undefined
    const request = new Request(`https://read.test${path}`)
    on.fetch({ request, respondWith: (r: Promise<Response>) => (answer = r) })
    return answer
  }
}

it('keeps the pins with the reading data, and marks what it gives from the device', async () => {
  let answers = () => Promise.resolve(new Response('{"pins":[1]}', { headers: { 'Content-Type': 'application/json' } }))
  const ask = worker(() => answers())
  expect((await ask('/api/v1/pins'))?.headers.has('Otr-Copy')).toBe(false)
  answers = nothing
  const copy = await ask('/api/v1/pins')
  expect(copy?.headers.get('Otr-Copy')).toBe('1')
  expect(copy?.headers.get('Content-Type')).toBe('application/json')
  expect(await copy?.json()).toEqual({ pins: [1] })
})
