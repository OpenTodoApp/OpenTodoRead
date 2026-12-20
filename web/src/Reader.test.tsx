import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from './i18n/words'
import { Reader } from './Reader'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

// jsdom does not scroll.
Element.prototype.scrollTo = () => {}
Element.prototype.scrollIntoView = () => {}
window.scrollTo = () => {}

const me = { id: 'u1', email: 'a@b.c', name: 'Ada', role: 'owner' as const }

/** A server that answers the reader's calls and remembers the ones it was sent. */
function server() {
  const calls: { method: string; url: string; body?: string }[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push({ method: init.method ?? 'GET', url, body: init.body as string | undefined })
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url.startsWith('/api/v1/sources'))
      return json({ sources: [{ id: 's1', url: '', name: 'Go', title: '', siteUrl: '', folder: '', unread: 1 }] })
    if (url.startsWith('/api/v1/labels')) return json({ labels: [{ label: 'later', unread: 1 }] })
    if (url.startsWith('/api/v1/suggestions'))
      return json({
        suggestions: calls.some((c) => c.url === '/api/v1/rules')
          ? []
          : [{ key: 's1 sponsor', sourceId: 's1', source: 'Go', word: 'sponsor', skipped: 6 }],
      })
    if (url.startsWith('/api/v1/entities'))
      return json({ entities: [{ id: 7, kind: 'org', name: 'Google', count: 3 }] })
    if (url.startsWith('/api/v1/rules')) return json({ rule: {}, applied: 0 })
    if (url === '/api/v1/edition') {
      const art = (id: number, source: string, title: string) => ({
        id,
        sourceId: source,
        source,
        url: '',
        title,
        summary: '',
        published: '2026-12-20T09:00:00Z',
        read: false,
        saved: false,
        labels: [],
      })
      const done = calls.some((c) => c.url === '/api/v1/edition/done')
      return json({
        since: '2026-12-19T18:00:00Z',
        stories: done
          ? []
          : [{ story: 4, lead: art(2, 'Wire', 'Rates cut'), also: [art(3, 'Daily', 'Bank cuts rates')], sources: 2 }],
        more: 0,
      })
    }
    if (url === '/api/v1/ai')
      return json({ provider: 'ollama', baseUrl: '', model: 'llama3.2', hasKey: false, ready: true, tag: true })
    if (url === '/api/v1/ask')
      return json({
        answer: 'Go 2 is out [1].',
        sources: [{ n: 1, id: 1, title: 'Go 2', source: 'Go', url: 'https://go.dev' }],
      })
    if (url === '/api/v1/items/1')
      return json({
        item: {
          id: 1,
          sourceId: 's1',
          source: 'Go',
          url: '',
          title: 'Go 2',
          summary: '',
          published: '2026-12-20T10:00:00Z',
          read: true,
          saved: false,
          labels: [],
          entities: [{ id: 7, kind: 'org', name: 'Google' }],
        },
      })
    if (url.startsWith('/api/v1/items'))
      return json({
        items: [
          {
            id: 1,
            sourceId: 's1',
            source: 'Go',
            url: '',
            title: 'Go 2',
            summary: '',
            published: '2026-12-20T10:00:00Z',
            read: false,
            saved: false,
            labels: ['later'],
          },
        ],
      })
    return new Response(null, { status: 204 })
  })
  return calls
}

describe('Reader', () => {
  it('turns a suggestion into a rule', async () => {
    const calls = server()
    render(<Reader words={en} me={me} demo={false} onOut={() => {}} />)
    expect(await screen.findByText(en.suggestion('sponsor', 'Go', 6))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.makeRule }))
    await waitFor(() => expect(calls.some((c) => c.method === 'POST' && c.url === '/api/v1/rules')).toBe(true))
    const rule = JSON.parse(calls.find((c) => c.url === '/api/v1/rules')!.body!)
    expect(rule).toEqual({ sourceId: 's1', field: 'title', words: ['sponsor'], action: 'read' })
    expect(screen.queryByText(en.suggestion('sponsor', 'Go', 6))).toBeNull()
  })

  it('searches every article once the typing stops', async () => {
    const calls = server()
    render(<Reader words={en} me={me} demo={false} onOut={() => {}} />)
    fireEvent.change(await screen.findByRole('searchbox', { name: en.search }), { target: { value: 'gopher' } })
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&q=gopher')).toBe(true))
  })

  it('shows labels on articles, and lists them in the menu', async () => {
    const calls = server()
    render(<Reader words={en} me={me} demo={false} onOut={() => {}} />)
    expect(await screen.findByText('later')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.menu }))
    const menu = await screen.findByRole('navigation', { name: en.sources })
    expect(within(menu).getByRole('heading', { name: en.labels })).toBeTruthy()
    fireEvent.click(within(menu).getByRole('button', { name: /later/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&label=later')).toBe(true))
    expect(screen.queryByRole('navigation', { name: en.sources })).toBeNull()
  })

  it('asks the AI and opens what the answer cites', async () => {
    const calls = server()
    render(<Reader words={en} me={me} demo={false} onOut={() => {}} />)
    fireEvent.change(await screen.findByRole('searchbox', { name: en.search }), { target: { value: 'is Go 2 out?' } })
    fireEvent.click(await screen.findByRole('button', { name: en.ask }))
    expect(await screen.findByText('Go 2 is out')).toBeTruthy()
    expect(JSON.parse(calls.find((c) => c.url === '/api/v1/ask')!.body!)).toEqual({
      question: 'is Go 2 out?',
      lang: 'en',
    })
    fireEvent.click(screen.getByRole('button', { name: '[1]' }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/1')).toBe(true))
  })

  it('lists what is talked about, and finds the articles about it', async () => {
    const calls = server()
    render(<Reader words={en} me={me} demo={false} onOut={() => {}} />)
    const pills = await screen.findByRole('navigation', { name: en.show })
    fireEvent.click(await within(pills).findByRole('button', { name: 'Google' }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&entity=7')).toBe(true))
    fireEvent.click(within(pills).getByRole('button', { name: en.unread }))
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    const about = await screen.findByRole('list', { name: en.about })
    fireEvent.click(about.querySelector('button')!)
    await waitFor(() => expect(calls.filter((c) => c.url === '/api/v1/items?show=all&entity=7').length).toBe(2))
  })

  it('reads the edition, a news with its sources, and finishes it', async () => {
    const calls = server()
    render(<Reader words={en} me={me} demo={false} onOut={() => {}} />)
    const pills = await screen.findByRole('navigation', { name: en.show })
    fireEvent.click(await within(pills).findByRole('button', { name: en.edition }))
    expect(within(pills).getByRole('button', { name: en.edition }).getAttribute('aria-pressed')).toBe('true')
    expect(await screen.findByRole('button', { name: 'Rates cut' })).toBeTruthy()
    // The first news shows every source's headline; it folds away.
    expect(screen.getByRole('button', { name: 'Bank cuts rates' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.covered(1) }))
    expect(screen.queryByRole('button', { name: 'Bank cuts rates' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.finished) }))
    expect(await screen.findByText(en.editionDone)).toBeTruthy()
    expect(JSON.parse(calls.find((c) => c.url === '/api/v1/edition/done')!.body!)).toEqual({ ids: [2, 3] })
  })
})
