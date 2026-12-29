import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { en as words } from '../i18n/words'
import { refreshAppearance } from '../theme/appearance'
import { Keyboard } from './Keyboard'

let keys: Record<string, string[]> = {}
const looks = () => ({
  ...{ mode: 'light', light: 'builtin:opentodo-light', dark: 'builtin:opentodo-dark', accent: '', themes: [], keys },
})

beforeEach(async () => {
  keys = {}
  vi.stubGlobal('fetch', async (_: string, init?: RequestInit) => {
    if (init?.method === 'PATCH') keys = (JSON.parse(String(init.body)) as { keys: typeof keys }).keys
    return new Response(JSON.stringify(looks()), { headers: { 'Content-Type': 'application/json' } })
  })
  await refreshAppearance()
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

it('adds a key by pressing it, takes it from who had it, and goes back', async () => {
  const note = vi.fn()
  render(
    <Keyboard
      words={words}
      me={{ id: '1', name: 'A', email: 'a@b.c' } as never}
      demo={false}
      onNote={note}
      onFail={() => {}}
    />,
  )
  const add = (what: string) => fireEvent.click(screen.getByRole('button', { name: words.keyAdd(what) }))

  add(words.shortcuts.keep)
  expect(screen.getByRole('status').textContent).toBe(words.keyPress)
  fireEvent.keyDown(window, { key: 'ArrowRight', shiftKey: true })
  await waitFor(() => expect(keys).toEqual({ keep: ['s', 'Shift+→'] }))

  // x skips in a list, and a search is everywhere.
  add(words.shortcuts.search)
  fireEvent.keyDown(window, { key: 'x' })
  await waitFor(() => expect(keys.skip).toEqual([]))
  expect(note).toHaveBeenCalledWith(words.keyMoved('x', words.shortcuts.skip))

  // g waits for its letter, and Escape leaves everything as it is.
  add(words.shortcuts.goToday)
  fireEvent.keyDown(window, { key: 'g' })
  fireEvent.keyDown(window, { key: 'a' })
  await waitFor(() => expect(keys.goToday).toEqual(['g t', 'g a']))
  add(words.shortcuts.goToday)
  fireEvent.keyDown(window, { key: 'Escape' })
  expect(screen.queryByRole('status')).toBeNull()

  fireEvent.click(screen.getByRole('button', { name: words.keyRemove('s', words.shortcuts.keep) }))
  await waitFor(() => expect(keys.keep).toEqual(['Shift+→']))
  fireEvent.click(screen.getByRole('button', { name: words.keyReset }))
  await waitFor(() => expect(keys).toEqual({}))
})
