import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Table } from '../api'
import { sampleTable, tablesServer } from './sample'
import { useTable } from './useTable'

type Sent = { [key: string]: unknown }
let sent: Sent[]
let answer: (() => Response | undefined) | undefined
let there: Table

beforeEach(() => {
  vi.useFakeTimers()
  sent = []
  answer = undefined
  there = sampleTable
  vi.stubGlobal('fetch', (url: string, init?: RequestInit) => {
    if (init?.method !== 'PATCH') return Promise.resolve(Response.json(there))
    sent.push(JSON.parse(String(init.body)) as Sent)
    const said = answer?.()
    return said ? Promise.resolve(said) : tablesServer(there)(url, init)
  })
})
afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms))
async function open() {
  const out = vi.fn()
  const { result, unmount } = renderHook(() => useTable('pompa', out))
  await wait(0)
  return { now: result, out, unmount }
}
const words = (t: Table | undefined, id: string) => t?.cards.find((c) => c.id === id)?.words

it('sends what was changed together, once, and undoes the writing of a note as one thing', async () => {
  const { now } = await open()
  act(() => now.current.change({ cards: [{ id: 'nota', words: 'U' }] }, 'words:nota'))
  act(() => now.current.change({ cards: [{ id: 'nota', words: 'Uno' }] }, 'words:nota'))
  expect(words(now.current.table, 'nota')).toBe('Uno')
  await wait(600)
  expect(sent).toEqual([{ cards: [{ id: 'nota', words: 'Uno' }] }])
  act(() => now.current.undo!())
  expect(words(now.current.table, 'nota')).toBe(words(sampleTable, 'nota'))
  expect(now.current.undo).toBeUndefined()
  act(() => now.current.redo!())
  expect(words(now.current.table, 'nota')).toBe('Uno')
})

it('keeps what the server did not get, says so, and sends it with what came after', async () => {
  const { now } = await open()
  answer = () => new Response('', { status: 503 })
  act(() => now.current.change({ name: 'Uno' }))
  await wait(600)
  expect(now.current.trouble).toBe('unsaved')
  act(() => now.current.change({ cards: [{ id: 'nota', x: 9 }] }))
  answer = undefined
  await wait(2500)
  expect(sent.at(-1)).toEqual({ name: 'Uno', cards: [{ id: 'nota', x: 9 }] })
  expect(now.current.trouble).toBeUndefined()
})

it('asks which text to keep when it was changed elsewhere, and loses nothing else', async () => {
  const { now } = await open()
  const mine = [{ words: 'Il mio' }]
  answer = () => Response.json({ error: { code: 'page_changed', message: '' } }, { status: 409 })
  act(() => now.current.change({ name: 'Nuovo', page: mine }))
  await wait(510)
  expect(now.current.trouble).toBe('page')
  answer = undefined
  await wait(600)
  expect(sent.at(-1)).toEqual({ name: 'Nuovo' })
  there = { ...sampleTable, page: [{ words: 'L’altro' }], pageN: 7 }
  await act(() => now.current.settle(true))
  await wait(600)
  expect(now.current.table?.page).toEqual(mine)
  expect(sent.at(-1)).toEqual({ page: mine, pageN: 7 })
})

it('sends what waits when it is left', async () => {
  const { now, unmount } = await open()
  act(() => now.current.change({ name: 'Ultimo' }))
  unmount()
  await wait(0)
  expect(sent).toEqual([{ name: 'Ultimo' }])
})

it('goes out when the person is no longer signed in, and says when the table is gone', async () => {
  const { now, out } = await open()
  answer = () => new Response('', { status: 404 })
  act(() => now.current.change({ name: 'A' }))
  await wait(600)
  expect(now.current.trouble).toBe('gone')
  answer = () => new Response('', { status: 401 })
  act(() => now.current.change({ name: 'B' }))
  await wait(600)
  expect(out).toHaveBeenCalled()
})
