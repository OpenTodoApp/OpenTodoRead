import { afterEach, expect, test, vi } from 'vitest'
import type { Item, Today } from './api'
import { feel, tellApp, todayForApp } from './appShell'

const item = (id: number, read = false) =>
  ({ id, title: `Title ${id}`, source: 'Il Post', sourceId: 's', url: '', summary: '', published: '', read }) as Item

afterEach(() => {
  delete window.ReadApp
  delete window.webkit
})

test('the five go to the app with what is read of them now', () => {
  const today = {
    picks: [
      { ...item(1), why: '', signals: [], minutes: 4 },
      { ...item(2), why: '', signals: [] },
    ],
  } as unknown as Today
  expect(todayForApp(today, [item(1, true), item(2)])).toEqual({
    v: 1,
    kind: 'today',
    picks: [
      { id: 1, title: 'Title 1', source: 'Il Post', minutes: 4, read: true },
      { id: 2, title: 'Title 2', source: 'Il Post', read: false },
    ],
  })
  expect(todayForApp(null, [])).toBeNull()
})

test('Android gets text, iOS an object, a browser nothing', () => {
  const android = { postMessage: vi.fn() }
  window.ReadApp = android
  tellApp({ v: 1, kind: 'signed-out' })
  expect(android.postMessage).toHaveBeenCalledWith('{"v":1,"kind":"signed-out"}')
  delete window.ReadApp
  const ios = { postMessage: vi.fn() }
  window.webkit = { messageHandlers: { readApp: ios } }
  tellApp({ v: 1, kind: 'signed-out' })
  expect(ios.postMessage).toHaveBeenCalledWith({ v: 1, kind: 'signed-out' })
  delete window.webkit
  expect(() => tellApp({ v: 1, kind: 'signed-out' })).not.toThrow()
})

test('feel asks the app for its haptics inside one, and vibrates briefly in a browser that can', () => {
  const sent: unknown[] = []
  window.ReadApp = { postMessage: (m) => sent.push(m) }
  feel('success')
  expect(sent).toEqual([JSON.stringify({ v: 1, kind: 'haptic', feel: 'success' })])
  delete window.ReadApp
  const buzz: number[] = []
  Object.defineProperty(navigator, 'vibrate', { value: (ms: number) => buzz.push(ms) > 0, configurable: true })
  feel('tick')
  expect(buzz).toEqual([8])
})
