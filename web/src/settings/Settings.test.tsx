import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { App } from '../App'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
})

const owner = { id: 'u1', email: 'a@b.c', name: 'Ada', role: 'owner' as const }

const go = {
  id: 's1',
  url: 'https://go.dev/blog/feed.atom',
  name: 'Go',
  title: 'Go',
  siteUrl: 'https://go.dev',
  folder: 'Tech',
  unread: 3,
  lastFetch: '2026-12-20T10:00:00Z',
  every: 0,
  weeks: [3, 4, 2, 5, 3, 4, 6, 7],
  openedWeeks: [1, 1, 0, 2, 1, 1, 2, 3],
  articles30: 20,
  opened30: 7,
  weight: 0,
  care: 'loved',
}
const care = {
  all: 1,
  folders: 1,
  groups: { broken: 0, quiet: 0, never: 0, loved: 1 },
  week: { articles: 7, opened: 3, few: 1 },
}
const preview = {
  url: 'https://sea.test/feed',
  title: 'Ocean Daily',
  siteUrl: 'https://sea.test',
  following: false,
  perDay: 2.4,
  minutes: 3,
  articles: [{ title: 'Whales sing', url: 'https://sea.test/1', published: '2026-12-21T10:00:00Z' }],
  folder: 'Tech',
  alike: ['Go'],
  cites: [{ site: 'example.org', times: 4 }],
}

function server(sources: unknown[] = []) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url === '/api/v1/rules' && init.method === 'POST')
      return json({ rule: { id: 'r2', hits: 0, ...JSON.parse(String(init.body)) }, applied: 1 })
    if (url === '/api/v1/rules')
      return json({ rules: [{ id: 'r1', sourceId: '', field: 'title', words: ['sponsor'], action: 'read', hits: 3 }] })
    if (url === '/api/v1/sources' && init.method === 'POST')
      return new Response(JSON.stringify({ source: { ...go, id: 's2', name: 'Ocean Daily' } }), { status: 201 })
    if (url === '/api/v1/sources' || url === '/api/v1/sources/bulk') return json({ sources, care })
    if (url === '/api/v1/sources/preview') return json({ preview })
    if (url === '/api/v1/fetching')
      return json({ every: init.method === 'PUT' ? 60 : 30, choices: [15, 30, 60, 180, 360, 720, 1440] })
    if (url === '/api/v1/sources/refresh') return json({ due: 4 })
    if (url.endsWith('/every')) return json({ sources })
    if (url === '/api/v1/labels') return json({ labels: [{ label: 'later', unread: 1 }] })
    if (url === '/api/v1/suggestions')
      return json({ suggestions: [{ key: 'k', sourceId: 's1', source: 'Go', word: 'webinar', skipped: 5 }] })
    if (url === '/api/v1/rules/preview')
      return json({ matches: 2, days: 30, items: [{ id: 9, source: 'Go', title: 'Crypto is back', labels: [] }] })
    if (url === '/api/v1/ai/try') return json({ chat: { ok: true, model: 'claude-opus-5-5', answer: 'OK' } })
    if (url === '/api/v1/ai' && init.method === 'PUT')
      return json({ ...JSON.parse(String(init.body)), hasKey: true, ready: true, embed: 'words' })
    if (url === '/api/v1/ai')
      return json({
        provider: 'anthropic',
        baseUrl: 'https://api.anthropic.com',
        model: 'claude-opus-5-5',
        hasKey: true,
        ready: true,
        tag: false,
        embed: 'words',
      })
    if (url === '/api/v1/people') return json({ people: [owner] })
    return json({})
  })
  return calls
}

const status = async () => ({ version: '0.4.0', demo: false, setup: false, me: owner })

describe('Settings', () => {
  it('is a page with its sections, each at its own address', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings')
    render(<App words={en} load={status} />)
    const list = await screen.findByRole('navigation', { name: en.settingsSections })
    expect(screen.getByRole('heading', { name: en.groupServer })).toBeTruthy()
    fireEvent.click(list.querySelector('a[href="/settings/rules"]')!)
    expect(location.pathname).toBe('/settings/rules')
    expect(await screen.findByText('sponsor')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.remove }))
    fireEvent.click(screen.getByRole('button', { name: en.removeSure }))
    await waitFor(() => expect(calls).toContain('DELETE /api/v1/rules/r1'))
    // On a wide screen the breadcrumb leads back to the settings, and the arrow to reading.
    fireEvent.click(screen.getByRole('link', { name: en.settings }))
    expect(location.pathname).toBe('/settings/account')
    fireEvent.click(await screen.findByRole('button', { name: en.backToReading }))
    expect(location.pathname).toBe('/')
  })

  it('shows a member no server section', async () => {
    server()
    history.replaceState(null, '', '/settings')
    render(<App words={en} load={async () => ({ ...(await status()), me: { ...owner, role: 'member' as const } })} />)
    await screen.findByRole('navigation', { name: en.settingsSections })
    expect(screen.queryByRole('heading', { name: en.groupServer })).toBeNull()
  })

  it('shows the sources with care, explains one, and changes it', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/sources')
    render(<App words={en} load={status} />)
    expect(await screen.findByText(en.sourcesSummary(1, 1, 7, 3, 1))).toBeTruthy()
    expect(screen.getByRole('img', { name: en.openedOf(7, 20) })).toBeTruthy()
    // A care group filters the list; the card says in words how it writes and how it is read.
    fireEvent.click(screen.getByRole('button', { name: /Never read/ }))
    expect(screen.getByText(en.noSourceFound)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Loved/ }))
    fireEvent.click(screen.getByText('Go', { selector: 'span' }).closest('button')!)
    const card = screen.getByRole('complementary', { name: 'Go' })
    expect(card.textContent).toContain(en.writesWeek(4) + en.readSome(7, 20))
    expect(card.textContent).toContain(en.careAdvice.loved)
    fireEvent.change(screen.getByRole('combobox', { name: en.roomInFive }), { target: { value: '1' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"weight":1}'))
    fireEvent.change(screen.getByDisplayValue('Tech'), { target: { value: 'Languages' } })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(calls).toContain('PATCH /api/v1/sources/s1 {"name":"Go","folder":"Languages"}'))
    fireEvent.change((await screen.findAllByRole('combobox', { name: en.checkEvery })).at(-1)!, {
      target: { value: '15' },
    })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"every":15}'))
  })

  it('changes many sources at once', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/sources')
    render(<App words={en} load={status} />)
    fireEvent.click(await screen.findByRole('checkbox', { name: en.selectSource('Go') }))
    const bar = screen.getByRole('toolbar', { name: en.selectedN(1) })
    expect(bar).toBeTruthy()
    fireEvent.change(screen.getByRole('combobox', { name: en.moveTo }), { target: { value: '-' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"folder":""}'))
    fireEvent.click(screen.getByRole('button', { name: en.unfollowN(1) }))
    fireEvent.click(screen.getByRole('button', { name: en.unfollowNSure(1) }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"unfollow":true}'))
  })

  it('shows what a source would bring before following it', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/sources')
    render(<App words={en} load={status} />)
    fireEvent.click(await screen.findByRole('button', { name: en.addSource }))
    fireEvent.change(screen.getByLabelText(en.address), { target: { value: 'sea.test' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    expect(await screen.findByText(en.previewWrites(2.4, 3))).toBeTruthy()
    expect(screen.getByText('Whales sing')).toBeTruthy()
    expect(screen.getByText(en.willLandIn('Tech') + en.alikeThere('Go'))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.followName('Ocean Daily') }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources {"url":"https://sea.test/feed","folder":"Tech"}'))
    expect(await screen.findByText(en.nowFollowing('Ocean Daily'))).toBeTruthy()
  })

  it('chooses how often sources are fetched, and fetches them all now', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/sources')
    render(<App words={en} load={status} />)
    const often = await screen.findByRole('combobox', { name: en.fetchEvery })
    fireEvent.change(often, { target: { value: '60' } })
    await waitFor(() => expect(calls).toContain('PUT /api/v1/fetching {"every":60}'))
    fireEvent.click(screen.getByRole('button', { name: en.fetchAllButton }))
    expect(await screen.findByText(en.fetchingAll(4))).toBeTruthy()
  })
  it('tries the AI on screen and keeps the saved key unless it is replaced', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/ai')
    render(<App words={en} load={status} />)
    const key = await screen.findByPlaceholderText(en.keyStored)
    expect((key as HTMLInputElement).value).toBe('')
    // Nothing changed: no save bar; trying sends no key, so the saved one is tried.
    expect(screen.queryByRole('region', { name: en.unsaved })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.testAI }))
    expect(await screen.findByText(en.aiWorks('claude-opus-5-5'))).toBeTruthy()
    expect(calls.find((c) => c.startsWith('POST /api/v1/ai/try'))).not.toContain('"key"')
    // A change shows the bar; the result of another value goes.
    fireEvent.change(screen.getByDisplayValue('claude-opus-5-5'), { target: { value: 'claude-haiku-5-5' } })
    expect(screen.queryByText(en.aiWorks('claude-opus-5-5'))).toBeNull()
    fireEvent.click(await screen.findByRole('button', { name: en.saveAI }))
    await waitFor(() => expect(calls.some((c) => c.startsWith('PUT /api/v1/ai'))).toBe(true))
    expect(calls.find((c) => c.startsWith('PUT /api/v1/ai'))).not.toContain('"key"')
    // Saved, it is tried at once.
    await waitFor(() => expect(calls.filter((c) => c.startsWith('POST /api/v1/ai/try')).length).toBe(2))
  })
  it('builds a rule from words, shows what it would take, and takes a suggestion', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/rules')
    render(<App words={en} load={status} />)
    const input = await screen.findByLabelText(en.ruleWords)
    fireEvent.change(input, { target: { value: 'crypto' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    fireEvent.change(input, { target: { value: 'nft,' } })
    expect(screen.getByRole('button', { name: en.removeWord('nft') })).toBeTruthy()
    expect(await screen.findByText(en.preview(2, 30))).toBeTruthy()
    expect(screen.getByText('Crypto is back')).toBeTruthy()
    fireEvent.click(screen.getByRole('radio', { name: en.actionLabel }))
    fireEvent.change(screen.getByLabelText(en.labelName), { target: { value: 'Money' } })
    fireEvent.click(screen.getByRole('button', { name: en.addRule }))
    await waitFor(() => expect(calls.some((c) => c.startsWith('POST /api/v1/rules '))).toBe(true))
    expect(
      JSON.parse(calls.find((c) => c.startsWith('POST /api/v1/rules '))!.slice('POST /api/v1/rules '.length)),
    ).toEqual({
      sourceId: '',
      field: 'title',
      words: ['crypto', 'nft'],
      action: 'label',
      label: 'Money',
    })
    // A suggestion fills the builder.
    fireEvent.click(screen.getByRole('button', { name: en.makeRule }))
    expect(screen.getByRole('button', { name: en.removeWord('webinar') })).toBeTruthy()
  })
})
