import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { WebNote } from '../reader/ListNotes'
import { WatcherDialog } from '../reader/WatcherDialog'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
const nothing = () => {}
const watcher = { id: 'w1', name: 'SQLite', words: 'sqlite', notify: false, new: 0 }

/** A server with or without a search engine; what it is asked to change is in the list it gives back. */
function serve(ready: boolean, refuse = '') {
  const sent: unknown[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    if (url.endsWith('/discover/engine')) return json({ engine: '', hasKey: false, ready })
    if (init.method !== 'POST' && init.method !== 'PATCH') return json({})
    sent.push(JSON.parse(String(init.body)))
    if (refuse) return json({ error: { code: refuse, message: 'no' } }, 400)
    return init.method === 'POST' ? json({ watcher: { ...watcher, web: true } }) : new Response(null, { status: 204 })
  })
  return sent
}

it('makes a watcher that looks on the web, in the language of the app', async () => {
  const sent = serve(true)
  const saved = vi.fn<(w: unknown) => void>()
  render(
    <WatcherDialog words={en} typed="sqlite" web demo={false} onClose={nothing} onSaved={saved} onRemoved={nothing} />,
  )
  expect(screen.getByRole<HTMLInputElement>('checkbox', { name: en.watcherWeb }).checked).toBe(true)
  fireEvent.click(screen.getByText(en.save))
  await waitFor(() => expect(saved).toHaveBeenCalled())
  expect(sent).toMatchObject([{ words: 'sqlite', web: true, lang: 'en' }])
  expect(saved.mock.calls[0][0]).toMatchObject({ web: true, webNow: true })
})

it('asks for a search engine when there is none, and unticks when none is given', async () => {
  serve(false)
  render(
    <WatcherDialog words={en} watcher={watcher} demo={false} onClose={nothing} onSaved={nothing} onRemoved={nothing} />,
  )
  const box = screen.getByRole<HTMLInputElement>('checkbox', { name: en.watcherWeb })
  fireEvent.click(box)
  await screen.findByLabelText(en.apiKey)
  expect(box.checked).toBe(true)
  const closes = screen.getAllByRole('button', { name: en.close })
  fireEvent.click(closes[closes.length - 1])
  await waitFor(() => expect(box.checked).toBe(false))
})

it('says in words why the server refused', async () => {
  serve(true, 'web_words')
  render(
    <WatcherDialog
      words={en}
      watcher={{ ...watcher, web: true }}
      demo={false}
      onClose={nothing}
      onSaved={nothing}
      onRemoved={nothing}
    />,
  )
  fireEvent.click(screen.getByText(en.save))
  await screen.findByText(en.find.problem.web_words)
})

it('has no web on the demo', () => {
  serve(true)
  render(<WatcherDialog words={en} watcher={watcher} demo onClose={nothing} onSaved={nothing} onRemoved={nothing} />)
  expect(screen.queryByText(en.watcherWeb)).toBeNull()
})

it('says over the list what the web is doing, and nothing when all is well', () => {
  const engine = vi.fn<() => void>()
  const show = (more: object) => <WebNote words={en} watcher={{ ...watcher, ...more }} onEngine={engine} />
  const { container, rerender } = render(show({ web: true }))
  expect(container.innerHTML).toBe('')
  rerender(show({ web: true, webNow: true }))
  screen.getByText(en.watcherWebNow)
  rerender(show({ web: true, webProblem: 'engine_key' }))
  fireEvent.click(screen.getByText(en.find.change))
  expect(engine).toHaveBeenCalled()
})
