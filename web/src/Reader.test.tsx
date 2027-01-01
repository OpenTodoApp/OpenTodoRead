import { act as settle, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { cloneElement } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { en } from './i18n/words'
import { still } from './player/still'
import { PlayerContext } from './player/usePlayer'
import { createSitting } from './time/sitting'
import { SittingContext } from './time/useSitting'
import { Reader } from './Reader'
import { forgetAppearance, refreshAppearance } from './theme/appearance'

afterEach(() => {
  cleanup()
  localStorage.clear()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
})

// jsdom does not scroll.
Element.prototype.scrollTo = () => {}
Element.prototype.scrollIntoView = () => {}
window.scrollTo = () => {}

it('says when the server is away, and reads the list again once it is back', async () => {
  const calls = server()
  const answer = fetch
  let away = true
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    const r = await answer(url, init)
    if (away) r.headers.set('Otr-Copy', '1')
    return r
  })
  render(<Reader words={en} me={{ email: 'a@b.c', name: 'A' }} version="1" demo={false} onOut={() => {}} />)
  await screen.findByText(en.serverCopy)
  const lists = () => calls.filter((c) => c.url.startsWith('/api/v1/items?')).length
  await waitFor(() => expect(lists()).toBeGreaterThan(0))
  await settle(async () => {}) // what the first list says is on the screen
  const before = lists()
  away = false
  document.dispatchEvent(new Event('visibilitychange'))
  await waitFor(() => expect(screen.queryByText(en.serverCopy)).toBeNull())
  await waitFor(() => expect(lists()).toBeGreaterThan(before))
})

/** A server that answers the reader's calls and remembers the ones it was sent. */
function server(many = 1, picked = false, picks = 1, skipped = false, byAI = false, later?: string) {
  let translated = 0
  let parts = 0
  const calls: { method: string; url: string; body?: string }[] = []
  let pinned: { kind: string; ref: string; name?: string }[] = [
    { kind: 'source', ref: 's1', name: 'Go' },
    { kind: 'watcher', ref: 'w1', name: 'SQLite' },
    { kind: 'label', ref: 'later' },
    ...(byAI ? [{ kind: 'label', ref: 'Space' }] : []),
  ]
  const shelf = [
    { id: 1, title: 'On a shelf', source: 'Go', sourceId: 's1', url: '', summary: '', labels: [], read: false },
  ]
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push({ method: init.method ?? 'GET', url, body: init.body as string | undefined })
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url.startsWith('/api/v1/sources/starters')) return json({ subjects: [] })
    if (url.startsWith('/api/v1/galaxy')) return json({ state: 'few', needs: 30, themes: [], stars: [] })
    if (url.startsWith('/api/v1/sources'))
      return json({ sources: [{ id: 's1', url: '', name: 'Go', title: '', siteUrl: '', folder: '', unread: many }] })
    if (url === '/api/v1/labels/Space/keep') return json({})
    if (url.endsWith('/ai-labels')) return json({ removed: 1 })
    if (url.startsWith('/api/v1/labels/suggested')) return json({ labels: [] })
    if (url.startsWith('/api/v1/labels'))
      return json({
        labels: [
          { label: 'later', unread: 1 },
          ...(byAI ? [{ label: 'Space', unread: 1, temporary: true }] : []),
          { label: 'Tech', unread: 0 },
          { label: 'Tech/Go', unread: 0 },
        ],
      })
    if (url.startsWith('/api/v1/suggestions'))
      return json({
        suggestions: calls.some((c) => c.url === '/api/v1/rules')
          ? []
          : [{ key: 's1 sponsor', sourceId: 's1', source: 'Go', word: 'sponsor', skipped: 6 }],
      })
    if (url.startsWith('/api/v1/entities'))
      return json({ entities: [{ id: 7, kind: 'org', name: 'Google', count: 3 }] })
    if (url === '/api/v1/atlas/7')
      return json({
        name: {
          id: 7,
          kind: 'org',
          name: 'Google',
          articles: 3,
          kept: 0,
          beside: [],
          ties: [],
          marks: [],
          memory: [],
          items: shelf.map((i) => ({ ...i, saying: 'Google said so.' })),
          sources: [],
          like: [],
          joined: [],
        },
      })
    if (url.startsWith('/api/v1/atlas'))
      return json({ names: [{ id: 7, kind: 'org', name: 'Google', count: 3 }], ties: [], reading: false })
    if (url.startsWith('/api/v1/rules')) return json({ rule: {}, applied: 0 })
    if (url.startsWith('/api/v1/mutes'))
      return json({ mute: { id: 'm1', words: 'go', hidden: 1 }, matches: 0, items: [] })
    if (url === '/api/v1/watchers' && init.method === 'POST') {
      const { words } = JSON.parse(init.body as string)
      return json({ watcher: { id: 'w2', name: words, words, new: 0 } })
    }
    if (url === '/api/v1/halfway') return json({ items: [] })
    if (url === '/api/v1/explore') return json({ shelves: [{ folder: 'Tech', items: shelf }] })
    if (url === '/api/v1/pins') {
      if (init?.method === 'PUT') pinned = JSON.parse(String(init.body)).pins
      return json({ pins: pinned.map((p) => ({ name: p.kind === 'source' ? 'Go' : p.ref, ...p })), chosen: true })
    }
    if (url.startsWith('/api/v1/memory/given-back')) return json({ marks: [] })
    if (url.startsWith('/api/v1/files')) return json({ item: { id: 1 } })
    if (url === '/api/v1/saved') return json({ item: { id: 1 } })
    if (url === '/api/v1/push') return json({ key: '', devices: [] })
    if (url === '/api/v1/watchers') return json({ watchers: [{ id: 'w1', name: 'SQLite', words: 'sqlite', new: 2 }] })
    const kept = {
      id: 9, // a web page: keptArticle() makes it an article
      url: 'https://go.dev',
      title: 'Kept Go',
      source: 'Go',
      published: '2026-12-20T10:00:00Z',
      category: 'Tech/Go',
      collections: ['Tech/Go'],
      keptAt: '2026-12-20T11:00:00Z',
      marks: [{ id: 3, quote: 'small and fast', at: 4, note: 'cite', createdAt: '', keptId: 9 }],
      markCount: 1,
      noteCount: 1,
    }
    if (url === '/api/v1/memory/categories')
      return json({
        categories: [
          { path: 'Tech', n: 1 },
          { path: 'Tech/Go', n: 1 },
        ],
        unplaced: 2,
      })
    if (url === '/api/v1/memory' && init.method === 'POST') return json({ kept })
    if (url.startsWith('/api/v1/memory?')) return json({ kept: [kept] })
    if (url === '/api/v1/memory/9/related' || url === '/api/v1/memory/8/related')
      return json({
        related: url.includes('/9/') ? [{ ...kept, id: 8, title: 'Kept Rust', marks: [] }] : [],
        echoes: [
          {
            kept: { id: 9, title: 'Kept Go' },
            item: {
              id: 1,
              sourceId: 's1',
              source: 'Go',
              url: '',
              title: 'Go 2',
              summary: '',
              published: '2026-12-20T10:00:00Z',
              read: false,
              labels: [],
            },
            foundAt: '2026-12-21T07:00:00Z',
          },
        ],
      })
    if (url.startsWith('/api/v1/memory/import/parts')) return json({ upload: `part${++parts}`, size: 9 })
    if (url.startsWith('/api/v1/memory/import/preview'))
      return json({
        from: 'Pocket',
        found: 3,
        added: 2,
        withText: 0,
        skipped: 0,
        feed: 40,
        later: 1,
        waiting: 0,
        books: 0,
      })
    if (url.startsWith('/api/v1/memory/import?') && init.method === 'POST')
      return json({
        from: 'Pocket',
        found: 3,
        added: 2,
        withText: 0,
        skipped: 0,
        feed: 40,
        later: 1,
        waiting: 2,
        books: 0,
      })
    if (url === '/api/v1/memory/import')
      return json({
        waiting: calls.some((c) => c.url.startsWith('/api/v1/memory/import?') && c.method === 'POST') ? 2 : 0,
      })
    if (url === '/api/v1/memory/order') return json({ placed: 2, categories: [], unplaced: 0 })
    if (url === '/api/v1/memory/8') return json({ kept: { ...kept, id: 8, title: 'Kept Rust', marks: [] } })
    if (url === '/api/v1/memory/9') return json({ kept: { ...kept, content: '<p>Go is small and fast.</p>' } })
    if (url === '/api/v1/ai')
      return json({ provider: 'ollama', baseUrl: '', model: 'llama3.2', hasKey: false, ready: true, tag: true })
    if (url === '/api/v1/ask')
      return json({
        answer: 'Go 2 is out [1].',
        sources: [{ n: 1, id: 1, title: 'Go 2', source: 'Go', url: 'https://go.dev' }],
      })
    if (url === '/api/v1/today/ideas')
      return json({
        proposals: calls.some((c) => c.url.startsWith('/api/v1/today/feedback/'))
          ? [{ key: 'rule:sponsor', kind: 'rule', word: 'sponsor', count: 2 }]
          : [],
      })
    if (url.startsWith('/api/v1/today/feedback/') && picked)
      return json({
        by: 'rules',
        pickedAt: '2026-12-21T07:00:00Z',
        fresh: { articles: 12, sources: 1 },
        upcoming: [],
        picks: [
          {
            id: 10,
            sourceId: 's1',
            source: 'Go',
            url: '',
            title: 'Article 10',
            summary: '',
            published: '2026-12-20T09:00:00Z',
            read: false,
            labels: [],
            why: 'Among the newest',
            signals: [{ kind: 'recent', text: 'Out 4 hours ago', weight: 1.9 }],
          },
        ],
      })
    if ((url.startsWith('/api/v1/today?') || url.startsWith('/api/v1/today/again')) && picked)
      return json({
        by: init.method === 'POST' ? 'ai' : 'rules',
        pickedAt: '2026-12-21T07:00:00Z',
        fresh: { articles: 12, sources: 1 },
        upcoming: [
          {
            id: 11,
            sourceId: 's1',
            source: 'Go',
            url: '',
            title: 'Article 11',
            summary: '',
            published: '2026-12-20T09:00:00Z',
            read: false,
            labels: [],
            why: 'Among the newest',
            signals: [],
          },
        ],
        picks: [
          {
            id: 9,
            sourceId: 's1',
            source: 'Go',
            url: '',
            title: 'Article 9',
            summary: '',
            published: '2026-12-20T09:00:00Z',
            read: false,
            labels: [],
            why: 'Your rule: Go',
            signals: [
              { kind: 'rule', text: 'Your rule: Go', weight: 4 },
              { kind: 'recent', text: 'Out 4 hours ago', weight: 1.9 },
            ],
            ...(skipped ? { read: true, skipped: true } : {}),
          },
          {
            id: 8,
            sourceId: 's1',
            source: 'Go',
            url: '',
            title: 'Article 8',
            summary: '',
            published: '2026-12-20T09:00:00Z',
            read: false,
            labels: [],
            why: 'Among the newest',
            signals: [],
          },
        ].slice(0, picks),
      })
    if (url === '/api/v1/items/1/translation') {
      translated += 5
      return json({
        translation: { title: 'Vai 2', content: `<p>Fatto ${translated}</p>`, translated, total: 10, by: 'llama3.2' },
      })
    }
    if (url === '/api/v1/items/1')
      return json({
        item: {
          id: 1,
          sourceId: 's1',
          source: 'Go',
          url: '',
          title: 'Go 2',
          summary: '',
          content: '<p>Go is two.</p>',
          published: '2026-12-20T10:00:00Z',
          read: false,
          state: 'started',
          later,
          labels: byAI ? ['later', 'Space'] : [],
          aiLabels: byAI ? [{ label: 'Space', temporary: true }] : undefined,
          entities: [{ id: 7, kind: 'org', name: 'Google', written: 'Google', others: 2 }],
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
            later,
            labels: ['later'],
            echo: { id: 9, title: 'Kept Go' },
          },
          ...Array.from({ length: many - 1 }, (_, i) => ({
            id: i + 2,
            sourceId: 's1',
            source: 'Go',
            url: '',
            title: `Article ${i + 2}`,
            summary: '',
            published: '2026-12-20T09:00:00Z',
            read: false,
            labels: [],
          })),
        ],
        order:
          url.includes('order=oldest') ||
          (url.includes('order=chosen') &&
            calls.findLast((c) => c.url === '/api/v1/items/order')?.body?.includes('"oldest"'))
            ? 'oldest'
            : 'newest',
        upTo: 99,
      })
    return new Response(null, { status: 204 })
  })
  return calls
}

const ada = { email: 'ada@example.com', name: 'Ada' }
// The sidebar, which is always there on a computer.
const sidebar = () => within(screen.getByRole('complementary'))
// Today is a page to read; the list to decide in is a source's.
const inList = async () => {
  const pinned = await sidebar().findByRole('navigation', { name: en.pinned })
  fireEvent.click(await within(pinned).findByRole('button', { name: /^Go/ }))
  fireEvent.click(await screen.findByRole('button', { name: en.unread }))
}
// The round button of a phone goes to the search of the library.
const openSearch = async () => {
  fireEvent.click(await screen.findByRole('button', { name: en.library.find }))
  return screen.findByRole('searchbox', { name: en.library.find })
}
const openLibrary = async (tab: keyof typeof en.library.tabs = 'recent') => {
  fireEvent.click(await sidebar().findByRole('button', { name: en.library.title }))
  fireEvent.click(await screen.findByRole('button', { name: en.library.tabs[tab] }))
}
/** One of the decisions always in sight on the row or card of an article. */
const inBar = async (title: string, name: string) =>
  within(await screen.findByRole('toolbar', { name: en.decisions(title) })).getByRole('button', { name })
/** What can be done with an article of Today, on its card or behind its dots. */
const act = (title: string, name: string) => {
  const inSight = within(screen.getAllByRole('toolbar', { name: en.decisions(title) })[0]).queryByRole('button', {
    name,
  })
  if (inSight) return void fireEvent.click(inSight)
  fireEvent.click(screen.getByRole('button', { name: en.whyAndActions(title) }))
  fireEvent.click(within(screen.getByRole('dialog', { name: title })).getByRole('button', { name }))
}

/** One of the options of the list, in the menu at its top. */
async function option(name: string) {
  if (!screen.queryByRole('dialog')) fireEvent.click(await screen.findByRole('button', { name: en.listOptions }))
  return within(screen.getByRole('dialog')).findByRole('button', { name })
}

describe('Reader', () => {
  it('asks who follows nothing for one site, and shows it before following', async () => {
    const calls = server(0)
    const answer = fetch
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const r = await answer(url, init)
      const none = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
      if (url === '/api/v1/sources') return none({ sources: [] })
      if (url.startsWith('/api/v1/suggestions')) return none({ suggestions: [] })
      if (url.startsWith('/api/v1/items?')) return none({ items: [], next: '' })
      if (url.startsWith('/api/v1/today')) return none({ picks: [] })
      return r
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByRole('heading', { name: en.firstSource })
    expect(screen.queryByRole('searchbox')).toBeNull()
    fireEvent.change(screen.getByRole('textbox', { name: en.find.first }), { target: { value: ' go.dev/blog ' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    await screen.findByRole('dialog')
    await waitFor(() =>
      expect(calls.some((c) => c.url.includes('preview') && c.body?.includes('"go.dev/blog"'))).toBe(true),
    )
  })

  it('searches the web for a subject from the same line, and asks for an engine first', async () => {
    server(0)
    const answer = fetch
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const r = await answer(url, init)
      const say = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
      if (url === '/api/v1/sources') return say({ sources: [] })
      if (url.startsWith('/api/v1/suggestions')) return say({ suggestions: [] })
      if (url.startsWith('/api/v1/items?')) return say({ items: [], next: '' })
      if (url.startsWith('/api/v1/today')) return say({ picks: [] })
      if (url === '/api/v1/discover') return say({ error: { code: 'no_engine', message: '' } }, 409)
      if (url === '/api/v1/discover/engine') return say({ engine: '', hasKey: false, ready: false })
      return r
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const line = await screen.findByRole('textbox', { name: en.find.first })
    fireEvent.change(line, { target: { value: 'physics' } })
    fireEvent.submit(line.closest('form')!)
    await screen.findByRole('dialog', { name: en.find.engine })
    expect(await screen.findByText(en.find.connectAndSearch)).toBeTruthy()
    expect(screen.getByRole('searchbox', { name: en.find.field })).toHaveProperty('value', 'physics')
    history.replaceState(null, '', '/')
  })

  it('turns a suggestion into a rule', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByText(en.suggestion('sponsor', 'Go', 6))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.makeRule }))
    await waitFor(() => expect(calls.some((c) => c.method === 'POST' && c.url === '/api/v1/rules')).toBe(true))
    const rule = JSON.parse(calls.find((c) => c.url === '/api/v1/rules')!.body!)
    expect(rule).toEqual({
      when: [
        { field: 'title', values: ['sponsor'] },
        { field: 'source', values: ['s1'] },
      ],
      then: [{ do: 'read' }],
    })
    expect(screen.queryByText(en.suggestion('sponsor', 'Go', 6))).toBeNull()
  })

  it('searches every article once the typing stops', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.change(await openSearch(), { target: { value: 'gopher' } })
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&q=gopher')).toBe(true))
  })

  it('shows labels on articles, and lists them in the sidebar', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    // On the article's row, and in the sidebar.
    expect((await screen.findAllByText('later')).length).toBe(2)
    const labels = sidebar().getByRole('navigation', { name: en.pinned })
    fireEvent.click(within(labels).getByRole('button', { name: /later/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&label=later')).toBe(true))
  })

  it('opens the sidebar as a drawer from the logo, and closes it on a choice', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} version="0.9.0" onOut={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: en.menu }))
    const drawer = await screen.findByRole('dialog', { name: en.menu })
    expect(within(drawer).getByText('Ada')).toBeTruthy()
    // The version is in the settings, not here.
    expect(within(drawer).queryByText(/0\.9\.0/)).toBeNull()
    fireEvent.click(within(drawer).getByRole('button', { name: en.library.title }))
    expect(screen.queryByRole('dialog', { name: en.menu })).toBeNull()
  })

  it('has the galaxy in the sidebar and under its keys, and at the top of the library on a phone', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const places = await screen.findByRole('navigation', { name: en.show })
    fireEvent.click(within(places).getByRole('button', { name: en.galaxy.title }))
    expect(location.pathname).toBe('/galaxy')
    expect(within(places).getByRole('button', { name: en.galaxy.title }).getAttribute('aria-current')).toBe('page')
    // The phone's bar has no galaxy: it is in the library there.
    const bar = screen.getByRole('navigation', { name: en.places })
    expect(within(bar).getByRole('button', { name: en.library.title }).getAttribute('aria-current')).toBe('page')
    fireEvent.click(within(bar).getByRole('button', { name: en.library.title }))
    const library = await screen.findByRole('main', { name: en.library.title })
    fireEvent.click(within(library).getByRole('button', { name: en.galaxy.title }))
    expect(location.pathname).toBe('/galaxy')
    fireEvent.click(within(places).getByRole('button', { name: en.library.title }))
    fireEvent.keyDown(document.body, { key: 'g' })
    fireEvent.keyDown(document.body, { key: 'g' })
    await waitFor(() => expect(location.pathname).toBe('/galaxy'))
  })

  it('asks the AI and opens what the answer cites', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.change(await openSearch(), { target: { value: 'is Go 2 out?' } })
    fireEvent.click(await screen.findByRole('button', { name: en.ask }))
    expect(await screen.findByText('Go 2 is out')).toBeTruthy()
    expect(JSON.parse(calls.find((c) => c.url === '/api/v1/ask')!.body!)).toEqual({
      question: 'is Go 2 out?',
      lang: 'en',
    })
    fireEvent.click(screen.getByRole('button', { name: '[1]' }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/1')).toBe(true))
  })

  it('has one row for the same news, which opens the other sources that wrote it', async () => {
    const calls = server(12)
    const plain = fetch
    const version = { sourceId: 's9', title: 'Go 2 released', published: '2026-12-20T09:00:00Z', read: false }
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const r = await plain(url, init)
      if (!url.startsWith('/api/v1/items?')) return r
      const list = await r.json()
      const it = { ...list.items[0], versions: [{ ...version, id: 1, source: 'The Register' }] }
      return new Response(JSON.stringify({ ...list, items: [it, ...list.items.slice(1)] }))
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    const more = await screen.findByRole('button', { name: en.moreSources(1) })
    expect(screen.queryByText('The Register')).toBeNull()
    fireEvent.click(more)
    expect(more.getAttribute('aria-expanded')).toBe('true')
    expect(calls.some((c) => c.url === '/api/v1/items/1')).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: /The Register/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/1')).toBe(true))
  })

  it('opens the page of what is talked about, from Explore and from an article, and all its articles', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: en.explore }))
    fireEvent.click(await screen.findByRole('button', { name: /Google/ }))
    await waitFor(() => expect(location.pathname).toBe('/atlas/7'))
    fireEvent.click(await screen.findByRole('button', { name: en.atlas.all(3) }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&entity=7')).toBe(true))
    fireEvent.click(sidebar().getByRole('button', { name: new RegExp(`^${en.tabToday}`) }))
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    const about = await screen.findByRole('list', { name: en.about })
    fireEvent.click(about.querySelector('button')!)
    await waitFor(() => expect(location.pathname).toBe('/atlas/7'))
    expect(screen.getByRole('heading', { level: 1, name: 'Google' })).toBeTruthy()
  })

  it('has no edition: the page beside the list waits for an article', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findAllByText('Go 2')
    expect(sidebar().queryByRole('button', { name: en.edition })).toBeNull()
    expect(calls.some((c) => c.url.startsWith('/api/v1/edition'))).toBe(false)
  })

  it('decides in the list: the bar puts off and skips without opening, and can be undone', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findAllByText('Go 2')
    const bar = () => within(screen.getByRole('toolbar', { name: en.decisions('Go 2') }))
    // Later: a small menu of when, then it folds away from the unread.
    fireEvent.click(bar().getByRole('button', { name: en.readLater }))
    fireEvent.click(screen.getByRole('menuitem', { name: en.someday }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ later: 'someday' }))).toBe(true),
    )
    await waitFor(() => expect(screen.queryByRole('toolbar', { name: en.decisions('Go 2') })).toBeNull())
    expect(screen.getByText(en.laterSomeday)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ state: 'new', later: '' }))).toBe(
        true,
      ),
    )
    // Back: skip marks it read without opening it.
    fireEvent.click(bar().getByRole('button', { name: en.skip }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ read: true }))).toBe(true),
    )
    expect(calls.some((c) => c.url === '/api/v1/items/1' && c.method === 'GET')).toBe(false)
  })

  it('takes an opened article for started, not for read, and it can still be put off', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/1' && c.method === 'GET')).toBe(true))
    expect(calls.some((c) => c.method === 'PATCH')).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: en.back }))
    const bar = within(await screen.findByRole('toolbar', { name: en.decisions('Go 2') }))
    expect(screen.getByRole('img', { name: en.library.started })).toBeTruthy()
    fireEvent.click(bar.getByRole('button', { name: en.readLater }))
    fireEvent.click(screen.getByRole('menuitem', { name: en.someday }))
    // Taken back, it is started again, as it was.
    fireEvent.click(await screen.findByRole('button', { name: en.undo }))
    await waitFor(() =>
      expect(calls.some((c) => c.body === JSON.stringify({ state: 'started', later: '' }))).toBe(true),
    )
    fireEvent.click(bar.getByRole('button', { name: en.readLater }))
    fireEvent.click(screen.getByRole('menuitem', { name: en.someday }))
    fireEvent.click(screen.getByRole('button', { name: en.show }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=toread')).toBe(true))
    expect(location.pathname + location.search).toBe('/library?show=toread')
  })

  it('takes for read what is read to its end, and its row stays in the library', async () => {
    const calls = server(1, false, 1, false, false, 'someday')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('toread')
    fireEvent.click(await screen.findByRole('button', { name: /^Go 2/ }))
    await waitFor(() => expect(document.querySelector('.article')).toBeTruthy())
    // Here every text ends in view: being still after a scroll is reaching the end.
    fireEvent.scroll(document)
    await waitFor(() => expect(calls.some((c) => c.body === JSON.stringify({ state: 'read' }))).toBe(true))
    fireEvent.click(screen.getByRole('button', { name: en.back }))
    expect((await inBar('Go 2', en.markUnread)).hasAttribute('data-on')).toBe(true)
  })

  it('marks read from the bar and goes back; on what is read it takes that back, and stays', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    const read = async () =>
      within(await screen.findByRole('toolbar', { name: en.articleActions })).getByRole('button', { name: en.isRead })
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    expect((await read()).getAttribute('aria-pressed')).toBe('false')
    fireEvent.click(await read())
    await waitFor(() => expect(calls.some((c) => c.body === JSON.stringify({ state: 'read' }))).toBe(true))
    await waitFor(() => expect(screen.queryByRole('toolbar', { name: en.articleActions })).toBeNull())
  })

  it('moves an article where the person says, in its row, and takes it back', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary()
    expect((await screen.findAllByText(en.library.new)).length).toBeGreaterThan(0)
    fireEvent.click(await inBar('Go 2', en.markRead))
    await waitFor(() => expect(calls.some((c) => c.body === JSON.stringify({ state: 'read' }))).toBe(true))
    // Its row stays, and says so.
    expect((await inBar('Go 2', en.markUnread)).hasAttribute('data-on')).toBe(true)
    expect(screen.getByText(en.library.moved.read)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await waitFor(() => expect(calls.some((c) => c.body === JSON.stringify({ state: 'new', later: '' }))).toBe(true))
    expect((await inBar('Go 2', en.markRead)).hasAttribute('data-on')).toBe(false)
    // One skipped comes back by the same button.
    fireEvent.click(await inBar('Go 2', en.skip))
    fireEvent.click(await inBar('Go 2', en.skipped))
    await waitFor(() => expect(calls.some((c) => c.body === JSON.stringify({ state: 'new' }))).toBe(true))
    expect((await inBar('Go 2', en.skip)).hasAttribute('data-on')).toBe(false)
  })

  /** The server above, which also changes many articles at once: 40 in the list, of which the screen has some. */
  const many = (refuses = false) => {
    const calls = server(4)
    const answer = fetch
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const r = await answer(url, init)
      if (url.startsWith('/api/v1/items/ids?'))
        return new Response(JSON.stringify({ ids: Array.from({ length: 40 }, (_, i) => i + 1) }))
      if (url === '/api/v1/items/bulk')
        return refuses
          ? new Response(JSON.stringify({ error: { code: 'bulk', message: 'Not now.' } }), { status: 400 })
          : new Response(JSON.stringify({ changed: JSON.parse(init!.body as string).ids.length, undo: 'back' }))
      return r
    })
    return { calls, sent: () => calls.filter((c) => c.url === '/api/v1/items/bulk').map((c) => JSON.parse(c.body!)) }
  }
  const tick = (name: RegExp) => screen.findByRole('checkbox', { name })
  const bar = () => within(screen.getByRole('toolbar', { name: en.many.bar }))

  it('decides on the articles chosen in a list, all at once, and takes it back', async () => {
    const { calls, sent } = many()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByRole('button', { name: /^Article 3/ })
    fireEvent.click(screen.getByRole('button', { name: en.many.select }))
    expect(screen.queryByRole('toolbar', { name: en.decisions('Article 2') })).toBeNull()
    fireEvent.click(await tick(/^Article 2/))
    fireEvent.click(await tick(/^Article 4/), { shiftKey: true })
    fireEvent.click(await tick(/^Article 3/))
    expect((await tick(/^Article 3/)).getAttribute('aria-checked')).toBe('false')
    expect(bar().getByText(en.many.chosen(2))).toBeTruthy()
    fireEvent.click(bar().getByRole('button', { name: en.skip }))
    expect(await screen.findByText(en.many.skip(2))).toBeTruthy()
    expect(sent()).toEqual([{ ids: [2, 4], do: 'skip' }])
    // They are gone from what is to read, and choosing is over.
    expect(screen.queryByText('Article 2')).toBeNull()
    expect(screen.queryByRole('toolbar', { name: en.many.bar })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await waitFor(() =>
      expect(calls.some((c) => c.url === '/api/v1/items/bulk/undo' && c.body === '{"undo":"back"}')).toBe(true),
    )
    expect(await screen.findByText('Article 2')).toBeTruthy()
  })

  it('chooses all there is from a source, also what is not on the screen', async () => {
    const { calls, sent } = many()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary()
    await screen.findByRole('button', { name: /^Article 3/ })
    // Held with a key, a press begins choosing; the menu of an article does too.
    fireEvent.click(screen.getByRole('button', { name: /^Article 3/ }), { ctrlKey: true })
    fireEvent.click(bar().getByRole('button', { name: en.many.all }))
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Go' }))
    expect(await screen.findByText(en.many.chosen(40))).toBeTruthy()
    expect(calls.some((c) => c.url === '/api/v1/items/ids?show=recent&source=s1&order=chosen')).toBe(true)
    fireEvent.click(bar().getByRole('button', { name: en.readLater }))
    fireEvent.click(await screen.findByRole('menuitem', { name: en.someday }))
    await waitFor(() => expect(sent()).toHaveLength(1))
    expect(sent()[0]).toMatchObject({ do: 'later' })
    expect(sent()[0].ids).toHaveLength(40)
    // The rows of the library stay, and say so.
    expect((await inBar('Article 2', en.readLater)).hasAttribute('data-on')).toBe(true)
  })

  it('chooses with the keys, and keeps what was chosen when it is not done', async () => {
    const { sent } = many(true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByRole('button', { name: /^Article 3/ })
    for (const key of ['j', 'v', 'j', 'v', 'x']) fireEvent.keyDown(document.body, { key })
    await waitFor(() => expect(sent()).toEqual([{ ids: [1, 2], do: 'skip' }]))
    expect(await screen.findByText('Not now.')).toBeTruthy()
    expect(bar().getByText(en.many.chosen(2))).toBeTruthy()
    fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it('goes from a row of the library to the next with the keys', async () => {
    const calls = server(3)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary()
    await screen.findByRole('button', { name: /^Article 3/ })
    fireEvent.keyDown(document.body, { key: 'j' })
    fireEvent.keyDown(document.body, { key: 'j' })
    fireEvent.keyDown(document.body, { key: 'd' })
    await waitFor(() =>
      expect(calls.some((c) => c.url === '/api/v1/items/2' && c.body === JSON.stringify({ later: 'someday' }))).toBe(
        true,
      ),
    )
    expect((await inBar('Article 2', en.readLater)).hasAttribute('data-on')).toBe(true)
  })

  it('lists a watcher’s finds, and they are no longer new', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const group = await sidebar().findByRole('navigation', { name: en.pinned })
    fireEvent.click(await within(group).findByRole('button', { name: /SQLite/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/watchers/w1/seen')).toBe(true))
    expect(calls.some((c) => c.url === '/api/v1/items?show=all&watcher=w1')).toBe(true)
    expect(screen.getByRole('heading', { name: 'SQLite' })).toBeTruthy()
    fireEvent.click(await option(en.editWatcher))
    expect(await screen.findByRole('dialog', { name: en.editWatcher })).toBeTruthy()
  })

  it('opens on what a watcher found, from a touched notification, also when it is open already', async () => {
    history.replaceState(null, '', '/?watcher=w1')
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const asked = () => calls.filter((c) => c.url === '/api/v1/items?show=all&watcher=w1').length
    await waitFor(() => expect(asked()).toBe(1))
    expect(location.search).toBe('')
    history.pushState(null, '', '/?watcher=w1')
    dispatchEvent(new PopStateEvent('popstate'))
    await waitFor(() => expect(asked()).toBe(2))
  })

  it('narrows the library to a source and a month, in its address, and takes them away', async () => {
    const calls = server()
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      if (!url.startsWith('/api/v1/items/months')) return answer(url, init)
      calls.push({ method: 'GET', url })
      return new Response(JSON.stringify({ months: [{ month: '2026-03', articles: 4 }] }))
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('read')
    fireEvent.click(await screen.findByRole('button', { name: en.narrow.source }))
    fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Go' }))
    expect(location.search).toBe('?show=read&source=s1')
    fireEvent.click(screen.getByRole('button', { name: en.narrow.date }))
    fireEvent.click(await screen.findByRole('button', { name: 'Mar 2026' }))
    expect(calls.find((c) => c.url.includes('/months'))!.url).toMatch(/months\?show=read&source=s1&timezone=/)
    expect(location.search).toBe('?show=read&source=s1&month=2026-03')
    await waitFor(() =>
      expect(calls.at(-1)!.url).toMatch(/items\?show=read&source=s1&order=newest&month=2026-03&timezone=/),
    )
    fireEvent.click(screen.getByRole('button', { name: en.narrow.clear('Go') }))
    expect(location.search).toBe('?show=read&month=2026-03')
  })

  it('searches from a list in the library, on that source, and Back is on the list', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    fireEvent.click(screen.getByRole('button', { name: en.narrow.searchIn('Go') }))
    const field = await screen.findByRole('searchbox', { name: en.library.find })
    expect(document.activeElement).toBe(field)
    expect(location.search).toBe('?source=s1')
    fireEvent.change(field, { target: { value: 'gopher' } })
    await waitFor(() =>
      expect(calls.some((c) => c.url === '/api/v1/items?show=all&source=s1&q=gopher&order=newest')).toBe(true),
    )
    // What is kept has no source, so it is not looked for here.
    expect(calls.some((c) => c.url.startsWith('/api/v1/memory?q='))).toBe(false)
    history.back()
    expect(await screen.findByRole('heading', { name: 'Go' })).toBeTruthy()
  })

  it('keeps a search of filters as a view, by the names of its filters', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openSearch()
    fireEvent.click(await screen.findByRole('button', { name: en.filters }))
    fireEvent.click(
      within(screen.getByRole('group', { name: en.filterGroups[0].name })).getByRole('button', { name: 'Podcasts' }),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Under 15 min' }))
    expect(screen.getByRole<HTMLInputElement>('searchbox', { name: en.library.find }).value).toBe(
      'kind:podcast minutes:<15',
    )
    expect(screen.queryByRole('button', { name: en.mute })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.saveView }))
    await waitFor(() =>
      expect(calls.find((c) => c.url === '/api/v1/watchers' && c.method === 'POST')?.body).toBe(
        JSON.stringify({ name: 'Podcasts · Under 15 min', words: 'kind:podcast minutes:<15' }),
      ),
    )
  })

  it('keeps a search as a watcher', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.change(await openSearch(), { target: { value: 'gopher' } })
    fireEvent.click(await screen.findByRole('button', { name: en.watch }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items?show=all&watcher=w2')).toBe(true))
    expect(JSON.parse(calls.find((c) => c.url === '/api/v1/watchers' && c.method === 'POST')!.body!)).toEqual({
      name: '',
      words: 'gopher',
    })
  })

  it('mutes what is searched, and goes back to a list without it', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.change(await openSearch(), { target: { value: 'gopher' } })
    fireEvent.click(await screen.findByRole('button', { name: en.mute }))
    const dialog = within(await screen.findByRole('dialog', { name: en.muteSubject }))
    expect((dialog.getByLabelText(en.muteWords) as HTMLInputElement).value).toBe('gopher')
    const before = calls.length
    fireEvent.click(dialog.getByRole('button', { name: en.mute }))
    await waitFor(() => expect(calls.slice(before).some((c) => c.url === '/api/v1/items?show=unread')).toBe(true))
    expect(JSON.parse(calls.find((c) => c.url === '/api/v1/mutes?lang=en')!.body!)).toEqual({
      words: 'gopher',
      for: 'week',
    })
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.queryByRole('searchbox', { name: en.library.find })).toHaveProperty('value', '')
    expect(screen.getByText(en.mutedNow(1))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await waitFor(() => expect(calls.some((c) => c.method === 'DELETE' && c.url === '/api/v1/mutes/m1')).toBe(true))
  })

  it('shows five at a time, then asks: done, or keep going?', async () => {
    localStorage.clear()
    server(12)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    expect(await screen.findByText(en.fiveOf(5, 12))).toBeTruthy()
    expect(screen.queryByText('Article 6')).toBeNull()
    // The question comes only once the five are gone through.
    expect(screen.queryByRole('button', { name: en.nextFive })).toBeNull()
    await goThrough()
    expect(await screen.findByText(en.restStays(7))).toBeTruthy()
    // Read ones are not counted as in view: never "5 of 7", let alone more than there are.
    expect(screen.queryByText(en.fiveOf(5, 7))).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.nextFive }))
    expect(await screen.findByText('Article 6')).toBeTruthy()
    expect(screen.queryByText('Article 5')).toBeNull()
    await goThrough()
    fireEvent.click(await screen.findByRole('button', { name: en.enough }))
    expect(await screen.findByText(en.enoughToday)).toBeTruthy()
    expect(screen.queryByText('Article 6')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.keepGoing }))
    fireEvent.click(await screen.findByRole('button', { name: en.nextFive }))
    expect(await screen.findByText('Article 11')).toBeTruthy()
  })

  it('is a page that ends: it greets, says that is all, and brings five more only when asked', async () => {
    localStorage.clear()
    server(12)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('heading', { level: 1, name: /, Ada$/ })).toBeTruthy()
    expect(screen.getByText('Article 5')).toBeTruthy()
    expect(screen.queryByText('Article 6')).toBeNull()
    expect(screen.queryByText(en.fiveOf(5, 12))).toBeNull()
    expect(screen.getByRole('heading', { name: en.thatsAll })).toBeTruthy()
    // One is large, with the way in; once it is read the next one is.
    const large = () => screen.getByRole('button', { name: en.readThis }).closest('article')!
    expect(within(large()).getByRole('heading', { name: /Go 2/ })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.readThis }))
    fireEvent.click(await screen.findByRole('button', { name: en.back }))
    await waitFor(() => expect(within(large()).getByRole('heading', { name: /Article 2/ })).toBeTruthy())
    fireEvent.click(screen.getByRole('button', { name: en.nextFive }))
    expect(await screen.findByText('Article 6')).toBeTruthy()
    expect(screen.queryByText('Article 5')).toBeNull()
  })

  it('gives back what was left halfway, lets it go, and shows no highlight', async () => {
    const calls = server()
    const answer = globalThis.fetch
    const mark = (id: number, quote: string) => ({
      id,
      quote,
      at: 0,
      createdAt: '2026-03-01',
      keptId: 9,
      title: 'Kept Go',
    })
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const json = (v: unknown) => new Response(JSON.stringify(v))
      if (url === '/api/v1/halfway')
        return json({
          items: [{ id: 4, title: 'Half read', source: 'Go', url: '', summary: '', labels: [], read: true }],
        })
      if (url.startsWith('/api/v1/memory/given-back')) return json({ marks: [mark(1, 'small'), mark(2, 'fast')] })
      return answer(url, init)
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('button', { name: /Half read/ })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.letGo }))
    expect(screen.queryByRole('button', { name: /Half read/ })).toBeNull()
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/4' && c.body === '{"place":0}')).toBe(true))
    // Highlights come back in the memory only.
    expect(screen.queryByText('small')).toBeNull()
    expect(screen.queryByRole('button', { name: en.goBackOver })).toBeNull()
    expect(calls.some((c) => c.url.startsWith('/api/v1/memory/given-back'))).toBe(false)
  })

  it('goes on with the next best after days away, skips the rest and takes it back', async () => {
    const calls = server(12, true)
    const answer = globalThis.fetch
    let rest = 11
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const say = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
      const r = await answer(url, init)
      if (url === '/api/v1/today/skip-rest') {
        rest = 0
        return say({ changed: 11, undo: 'CODE' })
      }
      if (url === '/api/v1/items/bulk/undo') {
        rest = 11
        return new Response(null, { status: 204 })
      }
      if (url.startsWith('/api/v1/today?') || url.startsWith('/api/v1/today/again'))
        return say({ ...(await r.json()), away: { since: '', until: '', days: 9, rest } })
      return r
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByRole('heading', { name: en.welcomeBack('Ada') })
    const skip = () => screen.queryByRole('button', { name: en.skipRest })
    fireEvent.click(skip()!)
    await screen.findByText(en.many.skip(11))
    await waitFor(() => expect(skip()).toBeNull())
    // Nothing of those days is left to choose from: five more goes on as on any other day.
    fireEvent.click(screen.getByRole('button', { name: en.nextFive }))
    await waitFor(() =>
      expect(screen.getByRole<HTMLButtonElement>('button', { name: en.nextFive }).disabled).toBe(false),
    )
    expect(calls.some((c) => c.url.startsWith('/api/v1/today/again'))).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await waitFor(() => expect(skip()).toBeTruthy())
    expect(calls.findLast((c) => c.url === '/api/v1/items/bulk/undo')?.body).toBe('{"undo":"CODE"}')
    fireEvent.click(screen.getByRole('button', { name: en.nextFive }))
    await waitFor(() => expect(calls.some((c) => c.url.startsWith('/api/v1/today/again'))).toBe(true))
  })

  it('goes to Today with the logo, from the settings, an article and the drawer', async () => {
    server()
    history.replaceState(null, '', '/settings/account')
    const reader = <Reader words={en} me={ada} demo={false} version="0.8.0" onOut={() => {}} />
    const { rerender } = render(cloneElement(reader, { settings: { view: 'settings', section: 'account' } }))
    // The settings have a list of their own beside them, and so has an article.
    const app = () => within(screen.getAllByRole('complementary')[0])
    const today = () => app().getByRole('button', { name: en.tabToday }).getAttribute('aria-current')
    expect(today()).toBeNull()
    fireEvent.click(app().getByRole('button', { name: en.name }))
    expect(location.pathname).toBe('/')
    rerender(reader)
    expect(today()).toBe('page')
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    expect(await screen.findByRole('article', { name: 'Go 2' })).toBeTruthy()
    fireEvent.click(app().getByRole('button', { name: en.name }))
    await waitFor(() => expect(screen.queryByRole('article', { name: 'Go 2' })).toBeNull())
    fireEvent.click(app().getByRole('button', { name: en.explore }))
    fireEvent.click((await screen.findAllByRole('button', { name: en.menu }))[0])
    fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: en.name }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(today()).toBe('page')
  })

  it('goes back over a few highlights to the end, and asks first what one wants to be asked', async () => {
    const calls = server()
    const answer = globalThis.fetch
    const mark = (id: number, quote: string) => ({ id, quote, at: 0, createdAt: '2026-03-01', keptId: 9, title: 'Go' })
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      if (url.startsWith('/api/v1/memory/given-back'))
        return new Response(
          JSON.stringify({ marks: [mark(1, 'small things last'), { ...mark(2, 'be fast'), question: 'What to be?' }] }),
        )
      return answer(url, init)
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    fireEvent.click(await screen.findByRole('button', { name: en.goBackOver }))
    const sitting = within(await screen.findByRole('dialog', { name: en.goBackOver }))
    const said = (id: number) => calls.filter((c) => c.url === `/api/v1/marks/${id}`).map((c) => c.body)
    // Words to hide, chosen here, are kept.
    fireEvent.click(sitting.getByRole('button', { name: en.askMe }))
    fireEvent.click(sitting.getByRole('button', { name: 'things' }))
    fireEvent.click(sitting.getByRole('button', { name: en.save }))
    await waitFor(() => expect(said(1)).toEqual(['{"question":"","hide":[1]}']))
    // From then on they are covered until asked for.
    fireEvent.click(sitting.getByRole('button', { name: en.showAnswer }))
    fireEvent.click(sitting.getByRole('button', { name: en.laterAgain }))
    await waitFor(() => expect(said(1)[1]).toBe('{"again":"later"}'))
    // The question first, and no answer to give before the words are seen.
    expect(sitting.getByText('What to be?')).toBeTruthy()
    expect(sitting.queryByText(/fast/)).toBeNull()
    expect(sitting.queryByRole('button', { name: en.soonAgain })).toBeNull()
    fireEvent.click(sitting.getByRole('button', { name: en.showAnswer }))
    expect(sitting.getByText(/fast/)).toBeTruthy()
    fireEvent.click(sitting.getByRole('button', { name: en.neverAgain }))
    await waitFor(() => expect(said(2)).toEqual(['{"again":"never"}']))
    expect(sitting.getByText(en.thatsAll)).toBeTruthy()
  })

  it('asks before marking all read, and says how many', async () => {
    const calls = server(12)
    const marked = () => calls.filter((c) => c.url === '/api/v1/items/read')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: en.explore }))
    fireEvent.click(await screen.findByRole('button', { name: en.everything }))
    await screen.findByText('Article 5')
    fireEvent.click(await option(en.markAllRead))
    const ask = await screen.findByRole('dialog', { name: en.markAllAsk(12) })
    expect(within(ask).getByText(en.markAllBody(en.everything))).toBeTruthy()
    fireEvent.click(within(ask).getByRole('button', { name: en.cancel }))
    expect(screen.queryByRole('dialog', { name: en.markAllAsk(12) })).toBeNull()
    expect(marked()).toEqual([])
    fireEvent.click(await option(en.markAllRead))
    fireEvent.click(await screen.findByRole('button', { name: en.markAllSure(12) }))
    await waitFor(() => expect(marked().map((c) => c.body)).toEqual(['{"upTo":99}']))
    expect(screen.queryByRole('button', { name: en.markAllSure(12) })).toBeNull()
  })

  it('offers no five more when all that is left was put off, and says so', async () => {
    localStorage.clear()
    server(1, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByText('Article 9')
    act('Article 9', en.readLater)
    fireEvent.click(screen.getByRole('menuitem', { name: en.someday }))
    await waitFor(() => expect(screen.queryByText('Article 9')).toBeNull())
    // The page keeps its title and the way to the sidebar, and with few sources offers another.
    expect(screen.getByRole('heading', { level: 1 })).toBeTruthy()
    expect(screen.queryByRole('button', { name: en.nextFive })).toBeNull()
    fireEvent.click(screen.getAllByRole('button', { name: en.addSource }).at(-1)!)
    expect(screen.getByRole('dialog', { name: en.addSource })).toBeTruthy()
  })

  it('goes on without stops or proposals for who turned them off', async () => {
    localStorage.clear()
    server(12)
    const plain = fetch
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) =>
      url === '/api/v1/appearance'
        ? new Response(
            JSON.stringify({
              mode: 'system',
              light: 'builtin:opentodo-light',
              dark: 'builtin:opentodo-dark',
              accent: '',
              themes: [],
              fiveAtATime: false,
              suggestions: false,
            }),
          )
        : plain(url, init),
    )
    await settle(refreshAppearance)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    expect(await screen.findByText('Article 12')).toBeTruthy()
    await goThrough()
    expect(screen.queryByRole('button', { name: en.enough })).toBeNull()
    expect(screen.queryByText(en.suggestion('sponsor', 'Go', 6))).toBeNull()
    settle(forgetAppearance)
  })

  it('brings with five more what arrived since the list was read', async () => {
    localStorage.clear()
    server(12)
    firstLists(1, 5)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByText('Article 5')
    await goThrough()
    fireEvent.click(await screen.findByRole('button', { name: en.nextFive }))
    expect(await screen.findByText('Article 6')).toBeTruthy()
  })

  it('says that nothing is left when five more finds none', async () => {
    localStorage.clear()
    server(12)
    const left = firstLists(Infinity, 5)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByText('Article 5')
    await goThrough()
    left.unread = 0
    fireEvent.click(await screen.findByRole('button', { name: en.nextFive }))
    expect(await screen.findByText(en.nothingUnread)).toBeTruthy()
    expect(screen.queryByRole('button', { name: en.nextFive })).toBeNull()
  })

  it('puts the five of today first, says why to who asks, and chooses again', async () => {
    localStorage.clear()
    const calls = server(12, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByText('Article 9')).toBeTruthy()
    expect(screen.queryByText('Article 2')).toBeNull()
    // Behind its dots: every signal in a sentence.
    fireEvent.click(screen.getByRole('button', { name: en.whyAndActions('Article 9') }))
    const sheet = within(screen.getByRole('dialog', { name: 'Article 9' }))
    expect(sheet.getByText('Your rule: Go')).toBeTruthy()
    expect(sheet.getByText('Out 4 hours ago')).toBeTruthy()
    fireEvent(screen.getByRole('dialog', { name: 'Article 9' }), new Event('close'))
    expect(screen.queryByRole('dialog', { name: 'Article 9' })).toBeNull()
    // Why these: each with its reason, and from how many; what waits beyond them is not there.
    fireEvent.click(screen.getByRole('button', { name: en.whyThese }))
    const day = within(screen.getByRole('dialog', { name: en.whyThese }))
    expect(day.getByText(/^Out of 12 articles/)).toBeTruthy()
    expect(day.getByRole('button', { name: /Article 9/ })).toBeTruthy()
    expect(day.queryByText('Article 11')).toBeNull()
    fireEvent.click(day.getByRole('button', { name: en.chooseAgain }))
    expect(await day.findByText(new RegExp(en.chosenByAI))).toBeTruthy()
    expect(calls.some((c) => c.method === 'POST' && c.url.startsWith('/api/v1/today/again'))).toBe(true)
    fireEvent(screen.getByRole('dialog', { name: en.whyThese }), new Event('close'))
    fireEvent.click(screen.getByRole('button', { name: en.nextFive }))
    expect(await screen.findByText('Article 2')).toBeTruthy()
  })

  it('takes a skipped article out of the five, and brings it back with undo', async () => {
    localStorage.clear()
    const calls = server(12, true, 2)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByText('Article 9')
    act('Article 9', en.skip)
    await waitFor(() => expect(screen.queryByText('Article 9')).toBeNull())
    expect(screen.getByText('Article 8')).toBeTruthy()
    expect(calls.some((c) => c.url === '/api/v1/items/9' && c.body === '{"read":true}')).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    expect(await screen.findByText('Article 9')).toBeTruthy()
  })

  it('leaves out of the five what was skipped before, as the server says', async () => {
    localStorage.clear()
    server(12, true, 2, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByText('Article 8')).toBeTruthy()
    expect(screen.queryByText('Article 9')).toBeNull()
  })

  it('takes an article already opened out of the list to read when it is skipped', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    fireEvent.click(await screen.findByText('Go 2'))
    fireEvent.keyDown(document.body, { key: 'Escape' })
    const bar = within(await screen.findByRole('toolbar', { name: en.decisions('Go 2') }))
    fireEvent.click(bar.getByRole('button', { name: en.skip }))
    await waitFor(() => expect(screen.queryByRole('toolbar', { name: en.decisions('Go 2') })).toBeNull())
    // Undone, it is back as it was: read.
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    expect(await screen.findByRole('toolbar', { name: en.decisions('Go 2') })).toBeTruthy()
    expect(calls.some((c) => c.method === 'PATCH' && c.body === '{"read":false}')).toBe(false)
  })

  it('gives a thumb to any article, in the list and in the article, and takes it back', async () => {
    const calls = server()
    const sent = (method: string, body?: string) =>
      calls.filter((c) => c.method === method && c.url.startsWith('/api/v1/today/feedback/1') && c.body === body).length
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByRole('toolbar', { name: en.decisions('Go 2') })
    act('Go 2', en.lessLikeThis)
    // It is a thumb, not a skip: the article stays, and shows it.
    expect(await screen.findByRole('img', { name: en.lessLikeThis })).toBeTruthy()
    expect(sent('POST', '{"more":false}')).toBe(1)
    act('Go 2', en.lessLikeThis)
    await waitFor(() => expect(screen.queryByRole('img', { name: en.lessLikeThis })).toBeNull())
    expect(sent('DELETE')).toBe(1)
    // In the article: the list shows it too.
    fireEvent.click(screen.getByText('Go 2'))
    const page = within(await screen.findByRole('article', { name: 'Go 2' }))
    fireEvent.click(page.getByRole('button', { name: en.moreActions }))
    fireEvent.click(page.getByRole('button', { name: en.moreLikeThis }))
    await waitFor(() => expect(sent('POST', '{"more":true}')).toBe(1))
    fireEvent.click(page.getByRole('button', { name: en.back }))
    await waitFor(() => expect(screen.queryByRole('article', { name: 'Go 2' })).toBeNull())
    expect(screen.getByRole('img', { name: en.moreLikeThis })).toBeTruthy()
  })

  it('corrects a choice: less like this gives its place to another, and the corrections propose a rule', async () => {
    localStorage.clear()
    const calls = server(12, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByText('Article 9')
    act('Article 9', en.lessLikeThis)
    expect(await screen.findByText('Article 10')).toBeTruthy()
    await waitFor(() => expect(screen.queryByText('Article 9')).toBeNull())
    expect(calls.some((c) => c.url.startsWith('/api/v1/today/feedback/9') && c.body === '{"more":false}')).toBe(true)
    expect(await screen.findByText(en.proposeRule('sponsor', 2))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.yes }))
    await waitFor(() =>
      expect(calls.some((c) => c.url === '/api/v1/today/ideas/rule%3Asponsor' && c.body === '{"accept":true}')).toBe(
        true,
      ),
    )
  })

  it('keeps an article from its page', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    // On a phone the action sits under the thumb, with its word; the top bar has the same on a computer.
    const bar = await screen.findByRole('toolbar', { name: en.articleActions })
    fireEvent.click(within(bar).getByRole('button', { name: en.keep }))
    await waitFor(() =>
      expect(
        calls.some((c) => c.method === 'POST' && c.url === '/api/v1/memory' && c.body === '{"itemId":1,"category":""}'),
      ).toBe(true),
    )
    expect(await within(bar).findByRole('button', { name: en.kept })).toBeTruthy()
    expect(
      screen.getAllByRole('button', { name: en.kept }).filter((b) => b.hasAttribute('data-on')).length,
    ).toBeGreaterThan(1)
  })

  it('opens what is kept from its row, without leaving the list', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary()
    fireEvent.click(await inBar('Go 2', en.keep))
    await waitFor(async () => expect((await inBar('Go 2', en.kept)).hasAttribute('data-on')).toBe(true))
    fireEvent.click(await inBar('Go 2', en.kept))
    expect(location.pathname).toBe('/library')
    fireEvent.click(await screen.findByRole('button', { name: en.forget }))
    fireEvent.click(screen.getByRole('button', { name: en.forgetSure }))
    await waitFor(async () => expect((await inBar('Go 2', en.keep)).hasAttribute('data-on')).toBe(false))
  })

  it('says where an article is kept without leaving it', async () => {
    const calls = server()
    const sent = (method: string, url: string) => calls.filter((c) => c.method === method && c.url === url)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    const bar = await screen.findByRole('toolbar', { name: en.articleActions })
    fireEvent.click(within(bar).getByRole('button', { name: en.keep }))
    const button = await within(bar).findByRole('button', { name: en.kept })
    fireEvent.click(button)
    expect(location.pathname).toBe('/')
    expect(await screen.findByRole('toolbar', { name: en.articleActions })).toBeTruthy()

    // A page is in one collection, chosen among all or new.
    fireEvent.click(await screen.findByRole('button', { name: /^Collection:/ }))
    const all = await screen.findByRole('menu', { name: en.toCollection })
    expect(within(all).getByRole('menuitemcheckbox', { name: 'Tech › Go' }).getAttribute('aria-checked')).toBe('true')
    const named = all.parentElement!
    fireEvent.change(within(named).getByRole('textbox', { name: en.newLabel }), { target: { value: 'Tech/Web' } })
    fireEvent.click(within(named).getByRole('button', { name: en.add }))
    await waitFor(() => expect(sent('PATCH', '/api/v1/memory/9').at(-1)?.body).toBe('{"category":"Tech/Web"}'))

    // A click outside takes the menu away: the note is saved all the same.
    fireEvent.change(screen.getByRole('textbox', { name: en.keptNote }), { target: { value: 'For the post' } })
    fireEvent.mouseDown(document.body)
    await waitFor(() => expect(sent('PATCH', '/api/v1/memory/9').at(-1)?.body).toBe('{"note":"For the post"}'))
    expect(screen.queryByRole('textbox', { name: en.keptNote })).toBeNull()

    fireEvent.click(button)
    fireEvent.click(await screen.findByRole('button', { name: en.forget }))
    expect(sent('DELETE', '/api/v1/memory/9')).toEqual([])
    fireEvent.click(screen.getByRole('button', { name: en.forgetSure }))
    expect(await within(bar).findByRole('button', { name: en.keep })).toBeTruthy()
    expect(sent('DELETE', '/api/v1/memory/9').length).toBe(1)
  })

  it('puts a page among those to read, shared from the phone or by its address', async () => {
    const calls = server()
    const saved = () => calls.filter((c) => c.url === '/api/v1/saved').map((c) => c.body)
    history.replaceState(null, '', '/share?title=A+post&url=https%3A%2F%2Fexample.org%2Fpost')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: new RegExp(en.shareLater) }))
    fireEvent.click(await screen.findByRole('button', { name: en.savePage }))
    expect(saved()).toEqual(['{"url":"https://example.org/post","title":"A post"}'])
    fireEvent.change(screen.getByLabelText(en.addressOrText), { target: { value: 'example.org/other' } })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(saved()[1]).toBe('{"url":"example.org/other","title":""}')
  })

  it('saves what is pasted outside a field, in the collection written', async () => {
    const calls = server()
    history.replaceState(null, '', '/library')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByRole('button', { name: en.savePage })
    const paste = new Event('paste', { bubbles: true }) as ClipboardEvent & { clipboardData: unknown }
    Object.assign(paste, { clipboardData: { getData: () => 'Tides\nHigh at six.', files: [] } })
    fireEvent(document.body, paste)
    expect(((await screen.findByLabelText(en.addressOrText)) as HTMLTextAreaElement).value).toContain('High at six.')
    fireEvent.change(screen.getByLabelText(en.saveIn), { target: { value: 'Sea' } })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(calls.some((c) => c.url === '/api/v1/files?name=Tides.txt')).toBe(true)
    expect(calls.some((c) => c.method === 'PUT' && /^\/api\/v1\/items\/\d+\/labels\/Sea$/.test(c.url))).toBe(true)
  })

  it('adds anything from the plus of the sidebar: a source, files, or what was copied', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const add = async (what: string) => {
      fireEvent.click(await sidebar().findByRole('button', { name: en.add }))
      fireEvent.click(within(await screen.findByRole('dialog', { name: en.add })).getByRole('button', { name: what }))
    }
    await add(en.addFollow)
    fireEvent(await screen.findByRole('dialog', { name: en.addSource }), new Event('close'))

    const type = 'text/plain'
    const read = async () => [{ types: [type], getType: async () => ({ text: async () => 'go.dev/blog' }) }]
    Object.defineProperty(navigator, 'clipboard', { value: { read }, configurable: true })
    await add(en.addPaste)
    expect(((await screen.findByLabelText(en.addressOrText)) as HTMLTextAreaElement).value).toBe('go.dev/blog')
    fireEvent(screen.getByRole('dialog', { name: en.savePage }), new Event('close'))

    const files = [new File(['PK'], 'The harbour.epub'), new File(['Tides'], 'Tides.md')]
    fireEvent.change(sidebar().getByLabelText(en.addFiles), { target: { files } })
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/files?name=Tides.md')).toBe(true))
    expect(calls.some((c) => c.url === '/api/v1/files?name=The%20harbour.epub')).toBe(true)
    Reflect.deleteProperty(navigator, 'clipboard')
  })

  it('brings a book to read later', async () => {
    const calls = server()
    history.replaceState(null, '', '/share?title=A+post&url=https%3A%2F%2Fexample.org%2Fpost')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: new RegExp(en.shareLater) }))
    fireEvent.click(await screen.findByRole('button', { name: en.savePage }))
    const file = new File(['PK'], 'The harbour.epub')
    fireEvent.change(screen.getByLabelText(en.chooseFiles), { target: { files: [file] } })
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(calls.some((c) => c.url === '/api/v1/files?name=The%20harbour.epub')).toBe(true)
  })

  it('keeps a page shared from the phone, and opens it in the memory', async () => {
    const calls = server()
    history.replaceState(null, '', '/share?title=A+post&url=https%3A%2F%2Fexample.org%2Fpost')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: new RegExp(en.shareKeep) }))
    expect(await screen.findByRole('article', { name: 'Kept Go' })).toBeTruthy()
    expect(
      calls.some((c) => c.method === 'POST' && c.body === '{"url":"https://example.org/post","title":"A post"}'),
    ).toBe(true)
  })

  it('says what a Pocket file holds, then brings its links into the memory', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    fireEvent.click(await screen.findByRole('button', { name: en.keepPage }))
    fireEvent.change(screen.getByLabelText(`${en.importChoose}: ${en.importSaved}`), {
      target: { files: [new File(['PK'], 'pocket.zip')] },
    })
    expect(await screen.findByText('Pocket: 3 links')).toBeTruthy()
    expect(screen.getByText(en.importFeed(40))).toBeTruthy()
    expect(screen.getByText('2 new, 1 here already.')).toBeTruthy()
    const brought = () => calls.some((c) => c.method === 'POST' && c.url === '/api/v1/memory/import?uploads=part1')
    expect(brought()).toBe(false)
    const asked = () => calls.filter((c) => c.url === '/api/v1/labels').length
    const before = asked()
    fireEvent.click(screen.getByRole('button', { name: en.importDo }))
    await waitFor(() => expect(asked()).toBeGreaterThan(before))
    expect(await screen.findByText(en.textsWaiting(2))).toBeTruthy()
    expect(brought()).toBe(true)
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('takes the two files of a Reader library together', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    fireEvent.click(await screen.findByRole('button', { name: en.keepPage }))
    fireEvent.change(screen.getByLabelText(`${en.importChoose}: ${en.importSaved}`), {
      target: { files: [new File(['URL'], 'library.csv'), new File(['PK'], 'library.zip')] },
    })
    expect(await screen.findByText(en.importLater(1))).toBeTruthy()
    expect(calls.some((c) => c.url === '/api/v1/memory/import/preview?uploads=part1,part2')).toBe(true)
  })

  it('has one way to put an article aside for good: s keeps it, and there is no star', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(sidebar().queryByRole('button', { name: /^Saved/ })).toBeNull()
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    await waitFor(() => expect(screen.getAllByRole('button', { name: en.keep }).length).toBeGreaterThan(0))
    fireEvent.keyDown(document.body, { key: 's' })
    await waitFor(() => expect(screen.getAllByRole('button', { name: en.kept }).length).toBeGreaterThan(0))
    expect(calls.filter((c) => c.url === '/api/v1/memory' && c.method === 'POST').length).toBe(1)
    // Kept already: the key does nothing more.
    fireEvent.keyDown(document.body, { key: 's' })
    expect(calls.filter((c) => c.url === '/api/v1/memory' && c.method === 'POST').length).toBe(1)
  })

  it('goes to a place with g, and shows the keys of the screen first with ?', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findAllByText('Go 2')
    fireEvent.keyDown(document.body, { key: '?' })
    const sheet = within(await screen.findByRole('dialog', { name: en.allKeys }))
    expect(sheet.getAllByRole('heading', { level: 3 })[0].textContent).toBe(en.shortcutSections.list + en.shortcutsHere)
    // The keys belong to the sheet while it is open.
    fireEvent.keyDown(document.body, { key: 'g' })
    fireEvent.keyDown(document.body, { key: 'l' })
    expect(location.pathname).not.toBe('/library')
    fireEvent.click(sheet.getByRole('button', { name: en.close }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    const here = () =>
      within(sidebar().getByRole('navigation', { name: en.show }))
        .getAllByRole('button')
        .find((b) => b.getAttribute('aria-current'))?.textContent
    for (const [key, place] of [
      ['l', en.library.title],
      ['h', en.podcasts],
      ['e', en.explore],
      ['t', en.tabToday],
    ]) {
      fireEvent.keyDown(document.body, { key: 'g' })
      fireEvent.keyDown(document.body, { key })
      await waitFor(() => expect(here()).toBe(place))
    }
  })

  it('goes to a place and runs a command from the command bar', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findAllByText('Go 2')
    const ask = (text: string) => {
      fireEvent.keyDown(document.body, { key: 'k', ctrlKey: true })
      const field = screen.getByRole('combobox', { name: en.commandBar.title })
      fireEvent.change(field, { target: { value: text } })
      fireEvent.keyDown(field, { key: 'Enter' })
      expect(screen.queryByRole('combobox', { name: en.commandBar.title })).toBeNull()
    }
    ask(en.stats.title)
    await waitFor(() => expect(location.pathname).toBe('/statistics'))
    ask(en.newWatcher)
    expect(await screen.findByRole('dialog', { name: en.newWatcher })).toBeTruthy()
  })

  it('has its places without a count, and what is pinned', async () => {
    const calls = server(12, true, 2)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const places = within(await sidebar().findByRole('navigation', { name: en.show }))
    expect(places.getAllByRole('button').map((b) => b.textContent)).toEqual([
      en.tabToday,
      '', // the hourglass
      en.podcasts,
      en.library.title,
      en.labels,
      en.galaxy.title,
      en.tables.title,
      en.explore,
    ])
    // A source is unpinned from its list, and pinned again.
    await inList()
    fireEvent.click(await option(en.unpinIt))
    await waitFor(() => expect(sidebar().queryByRole('button', { name: /^Go/ })).toBeNull())
    fireEvent.click(await option(en.pinIt))
    expect((await sidebar().findByRole('button', { name: /^Go/ })).getAttribute('aria-current')).toBe('page')
    expect(
      JSON.parse(calls.findLast((c) => c.method === 'PUT' && c.url === '/api/v1/pins')!.body!).pins.at(-1),
    ).toEqual({
      kind: 'source',
      ref: expect.any(String),
    })
  })

  it('has the folders with their unread counts for who turned them on, in the drawer too', async () => {
    server()
    const plain = fetch
    const source = { url: '', title: '', siteUrl: '', every: 0 }
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
      if (url === '/api/v1/sources')
        return json({
          sources: [
            { ...source, id: 's1', name: 'Go', folder: '', unread: 2 },
            { ...source, id: 's2', name: 'Nature', folder: 'Science', unread: 3 },
            { ...source, id: 's3', name: 'Quanta', folder: 'Science', unread: 4 },
          ],
        })
      if (url === '/api/v1/pins')
        return json({
          pins: [
            { kind: 'watcher', ref: 'w1', name: 'SQLite' },
            { kind: 'folder', ref: 'Science', name: 'Science' },
          ],
          chosen: false,
        })
      if (url === '/api/v1/appearance')
        return json({
          mode: 'system',
          light: 'builtin:opentodo-light',
          dark: 'builtin:opentodo-dark',
          accent: '',
          themes: [],
          sidebarFolders: true,
        })
      return plain(url, init)
    })
    await settle(refreshAppearance)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const tree = within(await sidebar().findByRole('navigation', { name: en.sources }))
    const names = () =>
      tree
        .getAllByRole('button')
        .filter((b) => b.getAttribute('aria-label') !== en.arrange)
        .map((b) => b.textContent || b.getAttribute('aria-label'))
    expect(names()).toEqual([en.openFolder('Science'), 'Science7', 'Go2'])
    // The folder does not stand in for a pin as well.
    expect(within(sidebar().getByRole('navigation', { name: en.pinned })).getAllByRole('button')).toHaveLength(1)
    fireEvent.click(tree.getByRole('button', { name: en.openFolder('Science') }))
    expect(names()).toEqual([en.closeFolder('Science'), 'Science7', 'Nature3', 'Quanta4', 'Go2'])
    fireEvent.click(tree.getByRole('button', { name: /^Quanta/ }))
    expect(tree.getByRole('button', { name: /^Quanta/ }).getAttribute('aria-current')).toBe('page')
    expect(sidebar().getByRole('button', { name: en.explore }).getAttribute('aria-current')).toBeNull()

    // Closed, the folder is marked for the source it holds.
    fireEvent.click(tree.getByRole('button', { name: en.closeFolder('Science') }))
    expect(tree.getByRole('button', { name: /^Science/ }).getAttribute('aria-current')).toBe('page')
    fireEvent.click(tree.getByRole('button', { name: en.openFolder('Science') }))

    // In the drawer it is open as left, and its arrow does not close the drawer.
    fireEvent.click(await screen.findByRole('button', { name: en.menu }))
    const drawer = within(await screen.findByRole('dialog', { name: en.menu }))
    fireEvent.click(drawer.getByRole('button', { name: en.closeFolder('Science') }))
    fireEvent.click(drawer.getByRole('button', { name: en.openFolder('Science') }))
    fireEvent.click(drawer.getByRole('button', { name: /^Nature/ }))
    expect(screen.queryByRole('dialog', { name: en.menu })).toBeNull()
    localStorage.clear()
    settle(forgetAppearance)
  })

  it('opens on every unread article for who wants no five, and keeps the order and the filter they chose', async () => {
    const calls = server()
    const plain = fetch
    const source = { url: '', title: '', siteUrl: '', every: 0, unread: 1 }
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
      if (url.startsWith('/api/v1/sources')) {
        calls.push({ method: init?.method ?? 'GET', url, body: init?.body as string | undefined })
        return json({
          sources: [
            { ...source, id: 's1', name: 'Go', folder: '' },
            { ...source, id: 's2', name: 'Nature', folder: 'Science', show: 'read' },
          ],
          shows: { Science: 'all' },
        })
      }
      if (url === '/api/v1/appearance')
        return json({
          ...{ mode: 'system', light: 'builtin:opentodo-light', dark: 'builtin:opentodo-dark', accent: '', themes: [] },
          ...{ sidebarFolders: true, fiveFirst: false },
        })
      return plain(url, init)
    })
    await settle(refreshAppearance)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    // No five, and none asked for: the first place is what is unread.
    expect(await screen.findByRole('heading', { level: 1, name: en.unread })).toBeTruthy()
    expect(
      sidebar()
        .getByRole('button', { name: /^Unread/ })
        .getAttribute('aria-current'),
    ).toBe('page')
    expect(calls.some((c) => c.url.startsWith('/api/v1/today'))).toBe(false)

    const tree = within(await sidebar().findByRole('navigation', { name: en.sources }))
    fireEvent.click(tree.getByRole('button', { name: /^Science/ }))
    await waitFor(() => expect(calls.some((c) => /show=all.*folder=Science/.test(c.url))).toBe(true))
    fireEvent.click(tree.getByRole('button', { name: en.openFolder('Science') }))
    fireEvent.click(tree.getByRole('button', { name: /^Nature/ }))
    await waitFor(() => expect(calls.some((c) => /show=read.*source=s2/.test(c.url))).toBe(true))
    fireEvent.click(screen.getByRole('button', { name: en.all }))
    await waitFor(() =>
      expect(calls.findLast((c) => c.url === '/api/v1/items/order')?.body).toBe('{"source":"s2","show":"all"}'),
    )

    fireEvent.click(tree.getByRole('button', { name: en.arrange }))
    fireEvent.click(tree.getByRole('button', { name: en.moveUp('Go') }))
    const order = () => calls.findLast((c) => c.url === '/api/v1/sources/order')?.body
    await waitFor(() => expect(order()).toBe('{"folders":[{"folder":"Science","sources":["s2","s1"]}]}'))
    fireEvent.click(tree.getByRole('button', { name: en.byName }))
    await waitFor(() => expect(order()).toBe('{"folders":[]}'))
    localStorage.clear()
    settle(forgetAppearance)
  })

  /** Every unread article by date, with the counts, as a person who reads a whole list has it. */
  async function readingOn(look: Record<string, boolean> = {}) {
    const sent: [number, unknown][] = []
    server()
    const answer = globalThis.fetch
    const articles = [1, 2, 3, 4].map((id) => ({
      ...{ id, sourceId: 's1', source: 'Go', url: '', title: `Article ${id}`, summary: '', read: false, labels: [] },
      published: '2026-12-20T10:00:00Z',
    }))
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const json = (v: unknown) => new Response(JSON.stringify(v))
      const one = articles.find((a) => url === `/api/v1/items/${a.id}`)
      if (one && init?.method === 'PATCH') {
        sent.push([one.id, JSON.parse(String(init.body))])
        return json({})
      }
      if (one) return json({ item: { ...one, state: 'started', content: `<p>Text ${one.id}</p>` } })
      if (url.startsWith('/api/v1/items?')) return json({ items: articles, order: 'newest', upTo: 4 })
      if (url === '/api/v1/sources')
        return json({
          sources: [
            { ...{ id: 's1', url: '', name: 'Go', title: '', siteUrl: '', folder: '', unread: 4 } },
            { ...{ id: 'p1', url: '', name: 'Low Tide', title: '', siteUrl: '', folder: 'Shows' } },
          ].map((of) => (of.id === 'p1' ? { ...of, podcast: true, unread: 2, episodes: 2 } : of)),
        })
      if (url === '/api/v1/pins') return json({ pins: [{ kind: 'folder', ref: 'Shows', name: 'Shows' }], chosen: true })
      if (url === '/api/v1/appearance')
        return json({
          ...{ mode: 'system', light: 'builtin:opentodo-light', dark: 'builtin:opentodo-dark', accent: '', themes: [] },
          ...{ sidebarFolders: true, fiveFirst: false, fiveAtATime: false, ...look },
        })
      return answer(url, init)
    })
    await settle(refreshAppearance)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click((await screen.findAllByText('Article 1'))[0])
    const on = (n: number) => screen.findByRole('article', { name: `Article ${n}` })
    const press = (n: number, name: string) =>
      on(n).then((a) => fireEvent.click(within(a).getAllByRole('button', { name })[0]))
    const states = () => sent.map(([id, body]) => `${id} ${(body as { state?: string }).state}`)
    return { on, press, states }
  }
  const swipe = (at: Element, from: number, to: number, clientY = 300) => {
    const touch = { pointerType: 'touch', pointerId: 1, isPrimary: true, clientY: 300 }
    fireEvent.pointerDown(at, { ...touch, clientX: from })
    fireEvent.pointerUp(at, { ...touch, clientX: to, clientY })
  }

  it('reads a whole list without going back to it, and says how many are left', async () => {
    const { on, press, states } = await readingOn()
    const first = within(await on(1))
    expect(first.getByText(en.leftToRead(4))).toBeTruthy()
    expect((first.getByRole('button', { name: en.shortcuts.previousArticle }) as HTMLButtonElement).disabled).toBe(true)
    const side = within(document.querySelector<HTMLElement>('[data-sidebar]')!)
    expect(side.getByRole('button', { name: /^Unread/ }).textContent).toContain('4')
    expect(side.getByRole('button', { name: /^Podcasts/ }).textContent).toContain('2')
    expect(side.getAllByRole('button', { name: /^Shows/ })[0].textContent).toContain('2')

    // Going on and back says nothing of the article left behind.
    await press(1, en.shortcuts.nextArticle)
    await press(2, en.shortcuts.previousArticle)
    await press(1, en.shortcuts.nextArticle)
    await on(2)
    expect(states()).toEqual([])
    // What is decided opens the next, and is one less.
    await press(2, en.skip)
    expect(within(await on(3)).getByText(en.leftToRead(3))).toBeTruthy()

    // A finger: to the next and back, not when it scrolls, nor on what scrolls sideways.
    const text = async (n: number) => within(await on(n)).findByText(`Text ${n}`)
    swipe(await text(3), 300, 180, 500)
    swipe(await text(3), 300, 250)
    expect(await on(3)).toBeTruthy()
    swipe(await text(3), 300, 180)
    swipe(await text(4), 180, 300)
    swipe(await text(3), 300, 180)
    // After the last one, the list.
    await press(4, en.skip)
    await waitFor(() => expect(screen.queryByRole('article', { name: /^Article/ })).toBeNull())
    localStorage.clear()
    settle(forgetAppearance)
  })

  it('marks an article read on going to the next, and goes back to the list once it is decided, for who asks', async () => {
    const { on, press, states } = await readingOn({ readOnNext: true, advance: false })
    await press(1, en.shortcuts.nextArticle)
    await press(2, en.shortcuts.previousArticle)
    await on(1)
    expect(states()).toEqual(['1 read'])
    await press(1, en.shortcuts.nextArticle)
    await press(2, en.skip)
    await waitFor(() => expect(screen.queryByRole('article', { name: /^Article/ })).toBeNull())
    localStorage.clear()
    settle(forgetAppearance)
  })

  it('shows what was read of a source with nothing unread', async () => {
    const calls = server()
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) =>
      url.startsWith('/api/v1/items?') && url.includes('source=') && !/show=(all|read)/.test(url)
        ? (calls.push({ url } as (typeof calls)[number]), new Response(JSON.stringify({ items: [] })))
        : url === '/api/v1/pins'
          ? new Response(JSON.stringify({ pins: [{ kind: 'source', ref: 's1', name: 'Go' }], chosen: true }))
          : url === '/api/v1/sources'
            ? new Response(
                JSON.stringify({
                  sources: [
                    { id: 's1', name: 'Go', folder: '', unread: 0, url: '', title: 'Go', siteUrl: '', every: 0 },
                  ],
                }),
              )
            : answer(url, init),
    )
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: /^Go/ }))
    fireEvent.click(await screen.findByRole('button', { name: en.unread }))
    fireEvent.click(await screen.findByRole('button', { name: en.showRead }))
    await waitFor(() =>
      expect(calls.some((c) => c.url.includes('source=s1') && c.url.includes('show=read'))).toBe(true),
    )
    expect(screen.getByRole('button', { name: en.readOnes }).getAttribute('aria-pressed')).toBe('true')
  })

  it('looks around in Explore, and comes back to it from an article', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: en.explore }))
    const page = within(await screen.findByRole('main', { name: en.explore }))
    expect(location.pathname).toBe('/explore')
    fireEvent.click(await page.findByText('On a shelf'))
    fireEvent.click(await screen.findByRole('button', { name: en.back }))
    const again = within(await screen.findByRole('main', { name: en.explore }))
    // The history takes its step back a moment after the article has closed.
    await waitFor(() => expect(history.state?.article).toBeUndefined())
    // It stays, read, until the page is come to again.
    expect(again.getByText('On a shelf')).toBeTruthy()
    fireEvent.click(again.getAllByRole('button', { name: 'Tech' })[0])
    await waitFor(() => expect(calls.some((c) => c.url.includes('folder=Tech'))).toBe(true))
    expect(location.pathname).toBe('/')
  })

  it('has the podcasts in a place of their own, with the page of each', async () => {
    const calls = server()
    const answer = globalThis.fetch
    const episode = (id: number, title: string, position?: number) => ({
      id,
      sourceId: 'p1',
      source: 'Low Tide',
      title,
      url: '',
      summary: '',
      published: '2026-12-20T10:00:00Z',
      read: false,
      labels: [],
      enclosureUrl: '/sound.mp3',
      enclosureType: 'audio/mpeg',
      duration: 3600,
      position,
    })
    const podcast = { id: 'p1', url: '', name: 'Low Tide', title: '', siteUrl: '', folder: '', unread: 4, episodes: 4 }
    vi.stubGlobal('fetch', (url: string, init?: RequestInit) => {
      const json = (body: unknown) => Promise.resolve(new Response(JSON.stringify(body)))
      const items: Record<string, unknown[]> = {
        '/api/v1/halfway': [episode(71, 'The lighthouse', 1800)],
        '/api/v1/items?show=listening': [episode(72, 'The harbour', 60), episode(71, 'The lighthouse', 1800)],
        '/api/v1/items?show=episodes': [episode(73, 'The storm')],
        '/api/v1/items?show=later&q=kind': [{ ...episode(74, 'The wreck'), later: 'someday', state: 'later' }],
        '/api/v1/items?show=all&source=p1': [episode(71, 'The lighthouse', 1800), episode(75, 'The first one')],
      }
      const of = Object.keys(items).find((k) => url.startsWith(k))
      if (of) return json({ items: items[of], order: 'newest', upTo: 75 })
      if (url === '/api/v1/items/72' && !init?.method?.match(/PATCH/))
        return json({ item: episode(72, 'The harbour', 60) })
      if (url === '/api/v1/sources')
        return json({ sources: [{ ...podcast, podcast: true, about: 'Voices of the coast.' }] })
      return answer(url, init)
    })
    const play = vi.fn()
    render(
      <PlayerContext value={still(null, { play })}>
        <Reader words={en} me={ada} demo={false} onOut={() => {}} />
      </PlayerContext>,
    )
    fireEvent.click(await sidebar().findByRole('button', { name: en.podcasts }))
    const page = within(await screen.findByRole('main', { name: en.podcasts }))
    expect(location.pathname).toBe('/podcasts')
    // The one heard last opens the page.
    const on = within(await page.findByRole('region', { name: en.pickUp }))
    fireEvent.click(on.getByRole('button', { name: en.listen }))
    expect(play.mock.lastCall![0].id).toBe(71)
    fireEvent.click(page.getByRole('button', { name: `${en.listen}: The storm` }))
    expect(play.mock.lastCall![0].id).toBe(73)
    expect(page.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual([
      'The lighthouse',
      en.halfHeard,
      en.yourPodcasts,
      expect.stringContaining('20'),
      en.putOffEpisodes,
    ])
    // The whole player is there, and not only play.
    expect(on.getByRole('slider', { name: en.placeInEpisode })).toBeTruthy()
    expect(on.getByRole('button', { name: en.skipAhead(30) })).toBeTruthy()
    // Said to be heard, it leaves at once and the next one takes its place; it can come back.
    const goOn = () => within(page.getByRole('region', { name: en.pickUp }))
    fireEvent.click(on.getByRole('button', { name: en.markHeard }))
    expect(goOn().getByText('The harbour')).toBeTruthy()
    expect(page.queryByText('The lighthouse')).toBeNull()
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === '{"state":"read","position":0}')).toBe(true),
    )
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    expect(goOn().getByText('The lighthouse')).toBeTruthy()
    // One begun is not skipped, and with a pointer the dots do not say again what is beside them.
    const bar = within(goOn().getByRole('toolbar', { name: en.decisions('The lighthouse') }))
    expect((bar.getByRole('button', { name: en.skip }) as HTMLButtonElement).disabled).toBe(true)
    fireEvent.click(bar.getByRole('button', { name: en.whyAndActions('The lighthouse') }))
    expect(within(screen.getByRole('dialog')).queryByRole('button', { name: en.markHeard })).toBeNull()
    fireEvent(screen.getByRole('dialog'), new Event('close'))
    fireEvent.click(bar.getByRole('button', { name: en.markHeard }))
    expect(goOn().getByText('The harbour')).toBeTruthy()
    // And from its own page, which goes back to where the person was.
    fireEvent.click(goOn().getByRole('button', { name: 'The harbour' }))
    fireEvent.click(
      within(await screen.findByRole('article', { name: 'The harbour' })).getByRole('button', { name: en.markHeard }),
    )
    await waitFor(() => expect(page.queryByText('The harbour')).toBeNull())

    // Its own page has every episode, and marks them all heard.
    fireEvent.click(page.getAllByRole('button', { name: 'Low Tide' }).at(-1)!)
    const own = within(await screen.findByRole('main', { name: 'Low Tide' }))
    expect(location.pathname).toBe('/podcasts/p1')
    expect(await own.findByText('The first one')).toBeTruthy()
    expect(own.getByText('Voices of the coast.')).toBeTruthy()
    fireEvent.click(own.getByRole('button', { name: en.listOptions }))
    fireEvent.click(await screen.findByRole('button', { name: en.markAllHeard }))
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: en.markAllHeardSure(2) }))
    await waitFor(() =>
      expect(JSON.parse(calls.findLast((c) => c.url === '/api/v1/items/read')!.body!)).toEqual({
        source: 'p1',
        upTo: 75,
      }),
    )
    fireEvent.click(own.getByRole('button', { name: en.podcasts }))
    await waitFor(() => expect(location.pathname).toBe('/podcasts'))
  })

  it('marks the episodes of every podcast heard, or those of one folder', async () => {
    const calls = server()
    const answer = globalThis.fetch
    const source = { url: '', title: '', siteUrl: '', last: '2026-12-20T10:00:00Z' }
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      if (url !== '/api/v1/sources') return answer(url, init)
      const sources = [
        { ...source, id: 'p1', name: 'Low Tide', podcast: true, folder: 'Sea', unread: 3, episodes: 3 },
        { ...source, id: 'p2', name: 'High Tide', podcast: true, folder: '', unread: 2, episodes: 2 },
        { ...source, id: 's1', name: 'Harbour news', folder: 'Sea', unread: 4 },
      ]
      return new Response(JSON.stringify({ sources }))
    })
    const marked = () =>
      calls.filter((c) => c.url === '/api/v1/items/read').map((c) => JSON.parse(c.body!) as Record<string, unknown>)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: en.podcasts }))
    const page = within(await screen.findByRole('main', { name: en.podcasts }))
    const ask = async () => {
      fireEvent.click(await page.findByRole('button', { name: en.listOptions }))
      fireEvent.click(await screen.findByRole('button', { name: en.markAllHeard }))
      return within(await screen.findByRole('dialog', { name: en.markAllHeardAsk(5) }))
    }
    fireEvent.click((await ask()).getByRole('button', { name: en.markAllHeardSure(5) }))
    await waitFor(() => expect(marked()).toHaveLength(1))
    expect(marked()[0]).toMatchObject({ episodes: true })
    expect(marked()[0].folder).toBeUndefined()

    const dialog = await ask()
    fireEvent.change(dialog.getByRole('combobox', { name: en.markWhich }), { target: { value: '1' } })
    fireEvent.click(screen.getByRole('button', { name: en.markAllHeardSure(3) }))
    await waitFor(() => expect(marked()).toHaveLength(2))
    expect(marked()[1]).toMatchObject({ episodes: true, folder: 'Sea' })
  })

  const low = { id: 's1', name: 'Low Tide', podcast: true, last: '2026-12-20T10:00:00Z' }
  it.each([
    ['a podcast and a source with nothing yet', [low, { id: 's2', name: 'New' }], true],
    ['a podcast and a blog that is all read', [low, { id: 's2', name: 'Blog', last: '2026-12-20T10:00:00Z' }], false],
    ['sources with nothing yet', [{ id: 's2', name: 'New' }], false],
  ])('opens a folder of %s where it belongs', async (_, held, podcasts) => {
    server()
    const answer = globalThis.fetch
    const source = { url: '', title: '', siteUrl: '', folder: 'Shows', unread: 0 }
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      if (url === '/api/v1/pins')
        return new Response(JSON.stringify({ pins: [{ kind: 'folder', ref: 'Shows', name: 'Shows' }], chosen: true }))
      if (url !== '/api/v1/sources') return answer(url, init)
      return new Response(JSON.stringify({ sources: held.map((s) => ({ ...source, ...s })) }))
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    // The sources are read, so that the folder is known for what it holds.
    await waitFor(() => expect(screen.queryAllByText('Shows').length).toBeGreaterThan(0))
    fireEvent.click(await sidebar().findByRole('button', { name: /^Shows/ }))
    // The podcasts' place is the page; a folder's articles are a list in it.
    const place = podcasts ? (['main', en.podcasts] as const) : (['region', 'Shows'] as const)
    expect(await screen.findByRole(place[0], { name: place[1] })).toBeTruthy()
    expect(location.pathname).toBe(podcasts ? '/podcasts' : '/')
  })

  it('counts the episodes of a folder of podcasts, in the tree and pinned', async () => {
    server()
    const answer = globalThis.fetch
    const source = { url: '', title: '', siteUrl: '', folder: 'Shows' }
    const last = '2026-12-20T10:00:00Z'
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      if (url === '/api/v1/pins')
        return new Response(JSON.stringify({ pins: [{ kind: 'folder', ref: 'Shows', name: 'Shows' }], chosen: true }))
      if (url === '/api/v1/appearance')
        return new Response(
          JSON.stringify({
            ...{ mode: 'system', light: 'builtin:opentodo-light', dark: 'builtin:opentodo-dark', accent: '' },
            ...{ themes: [], sidebarFolders: true },
          }),
        )
      if (url !== '/api/v1/sources') return answer(url, init)
      const sources = [
        // One of its unread is a post with no sound.
        { ...source, id: 'p1', name: 'Low Tide', podcast: true, last, unread: 501, episodes: 500 },
        { ...source, id: 'p2', name: 'High Tide', podcast: true, last, unread: 13, episodes: 13 },
        { ...source, id: 's1', name: 'New', unread: 0 },
      ]
      return new Response(JSON.stringify({ sources }))
    })
    await settle(refreshAppearance)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    for (const name of [en.sources, en.pinned]) {
      const within_ = within(await sidebar().findByRole('navigation', { name }))
      expect((await within_.findByRole('button', { name: /^Shows/ })).textContent).toBe('Shows513')
    }
  })

  it('opens the page of a podcast from the address of its list', async () => {
    server()
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const r = await answer(url, init)
      if (url !== '/api/v1/sources') return r
      const { sources } = await r.json()
      return new Response(JSON.stringify({ sources: [{ ...sources[0], podcast: true }] }))
    })
    history.replaceState(null, '', '/?source=s1')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('main', { name: 'Go' })).toBeTruthy()
    expect(location.pathname).toBe('/podcasts/s1')
  })

  it('Back closes the article through the history, as a phone or the Android app goes back', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    await screen.findByRole('toolbar', { name: en.articleActions })
    expect(history.state?.article).toBe(1)
    fireEvent.click(screen.getByRole('button', { name: en.back }))
    await waitFor(() => expect(screen.queryByRole('toolbar', { name: en.articleActions })).toBeNull())
  })

  it('goes between places with the phone tab bar', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const places = await screen.findByRole('navigation', { name: en.places })
    expect(within(places).getByRole('button', { name: en.tabToday }).getAttribute('aria-current')).toBe('page')
    fireEvent.click(within(places).getByRole('button', { name: en.explore }))
    await waitFor(() =>
      expect(within(places).getByRole('button', { name: en.explore }).getAttribute('aria-current')).toBe('page'),
    )
    fireEvent.click(within(places).getByRole('button', { name: en.library.title }))
    await waitFor(() =>
      expect(within(places).getByRole('button', { name: en.library.title }).getAttribute('aria-current')).toBe('page'),
    )
  })

  it('the round button puts the keyboard on the search', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const field = await openSearch()
    expect(document.activeElement).toBe(field)
  })

  it('hides the tab bar on an article; Next is off with nothing left to read', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click((await screen.findAllByText('Go 2'))[0])
    const bar = await screen.findByRole('toolbar', { name: en.articleActions })
    expect(screen.queryByRole('navigation', { name: en.places })).toBeNull()
    expect(within(bar).getAllByRole('button')).toHaveLength(5)
  })

  it('opens the memory: the categories, what is kept with its highlight, and a kept page', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    // It opens on its shelves, and the list is behind one of them, or behind everything.
    expect(await screen.findByRole('button', { name: 'Tech' })).toBeTruthy()
    // What is written there is found there, in place of the shelves.
    const field = screen.getByRole('searchbox', { name: en.library.find })
    fireEvent.change(field, { target: { value: 'fast' } })
    expect(await screen.findByRole('button', { name: /Kept Go/ })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Tech' })).toBeNull()
    fireEvent.change(field, { target: { value: '' } })
    expect(await screen.findByRole('button', { name: 'Tech' })).toBeTruthy()
    fireEvent.click(await screen.findByRole('button', { name: en.memoryAll }))
    const row = await screen.findByRole('button', { name: /Kept Go/ })
    expect(within(row).getByText('small and fast')).toBeTruthy()
    expect(screen.getAllByRole('button', { name: /Tech/ }).length).toBeGreaterThan(0)
    fireEvent.click(row)
    expect(await screen.findByRole('heading', { name: 'Kept Go' })).toBeTruthy()
    await waitFor(() => expect(document.querySelector('mark[data-mark="3"]')?.textContent).toBe('small and fast'))
    // Linked: what is new about it, and what else kept is close to it; each opens.
    expect(screen.getByRole('heading', { name: en.echoesOfKept })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Kept Rust/ }))
    expect(await screen.findByRole('heading', { name: 'Kept Rust' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.listOptions }))
    fireEvent.click(await screen.findByRole('button', { name: en.orderMemory }))
    expect(await screen.findByText(en.ordered(2))).toBeTruthy()
    // A collection is a page of its own: its articles, then what is no article of a source.
    fireEvent.click(screen.getByRole('button', { name: 'Tech' }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/memory?category=Tech&pages=true')).toBe(true))
    expect(await screen.findByRole('heading', { level: 1, name: 'Tech' })).toBeTruthy()
    expect(calls.some((c) => c.url.startsWith('/api/v1/items?') && c.url.includes('label=Tech'))).toBe(true)
    expect(await screen.findByRole('heading', { name: en.pagesHere })).toBeTruthy()
    fireEvent.click(await screen.findByRole('button', { name: /Kept Go/ }))
    expect(await screen.findByRole('heading', { name: 'Kept Go' })).toBeTruthy()
  })

  it('goes back a step at a time in the memory, and never out of it at once', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    expect(location.pathname).toBe('/memory')
    fireEvent.click(await screen.findByRole('button', { name: en.memoryAll }))
    // What is in no collection takes the place of the whole.
    fireEvent.click((await screen.findAllByRole('button', { name: en.unplaced }))[0])
    expect(location.search).toBe('?category=-')
    fireEvent.click(await screen.findByRole('button', { name: /Kept Go/ }))
    expect(await screen.findByRole('heading', { name: 'Kept Go' })).toBeTruthy()
    history.back()
    await waitFor(() => expect(screen.queryByRole('heading', { name: 'Kept Go' })).toBeNull())
    expect(location.search).toBe('?category=-')
    history.back()
    await waitFor(() => expect(location.pathname + location.search).toBe('/memory'))
    expect(
      await within(await screen.findByRole('group', { name: en.library.which })).findByRole('button', {
        name: en.library.tabs.kept,
      }),
    ).toBeTruthy()

    // What was found on the first page is still found after one of it was opened.
    fireEvent.change(screen.getByRole('searchbox', { name: en.library.find }), { target: { value: 'fast' } })
    fireEvent.click(await screen.findByRole('button', { name: /Kept Go/ }))
    await screen.findByRole('heading', { name: 'Kept Go' })
    history.back()
    await waitFor(() => expect(location.search).toBe(''))
    expect(((await screen.findByRole('searchbox', { name: en.library.find })) as HTMLInputElement).value).toBe('fast')
  })

  it('opens the memory at an address, and its own way back stays in it', async () => {
    server()
    history.replaceState(null, '', '/memory?category=Tech&kept=9')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('heading', { name: 'Kept Go' })).toBeTruthy()
    fireEvent.click(screen.getAllByRole('button', { name: en.back }).at(-1)!)
    expect(await screen.findByRole('heading', { level: 1, name: 'Tech' })).toBeTruthy()
  })

  it('opens the collection that the address of a category names', async () => {
    const calls = server()
    history.replaceState(null, '', '/memory?category=Tech%2FGo')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('heading', { level: 1, name: 'Tech › Go' })).toBeTruthy()
    expect(calls.some((c) => c.url.startsWith('/api/v1/items?') && c.url.includes('label=Tech%2FGo'))).toBe(true)
    fireEvent.click(await screen.findByRole('button', { name: en.above('Tech') }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Tech' })).toBeTruthy()
  })

  it('opens a kept article as the article it is, and goes back to where it was found', async () => {
    server()
    keptArticle()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    fireEvent.change(await screen.findByRole('searchbox', { name: en.library.find }), { target: { value: 'fast' } })
    fireEvent.click(await screen.findByRole('button', { name: /Kept Go/ }))
    expect(await screen.findByRole('article', { name: 'Go 2' })).toBeTruthy()
    // All of its actions are there, and what the memory holds of it.
    expect(screen.getByRole('button', { name: en.moreActions })).toBeTruthy()
    history.back()
    await waitFor(() => expect(screen.queryByRole('article', { name: 'Go 2' })).toBeNull())
    expect(location.pathname).toBe('/memory')
    expect((screen.getByRole('searchbox', { name: en.library.find }) as HTMLInputElement).value).toBe('fast')
  })

  it('opens a kept article from an address, over the category it names', async () => {
    server()
    keptArticle()
    history.replaceState(null, '', '/memory?category=Tech&kept=9')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('article', { name: 'Go 2' })).toBeTruthy()
    history.back()
    await waitFor(() => expect(screen.queryByRole('article', { name: 'Go 2' })).toBeNull())
    expect(await screen.findByRole('heading', { level: 1, name: 'Tech' })).toBeTruthy()
  })

  it('shows the kept copy when its article cannot be read', async () => {
    server()
    keptArticle()
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', (url: string, init?: RequestInit) =>
      url === '/api/v1/items/1' ? Promise.reject(new TypeError('offline')) : answer(url, init),
    )
    history.replaceState(null, '', '/memory?kept=9')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    expect(await screen.findByRole('heading', { name: 'Kept Go' })).toBeTruthy()
  })

  it('goes back from a list to Explore, and from Explore to the list before it', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: en.explore }))
    fireEvent.click(await screen.findByRole('button', { name: 'Tech' }))
    await waitFor(() => expect(screen.queryByRole('main', { name: en.explore })).toBeNull())
    history.back()
    expect(await screen.findByRole('main', { name: en.explore })).toBeTruthy()
    history.back()
    // Today, where they came from, and not the folder.
    await waitFor(() =>
      expect(
        sidebar()
          .getByRole('button', { name: new RegExp(en.tabToday) })
          .getAttribute('aria-current'),
      ).toBe('page'),
    )
  })

  it('takes off what the AI put on an article with one button, and keeps a collection it made', async () => {
    const calls = server(1, false, 1, false, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await sidebar().findByRole('button', { name: /Space/ }))
    fireEvent.click(await screen.findByRole('button', { name: en.keepLabel }))
    await waitFor(() => expect(screen.queryByRole('button', { name: en.keepLabel })).toBeNull())
    expect(calls.some((c) => c.method === 'POST' && c.url === '/api/v1/labels/Space/keep')).toBe(true)
    fireEvent.click(await screen.findByRole('button', { name: /^Go 2/ }))
    fireEvent.click(await screen.findByRole('button', { name: en.removeAILabels }))
    expect(screen.queryByRole('button', { name: en.removeAILabels })).toBeNull()
    expect(screen.queryByRole('button', { name: new RegExp(en.removeLabel('Space')) })).toBeNull()
    expect(screen.getByRole('button', { name: en.removeLabel('later') })).toBeTruthy()
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'DELETE' && c.url === '/api/v1/items/1/ai-labels')).toBe(true),
    )
  })

  describe('collections from a card', () => {
    /** Opens the collections in the sheet of the article, as on a phone. */
    async function menu() {
      await inList()
      fireEvent.click((await screen.findAllByRole('button', { name: en.whyAndActions('Go 2') }))[0])
      const sheet = within(screen.getByRole('dialog', { name: 'Go 2' }))
      fireEvent.click(sheet.getByRole('button', { name: en.toCollection }))
      return sheet
    }
    const ticked = (sheet: Awaited<ReturnType<typeof menu>>, name: string) =>
      sheet.queryByRole('menuitemcheckbox', { name })?.getAttribute('aria-checked')
    const sent = (calls: ReturnType<typeof server>, method: string) =>
      calls.filter((c) => c.method === method && c.url.includes('/labels/')).map((c) => c.url)

    it('adds a new one with a button, and ticks it', async () => {
      const calls = server()
      render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
      const sheet = await menu()
      // A menu may hold only its items: what reads the screen would pass over a field in it.
      expect(sheet.getByRole('menu').contains(sheet.getByLabelText(en.newLabel))).toBe(false)
      fireEvent.change(sheet.getByLabelText(en.newLabel), { target: { value: ' Weekend ' } })
      fireEvent.click(sheet.getByRole('button', { name: en.add }))
      await waitFor(() => expect(ticked(sheet, 'Weekend')).toBe('true'))
      expect(sent(calls, 'PUT')).toEqual(['/api/v1/items/1/labels/Weekend'])
    })

    it('shows those it is in, and takes it out and back in', async () => {
      const calls = server()
      render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
      const sheet = await menu()
      expect(ticked(sheet, 'later')).toBe('true')
      fireEvent.click(sheet.getByRole('menuitemcheckbox', { name: 'later' }))
      await waitFor(() => expect(ticked(sheet, 'later')).toBe('false'))
      expect(sent(calls, 'DELETE')).toEqual(['/api/v1/items/1/labels/later'])
      // The same name in other capitals is that collection.
      fireEvent.change(sheet.getByLabelText(en.newLabel), { target: { value: 'LATER' } })
      fireEvent.click(sheet.getByRole('button', { name: en.add }))
      await waitFor(() => expect(ticked(sheet, 'later')).toBe('true'))
      expect(sent(calls, 'PUT')).toEqual(['/api/v1/items/1/labels/later'])
    })

    it('goes back to what it was when it is not saved, and says why', async () => {
      server()
      const answer = fetch
      vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) =>
        init.method === 'DELETE' && url.includes('/labels/')
          ? new Response(JSON.stringify({ error: { code: 'label', message: 'No such label.' } }), { status: 400 })
          : answer(url, init),
      )
      render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
      const sheet = await menu()
      fireEvent.click(sheet.getByRole('menuitemcheckbox', { name: 'later' }))
      expect(await screen.findByText('No such label.')).toBeTruthy()
      expect(screen.queryByRole('dialog', { name: 'Go 2' })).toBeNull()
      expect(ticked(await menu(), 'later')).toBe('true')
    })

    it('adds one at the end of the article with a button', async () => {
      const calls = server()
      render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
      await inList()
      fireEvent.click((await screen.findAllByRole('button', { name: /^Go 2/ }))[0])
      fireEvent.change(await screen.findByLabelText(en.newLabel), { target: { value: 'Weekend' } })
      fireEvent.click(within(screen.getByLabelText(en.newLabel).closest('form')!).getByRole('button', { name: en.add }))
      expect(await screen.findByRole('button', { name: en.removeLabel('Weekend') })).toBeTruthy()
      expect(sent(calls, 'PUT')).toEqual(['/api/v1/items/1/labels/Weekend'])
    })
  })

  it('says when an article follows up something kept', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    expect(await screen.findByText(en.echoOf('Kept Go'))).toBeTruthy()
  })

  it('chooses among what is kept, takes it out of the memory after asking, and brings it back', async () => {
    const calls = server()
    const answer = fetch
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const r = await answer(url, init)
      if (url === '/api/v1/items/bulk') return new Response(JSON.stringify({ changed: 1, undo: 'back' }))
      if (url === '/api/v1/items/bulk/undo') return new Response(null, { status: 204 })
      return r
    })
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    fireEvent.click(await screen.findByRole('button', { name: en.memoryAll }))
    await screen.findByRole('button', { name: /Kept Go/ })
    fireEvent.click(screen.getByRole('button', { name: en.listOptions }))
    fireEvent.click(await screen.findByRole('button', { name: en.many.select }))
    fireEvent.click(await screen.findByRole('checkbox', { name: /Kept Go/ }))
    const bar = within(screen.getByRole('toolbar', { name: en.many.bar }))
    fireEvent.click(bar.getByRole('button', { name: en.forget }))
    const ask = await screen.findByRole('dialog', { name: en.many.forgetAsk(1) })
    expect(calls.some((c) => c.url === '/api/v1/items/bulk')).toBe(false)
    fireEvent.click(within(ask).getByRole('button', { name: en.forget }))
    fireEvent.click(await screen.findByRole('button', { name: en.undo }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/bulk/undo')).toBe(true))
    const sent = JSON.parse(calls.find((c) => c.url === '/api/v1/items/bulk')!.body!)
    expect(sent).toMatchObject({ do: 'forget' })
    expect(sent.kept).toHaveLength(1)
  })

  it('files the article the keys are on with c', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByText('Go 2')
    fireEvent.keyDown(document.body, { key: 'j' })
    fireEvent.keyDown(document.body, { key: 'c' })
    const sheet = within(await screen.findByRole('dialog', { name: en.toCollection }))
    fireEvent.change(sheet.getByLabelText(en.newLabel), { target: { value: 'Weekend' } })
    fireEvent.click(sheet.getByRole('button', { name: en.add }))
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PUT' && /\/items\/\d+\/labels\/Weekend$/.test(c.url))).toBe(true),
    )
  })

  it('opens an article that follows up something kept, from its kept page', async () => {
    server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await openLibrary('kept')
    fireEvent.click(await screen.findByRole('button', { name: en.memoryAll }))
    fireEvent.click(await screen.findByRole('button', { name: /Kept Go/ }))
    const echoes = await screen.findByRole('region', { name: en.echoesOfKept })
    fireEvent.click(within(echoes).getByRole('button', { name: /^Go 2/ }))
    expect(await screen.findByRole('article', { name: 'Go 2' })).toBeTruthy()
  })
})

/** Over server(): what is kept is an article, which its own words do not find. */
function keptArticle() {
  const answer = globalThis.fetch
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    if (url === '/api/v1/items?show=all&q=fast') return new Response(JSON.stringify({ items: [] }))
    const r = await answer(url, init)
    if (!/^\/api\/v1\/memory(\/9$|\?|$)/.test(url)) return r
    const { kept } = await r.json()
    const as = (k: object) => ({ ...k, itemId: 1 })
    return new Response(JSON.stringify({ kept: Array.isArray(kept) ? kept.map(as) : as(kept) }))
  })
}

/** Skips every article in view, as a person going through the five. */
/** Over server(): the first `times` lists hold only their first `n` articles, and the unread count can be changed. */
function firstLists(times: number, n: number) {
  const answer = globalThis.fetch
  const left: { unread?: number } = {}
  let asked = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    const r = await answer(url, init)
    if (url.startsWith('/api/v1/items?') && asked++ < times)
      return new Response(JSON.stringify({ items: (await r.json()).items.slice(0, n) }))
    if (url.startsWith('/api/v1/sources') && left.unread !== undefined) {
      const { sources } = await r.json()
      return new Response(JSON.stringify({ sources: sources.map((s: object) => ({ ...s, unread: left.unread })) }))
    }
    return r
  })
  return left
}

async function goThrough() {
  for (const b of screen.getAllByRole('button', { name: en.skip })) fireEvent.click(b)
  await waitFor(() => expect(screen.queryAllByRole('button', { name: en.skip })).toHaveLength(0))
}

describe('the columns', () => {
  afterEach(() => localStorage.clear())
  const stored = () => JSON.parse(localStorage.getItem('otr.columns') ?? '{}')
  const reader = () => render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)

  it('folds the sidebar to icons, keeps its places, and remembers', async () => {
    server()
    reader()
    await screen.findByText('Go 2')
    fireEvent.click(screen.getByRole('button', { name: en.hideSidebar }))
    expect(screen.getByRole('button', { name: en.showSidebar }).getAttribute('aria-expanded')).toBe('false')
    expect(screen.getAllByRole('button', { name: en.explore }).length).toBeTruthy()
    expect(screen.queryByRole('navigation', { name: en.pinned })).toBeNull()
    expect(screen.queryByRole('separator', { name: en.resizeSidebar })).toBeNull()
    cleanup()
    reader()
    await screen.findByText('Go 2')
    fireEvent.keyDown(document.body, { key: '[' })
    expect(screen.getByRole('navigation', { name: en.pinned })).toBeTruthy()
    expect(stored().strip).toBe(false)
  })

  it("ends with the person's other apps, folded or not, and keeps them when the server is away", async () => {
    server()
    const answer = fetch
    let away = false
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      if (url !== '/api/v1/opentodo/apps') return answer(url, init)
      if (away) throw new TypeError('away')
      const apps = [
        { app: 'opentodo', url: 'https://todo.test' },
        { app: 'family', url: 'https://home.test' },
      ]
      return new Response(JSON.stringify({ apps }), { status: 200 })
    })
    const ui = reader()
    const row = () => screen.getByRole('navigation', { name: en.yourApps })
    const names = () => within(row()).getAllByRole('link')
    await screen.findByRole('navigation', { name: en.yourApps })
    expect(names().map((a) => [a.getAttribute('aria-label'), a.getAttribute('href')])).toEqual([
      ['OpenTodo', 'https://todo.test'],
      ['OpenTodo Family', 'https://home.test'],
    ])
    away = true
    fireEvent.click(screen.getByRole('button', { name: en.hideSidebar }))
    expect(names()).toHaveLength(2)
    ui.unmount()
  })

  it('sizes the sidebar from the keyboard, within its limits', async () => {
    server()
    reader()
    await screen.findByText('Go 2')
    const edge = screen.getByRole('separator', { name: en.resizeSidebar })
    fireEvent.keyDown(edge, { key: 'Home' })
    expect(stored().sidebar).toBe(13)
    expect(edge.getAttribute('aria-valuenow')).toBe('13')
    expect(edge.parentElement!.style.getPropertyValue('--col-w')).toBe('13rem')
  })

  it('gives an article the whole window, and the list beside it when asked', async () => {
    server()
    reader()
    await inList()
    fireEvent.click(await screen.findByText('Go 2'))
    expect(screen.queryByRole('separator', { name: en.resizeArticle })).toBeNull()
    fireEvent.click(await screen.findByRole('button', { name: en.showList }))
    expect(screen.getByRole('separator', { name: en.resizeArticle })).toBeTruthy()
    fireEvent.keyDown(document.body, { key: ']' })
    expect(stored().one).toBe(true)
  })

  it('leaves [ and ] to a field being typed in', async () => {
    server()
    reader()
    await screen.findByText('Go 2')
    await openSearch()
    fireEvent.keyDown(screen.getByRole('searchbox'), { key: '[' })
    expect(localStorage.getItem('otr.columns')).toBeNull()
  })

  it('opens with the usual columns when what was kept cannot be read', async () => {
    localStorage.setItem('otr.columns', '{"sidebar":"wide",')
    server()
    reader()
    await screen.findByText('Go 2')
    expect(screen.getByRole('button', { name: en.hideSidebar })).toBeTruthy()
  })
})

describe('the order of a list', () => {
  const turned = async () => (await option(en.oldestFirst)).getAttribute('aria-pressed')
  const lists = (calls: { url: string }[]) => calls.filter((c) => c.url.startsWith('/api/v1/items?'))

  it('turns a list around, and Today keeps its own order', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findByText('Go 2')
    expect(screen.queryByRole('button', { name: en.oldestFirst })).toBeNull()
    fireEvent.click(sidebar().getByRole('button', { name: en.explore }))
    fireEvent.click(await screen.findByRole('button', { name: en.everything }))
    fireEvent.click(await option(en.oldestFirst))
    await waitFor(async () => expect(await turned()).toBe('true'))
    expect(lists(calls).at(-1)!.url).toBe('/api/v1/items?show=all&order=oldest')
    expect(calls.some((c) => c.method === 'PUT')).toBe(false)
    fireEvent.click(sidebar().getByRole('button', { name: new RegExp(en.tabToday) }))
    await waitFor(() => expect(lists(calls).at(-1)!.url).toBe('/api/v1/items?show=unread'))
  })

  it('is remembered for a source', async () => {
    history.replaceState(null, '', '/?source=s1')
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await option(en.oldestFirst))
    await waitFor(async () => expect(await turned()).toBe('true'))
    expect(calls.find((c) => c.method === 'PUT')).toMatchObject({
      url: '/api/v1/items/order',
      body: '{"source":"s1","order":"oldest"}',
    })
    expect(lists(calls).at(-1)!.url).toBe('/api/v1/items?show=all&source=s1&order=chosen')
    fireEvent.click(await option(en.oldestFirst))
    await waitFor(async () => expect(await turned()).toBe('false'))
  })
})

describe('an article in another language', () => {
  it('is translated until it is whole, in its place, and goes back', async () => {
    const calls = server()
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: /^Go 2/ }))
    fireEvent.click(await screen.findByRole('button', { name: en.moreActions }))
    fireEvent.click(await screen.findByRole('button', { name: en.translate }))
    await screen.findByText(en.translatedBy('llama3.2'))
    expect(screen.getByRole('heading', { name: 'Vai 2' })).toBeTruthy()
    expect(screen.getByText('Fatto 10')).toBeTruthy()
    expect(calls.filter((c) => c.url === '/api/v1/items/1/translation')).toHaveLength(2)
    fireEvent.change(screen.getByRole('combobox', { name: en.translateInto }), { target: { value: 'es' } })
    await waitFor(() => expect(calls.at(-1)).toMatchObject({ body: '{"lang":"es"}' }))
    expect((await screen.findByText('Fatto 15')).closest('[lang=es]')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.showOriginal }))
    expect(screen.queryByText('Fatto 15')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.moreActions }))
    fireEvent.click(await screen.findByRole('button', { name: en.translate }))
    await waitFor(() => expect(calls.at(-1)).toMatchObject({ body: '{"lang":"es"}' })) // as chosen last
    localStorage.clear()
  })
})

describe('opening an episode', () => {
  const opens = async (silent: boolean) => {
    const calls = server()
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const r = await answer(url, init)
      if (!url.startsWith('/api/v1/items')) return r
      const sound = { enclosureUrl: 'https://pod.test/1.mp3', enclosureType: 'audio/mpeg' }
      if (r.status === 204) return r
      const { items, item } = await r.json()
      if (item) return new Response(JSON.stringify({ item: { ...item, ...sound } }))
      return new Response(JSON.stringify({ items: items.map((i: object) => ({ ...i, ...sound })) }))
    })
    render(
      <PlayerContext value={silent ? null : still(null)}>
        <Reader words={en} me={ada} demo={silent} onOut={() => {}} />
      </PlayerContext>,
    )
    fireEvent.click(await screen.findByRole('button', { name: /^Go 2/ }))
    await waitFor(() => expect(calls.some((c) => c.url === '/api/v1/items/1' && c.method === 'GET')).toBe(true))
    await waitFor(() => expect(document.querySelector('.article')).toBeTruthy())
    fireEvent.scroll(document)
    await settle(() => new Promise((done) => setTimeout(done, 400)))
    return calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ state: 'read' }))
  }

  it('is not read at the end of its words: hearing it is', async () => expect(await opens(false)).toBe(false))
  it('is read at the end of its words where nothing plays', async () => expect(await opens(true)).toBe(true))
})

describe('dragging an article', () => {
  beforeEach(() =>
    vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} })),
  )
  afterEach(() => Reflect.deleteProperty(document, 'elementFromPoint'))
  const target = (to: string) => document.querySelector<HTMLElement>(`[data-drop="${to}"]`)
  /** Presses the article's title, takes it away and lets go over a target. */
  async function drag(to: string, cancel = false) {
    const title = screen.getAllByText('Go 2')[0]
    fireEvent.pointerDown(title, { pointerId: 1, pointerType: 'mouse', button: 0, clientX: 300, clientY: 100 })
    fireEvent.pointerMove(window, { pointerId: 1, clientX: 280, clientY: 100 })
    await waitFor(() => expect(target(to)).toBeTruthy())
    document.elementFromPoint = () => target(to)
    fireEvent.pointerMove(window, { pointerId: 1, clientX: 60, clientY: 200 })
    expect(target(to)!.hasAttribute('data-drop-over')).toBe(true)
    if (cancel) fireEvent.keyDown(window, { key: 'Escape' })
    fireEvent.pointerUp(window, { pointerId: 1, clientX: 60, clientY: 200 })
    expect(target(to)).toBeNull()
    await new Promise((r) => setTimeout(r)) // the click that follows letting go is swallowed
  }
  const sent = (calls: ReturnType<typeof server>, method: string, url: string, body?: unknown) =>
    waitFor(() =>
      expect(
        calls.some((c) => c.method === method && c.url === url && (!body || c.body === JSON.stringify(body))),
      ).toBe(true),
    )

  it('puts it off, in a collection or in the memory, and Escape lets go', async () => {
    const calls = server(1, false, 1, false, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await screen.findAllByText('Go 2')
    await drag('later:someday', true)
    expect(calls.some((c) => c.method === 'PATCH')).toBe(false)
    await drag('label:Space')
    await sent(calls, 'PUT', '/api/v1/items/1/labels/Space')
    fireEvent.click(screen.getByRole('button', { name: en.undo }))
    await sent(calls, 'DELETE', '/api/v1/items/1/labels/Space')
    await drag('memory:')
    await sent(calls, 'POST', '/api/v1/memory', { itemId: 1, category: '' })
    await drag('later:someday')
    await sent(calls, 'PATCH', '/api/v1/items/1', { later: 'someday' })
  })

  it('moves from the collection shown to another, and makes a new one', async () => {
    const calls = server(1, false, 1, false, true)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    const mine = within(await screen.findByRole('navigation', { name: en.pinned }))
    fireEvent.click(mine.getByRole('button', { name: /^later/ }))
    await waitFor(() => expect(calls.some((c) => c.url.includes('label=later'))).toBe(true))
    await screen.findAllByText('Go 2')
    await drag('new-label')
    fireEvent.change(screen.getByLabelText(en.collectionName), { target: { value: 'Fresh' } })
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: en.add }))
    await sent(calls, 'PUT', '/api/v1/items/1/labels/Fresh')
    await sent(calls, 'DELETE', '/api/v1/items/1/labels/later')
    expect(screen.getByText(en.movedCollection('later', 'Fresh'))).toBeTruthy()
    expect(screen.queryByText('Go 2')).toBeNull()
  })

  it('brings back now what was put off', async () => {
    const calls = server(1, false, 1, false, false, 'someday')
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findAllByText('Go 2')
    await drag('later:')
    await sent(calls, 'PATCH', '/api/v1/items/1', { later: '' })
  })
})

describe('the cards view', () => {
  afterEach(() => localStorage.clear())
  const reader = () => render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
  const row = () => document.querySelector('li[data-id="1"]')!

  it('shows one line for each article on a computer, with every decision, and remembers it', async () => {
    localStorage.clear()
    vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} }))
    server(3)
    render(<Reader words={en} me={ada} demo={false} onOut={() => {}} />)
    await inList()
    await screen.findByRole('button', { name: /^Article 3/ })
    expect(document.querySelector('.compact-row')).toBeNull()
    fireEvent.click(await option(en.compactView))
    expect(document.querySelectorAll('.compact-row')).toHaveLength(3)
    expect(await inBar('Article 3', en.skip)).toBeTruthy()
    expect(localStorage.getItem('otr.look')).toBe('compact')
    // The library starts so.
    await openLibrary()
    await waitFor(() => expect(document.querySelectorAll('.compact-row')).toHaveLength(3))
  })

  it('goes through what fits in the time there is, from one article to the next and to its end', async () => {
    const calls = server(3)
    const answer = fetch
    const one = (id: number) => ({
      item: {
        id,
        title: `Piece ${id}`,
        source: 'Go',
        sourceId: `s${id}`,
        url: '',
        summary: 'Short',
        labels: [],
        read: false,
      },
      as: 'read',
      minutes: 5,
      why: 'new',
    })
    const asked: string[] = []
    vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
      const id = /^\/api\/v1\/items\/(\d)$/.exec(url)?.[1]
      if (id && !init?.method?.startsWith('P')) return new Response(JSON.stringify({ item: one(Number(id)).item }))
      if (!url.startsWith('/api/v1/sitting')) return answer(url, init)
      asked.push(url)
      return new Response(JSON.stringify({ minutes: 15, takes: 10, pieces: [one(1), one(2)], others: [one(3)] }))
    })
    const player = still(null)
    const sitting = createSitting(player, { item: async () => Promise.reject(new Error()) })
    render(
      <PlayerContext value={player}>
        <SittingContext value={sitting}>
          <Reader words={en} me={{ email: 'a@b.c', name: 'A' }} version="1" demo={false} onOut={() => {}} />
        </SittingContext>
      </PlayerContext>,
    )
    fireEvent.click((await screen.findAllByRole('button', { name: en.time.title(15) }))[0])
    expect(location.pathname).toBe('/time')
    fireEvent.change(screen.getByRole('slider', { name: en.time.howLong }), { target: { value: '1' } })
    fireEvent.click(await screen.findByRole('button', { name: en.time.another('Piece 1') }))
    fireEvent.click(screen.getByRole('button', { name: en.time.begin }))
    expect(asked.at(-1)).toContain('minutes=10&for=both&speed=1.2&voice=true')
    // The one that took its place opens, and the other is offered after it.
    expect(await screen.findByRole('article', { name: 'Piece 3' })).toBeTruthy()
    const after = within(screen.getByRole('region', { name: en.time.then }))
    expect(after.getByText('Piece 2')).toBeTruthy()
    fireEvent.click(after.getByRole('button', { name: en.goOn }))
    expect(await screen.findByRole('article', { name: 'Piece 2' })).toBeTruthy()
    expect(calls.some((c) => c.method === 'PATCH' && c.url === '/api/v1/items/3' && c.body?.includes('read'))).toBe(
      true,
    )
    fireEvent.click(screen.getByRole('button', { name: en.time.finish }))
    expect(await screen.findByRole('heading', { name: en.time.over(10) })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.done }))
    expect(sitting.shown()).toBeNull()
    expect(location.pathname).toBe('/')
  })

  it('turns a list into cards, decides from a card, and remembers the choice', async () => {
    const calls = server(3)
    reader()
    await inList()
    await screen.findAllByText('Go 2')
    expect(row().querySelector('article')).toBeNull()
    const toggle = () => option(en.cardsView)
    expect((await toggle()).getAttribute('aria-pressed')).toBe('false')
    fireEvent.click(await toggle())
    expect((await toggle()).getAttribute('aria-pressed')).toBe('true')
    expect(row().querySelector('article time')).toBeTruthy()
    expect(localStorage.getItem('otr.look')).toBe('cards')
    // The dots of a card open its reasons and actions; skip marks it read without opening it.
    act('Go 2', en.skip)
    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PATCH' && c.body === JSON.stringify({ read: true }))).toBe(true),
    )
    // Kept on the device: the list is still cards when Read is opened again.
    cleanup()
    reader()
    await inList()
    await screen.findAllByText('Article 2')
    expect((await toggle()).getAttribute('aria-pressed')).toBe('true')
    expect(row().querySelector('article')).toBeTruthy()
    fireEvent.click(await toggle())
    expect(row().querySelector('article')).toBeNull()
    expect(localStorage.getItem('otr.look')).toBe('rows')
  })
})
