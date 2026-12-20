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

const ada = { id: 'u1', email: 'ada@example.com', name: 'Ada', role: 'owner' as const }
// The sidebar, which is always there on a computer.
const sidebar = () => within(screen.getByRole('complementary'))

describe('Reader', () => {
  it('turns a suggestion into a rule', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByText(en.suggestion('sponsor', 'Go', 6))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.makeRule }))
    await waitFor(() => expect(calls.some((c) => c.method === 'POST' && c.url === '/api/v1/rules')).toBe(true))
    const rule = JSON.parse(calls.find((c) => c.url === '/api/v1/rules')!.body!)
    expect(rule).toEqual({ sourceId: 's1', field: 'title', words: ['sponsor'], action: 'read' })
    expect(screen.queryByText(en.suggestion('sponsor', 'Go', 6))).toBeNull()
  })

  it('searches every article once the typing stops', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.change(await screen.findByRole('searchbox', { name: en.search }), { target: { value: 'gopher' } })
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&q=gopher')).toBe(true))
  })

  it('shows labels on articles, and lists them in the sidebar', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    // On the article's row, and in the sidebar.
    expect((await screen.findAllByText('later')).length).toBe(2)
    const labels = sidebar().getByRole('navigation', { name: en.labels })
    fireEvent.click(within(labels).getByRole('button', { name: /later/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&label=later')).toBe(true))
  })

  it('opens the sidebar as a drawer from the logo, and closes it on a choice', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: en.menu }))
    const drawer = await screen.findByRole('dialog', { name: en.menu })
    expect(within(drawer).getByText('Ada')).toBeTruthy()
    fireEvent.click(within(drawer).getByRole('button', { name: new RegExp(en.saved) }))
    expect(screen.queryByRole('dialog', { name: en.menu })).toBeNull()
  })

  it('asks the AI and opens what the answer cites', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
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
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const talked = await sidebar().findByRole('navigation', { name: en.talkedAbout })
    fireEvent.click(within(talked).getByRole('button', { name: /Google/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&entity=7')).toBe(true))
    fireEvent.click(sidebar().getByRole('button', { name: new RegExp(`^${en.unread}`) }))
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    fireEvent.click(await screen.findByRole('button', { name: en.readNow }))
    const about = await screen.findByRole('list', { name: en.about })
    fireEvent.click(about.querySelector('button')!)
    await waitFor(() => expect(calls.filter((c) => c.url === '/api/v1/items?show=all&entity=7').length).toBe(2))
  })

  it('reads the edition, a news with its sources, and finishes it', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: en.edition }))
    expect(sidebar().getByRole('button', { name: en.edition }).getAttribute('aria-current')).toBe('page')
    expect(await screen.findByRole('button', { name: 'Rates cut' })).toBeTruthy()
    // The first news shows every source's headline; it folds away.
    expect(screen.getByRole('button', { name: 'Bank cuts rates' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.covered(1) }))
    expect(screen.queryByRole('button', { name: 'Bank cuts rates' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.finished) }))
    expect(await screen.findByText(en.editionDone)).toBeTruthy()
    expect(JSON.parse(calls.find((c) => c.url === '/api/v1/edition/done')!.body!)).toEqual({ ids: [2, 3] })
  })

  it('decides in the list: a tap opens the row, later and skip take it away, and can be undone', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const row = () => screen.queryByRole('button', { name: /^Go 2/ })
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    const decide = () => within(screen.getByRole('group', { name: en.decisions('Go 2') }))
    // Later: the choices, then it leaves the unread.
    fireEvent.click(decide().getByRole('button', { name: en.readLater }))
    fireEvent.click(screen.getByRole('button', { name: en.someday }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ later: 'someday' }))).toBe(true),
    )
    expect(row()).toBeNull()
    expect(screen.getByText(en.laterSomeday)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ later: '' }))).toBe(true),
    )
    // Back, open again: skip marks it read without opening it.
    fireEvent.click(decide().getByRole('button', { name: en.skip }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ read: true }))).toBe(true),
    )
    expect(calls.some((c) => c.url === '/api/v1/items/1' && c.method === 'GET')).toBe(false)
    // Later is a place of its own.
    fireEvent.click(sidebar().getByRole('button', { name: en.later }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=later')).toBe(true))
  })
})
