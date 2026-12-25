import { afterEach, expect, it, vi } from 'vitest'
import { api } from './api'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

const said = (status: number, body: unknown) => () => Promise.resolve(new Response(JSON.stringify(body), { status }))
const refused = (status: number, code: string) => said(status, { error: { code, message: code } })
const lost = () => Promise.reject(new TypeError('no network'))

function answers(...list: (() => Promise<Response>)[]) {
  const fetched = vi.fn((_url: string, _init: RequestInit) => list.shift()!())
  vi.stubGlobal('fetch', fetched)
  return fetched
}

it('asks again until a slow AI is done, also after the network went', async () => {
  vi.useFakeTimers()
  const fetched = answers(
    said(202, { waiting: true }),
    lost,
    said(202, { waiting: true }),
    said(200, { summary: 'Short.' }),
  )
  const summary = api.summary(7, 'en')
  await vi.runAllTimersAsync()
  expect(await summary).toEqual({ summary: 'Short.' })
  expect(fetched).toHaveBeenCalledTimes(4)
  expect(new Set(fetched.mock.calls.map(([url, init]) => url + String(init.body))).size).toBe(1)
  expect((fetched.mock.calls[0][1].headers as Record<string, string>).Prefer).toBe('respond-async')
})

it('does not insist when there was no network to begin with, or the AI failed', async () => {
  answers(lost)
  await expect(api.summary(7, 'en')).rejects.toMatchObject({ code: 'offline' })
  answers(said(202, { waiting: true }), refused(504, 'ai_slow'))
  await expect(api.summary(7, 'en')).rejects.toMatchObject({ code: 'ai_slow' })
})
