import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { useFollowed } from './useFollowed'

const out = () => {}
let unread = 1
let calls: string[] = []
let broken = ''
const later = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms))

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  unread = 1
  calls = []
  broken = ''
  vi.stubGlobal('fetch', async (url: string) => {
    calls.push(url)
    if (url === broken) return new Response('{}', { status: 500 })
    const all = {
      sources: [{ id: 's', unread }],
      labels: [],
      suggestions: [],
      entities: [],
      watchers: [],
      pins: [],
      apps: [],
    }
    return new Response(JSON.stringify(all), { status: 200 })
  })
})
afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

it('counts what arrives: every minute, on coming back to the app, and with a list just opened', async () => {
  const { result } = renderHook(() => useFollowed(out))
  await later(0)
  const count = () => result.current.sources[0].unread
  expect(count()).toBe(1)
  unread = 2
  await later(60_000)
  expect(count()).toBe(2)
  unread = 3
  await later(10_000)
  document.dispatchEvent(new Event('visibilitychange'))
  await later(0)
  expect(count()).toBe(3)
  unread = 4
  act(() => result.current.recount())
  await later(0)
  expect(count()).toBe(3) // read just now
  await later(6_000)
  calls = []
  act(() => result.current.recount())
  await later(0)
  expect(count()).toBe(4)
  expect(calls).toEqual(['/api/v1/sources'])
})

it('counts also when another part of the sidebar cannot be read', async () => {
  broken = '/api/v1/entities'
  const { result } = renderHook(() => useFollowed(out))
  await later(0)
  expect(result.current.sources).toHaveLength(1)
})
