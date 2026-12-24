import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { Today } from './Today'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

/** A server that keeps the request and answers for the AI; calls are what the page asked it. */
function serve({ ai = true, prompt = 'products', by = 'ai', onToday = () => {} } = {}) {
  const calls: string[] = []
  let saved = prompt
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init?: RequestInit) => {
      const method = init?.method ?? 'GET'
      if (method !== 'GET') calls.push(`${method} ${url.split('?')[0]} ${init?.body ?? ''}`.trim())
      const answer = () => {
        if (url === '/api/v1/today/how')
          return { signals: [], learned: [{ sourceId: 's', source: 'News', weight: 0, more: 2, less: 1, effect: 0.5 }] }
        if (url === '/api/v1/today/prompt/try')
          return {
            picks: [
              { id: 1, title: 'What not to build', source: 'Notes', why: 'made by builders', now: false },
              { id: 2, title: 'Prices', source: 'Notes', why: 'real numbers', now: true },
            ],
            leaving: [{ id: 3, title: 'Funding', source: 'News' }],
          }
        if (url === '/api/v1/today/prompt/draft') return { prompt: 'products, by builders' }
        if (url.startsWith('/api/v1/today/again')) return { picks: [], by, note: 'The AI did not answer.' }
        if (method === 'PUT') saved = JSON.parse(String(init?.body)).prompt
        return { prompt: saved, ai }
      }
      return new Response(JSON.stringify(answer()), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }),
  )
  render(
    <Today
      words={en}
      me={{ email: 'a@example.com', name: 'Ada' }}
      demo={false}
      onNote={() => {}}
      onFail={() => {}}
      onToday={onToday}
    />,
  )
  return calls
}
const field = async () => (await screen.findByLabelText(en.pickPrompt)) as HTMLTextAreaElement
const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

describe('what a person asks of the AI for their five', () => {
  it('shows what a request would choose, saves nothing until it is used, then makes them today’s', async () => {
    const onToday = vi.fn()
    const calls = serve({ onToday })
    fireEvent.change(await field(), { target: { value: 'how products are made' } })
    press(en.tryWords)
    expect(await screen.findByText('What not to build')).toBeTruthy()
    expect(screen.getByText('made by builders')).toBeTruthy()
    expect(screen.getByText(en.triedChanged(1))).toBeTruthy()
    expect(screen.getByText(/Funding/)).toBeTruthy()
    expect(calls.some((c) => c.startsWith('PUT'))).toBe(false)
    // One place to decide while the result is there: no save bar over it.
    expect(screen.queryByText(en.unsaved)).toBeNull()
    expect(screen.getByRole('button', { name: en.useTomorrow })).toBeTruthy()
    press(en.useToday)
    expect(await screen.findByText(en.useTodayDone)).toBeTruthy()
    expect(calls.slice(-2)).toEqual([
      'PUT /api/v1/today/prompt {"prompt":"how products are made"}',
      'POST /api/v1/today/again',
    ])
    expect(screen.queryByText(en.unsaved)).toBeNull()
    press(en.seeFive)
    expect(onToday).toHaveBeenCalled()
  })

  it('puts the version rewritten from the thumbs in the field, to change or to undo', async () => {
    const calls = serve()
    await field()
    fireEvent.click(await screen.findByRole('button', { name: new RegExp(en.addThumbs) }))
    await waitFor(async () => expect((await field()).value).toBe('products, by builders'))
    expect(screen.getByText(en.thumbsAdded(3))).toBeTruthy()
    fireEvent.change(await field(), { target: { value: 'products, by builders. No news' } })
    expect((await field()).value).toBe('products, by builders. No news')
    press(en.undo)
    expect((await field()).value).toBe('products')
    expect(calls.some((c) => c.startsWith('PUT'))).toBe(false)
  })

  it('forgets what was tried when the words change, and says why the AI did not choose', async () => {
    serve({ by: 'rules' })
    await field()
    press(en.tryWords)
    await screen.findByText('What not to build')
    press(en.useToday)
    expect(await screen.findByText('The AI did not answer.')).toBeTruthy()
    fireEvent.change(await field(), { target: { value: 'other' } })
    expect(screen.queryByText('What not to build')).toBeNull()
  })

  it('without an AI, leads to setting one up and keeps what was written', async () => {
    serve({ ai: false })
    expect(await screen.findByRole('button', { name: en.setUpAI })).toBeTruthy()
    expect(screen.getByText('products')).toBeTruthy()
    expect(screen.queryByLabelText(en.pickPrompt)).toBeNull()
  })
})
