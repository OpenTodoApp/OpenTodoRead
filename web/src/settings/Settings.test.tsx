import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { emptyReader } from '../reader/emptyReader'
import { App } from '../App'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
})

const me = { email: 'a@b.c', name: 'Ada' }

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

function server(sources: unknown[] = []) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url.includes('show=listening')) return json({ items: [] })
    if (url === '/api/v1/rules' && init.method === 'POST')
      return json({ rule: { id: 'r2', hits: 0, ...JSON.parse(String(init.body)) }, applied: 1 })
    if (url === '/api/v1/rules/r1' && init.method === 'PATCH')
      return json({
        rule: { id: 'r1', when: [], then: [{ do: 'read' }], hits: 3, ...JSON.parse(String(init.body)) },
        applied: 0,
      })
    if (url === '/api/v1/rules')
      return json({
        rules: [
          {
            id: 'r1',
            when: [
              { field: 'title', values: ['sponsor'] },
              { field: 'title', not: true, values: ['wallet'] },
              { field: 'longer', minutes: 5 },
            ],
            then: [{ do: 'read' }],
            paused: false,
            hits: 3,
          },
        ],
      })
    if (url.startsWith('/api/v1/mutes?'))
      return json({ mute: { id: 'm2', hidden: 3, ...JSON.parse(String(init.body)) } })
    if (url === '/api/v1/mutes/preview')
      return json({ matches: 3, items: [{ id: 8, source: 'Wire', title: 'The final', labels: [] }] })
    if (url === '/api/v1/mutes/m1') return json({ back: 14 })
    if (url === '/api/v1/mutes')
      return json({ mutes: [{ id: 'm1', words: 'election', until: '2026-12-30T10:00:00Z', hidden: 14 }] })
    if (url === '/api/v1/sources') return json({ sources })
    if (url === '/api/v1/fetching')
      return json({ every: init.method === 'PUT' ? 60 : 30, choices: [15, 30, 60, 180, 360, 720, 1440] })
    if (url === '/api/v1/sources/refresh') return json({ due: 4 })
    if (url.endsWith('/every')) return json({ sources })
    if (url === '/api/v1/labels') return json({ labels: [{ label: 'later', unread: 1 }] })
    if (url === '/api/v1/suggestions')
      return json({ suggestions: [{ key: 'k', sourceId: 's1', source: 'Go', word: 'webinar', skipped: 5 }] })
    if (url === '/api/v1/rules/preview')
      return json({
        matches: 2,
        total: 40,
        unread: 1,
        perDay: [0, 2],
        days: 30,
        items: [{ id: 9, source: 'Go', title: 'Crypto is back', labels: [] }],
      })
    if (url === '/api/v1/summary/prompt') {
      const sent = init.body ? (JSON.parse(String(init.body)) as { prompt: string }).prompt.trim() : ''
      return json({ prompt: sent || 'Read’s own.', default: 'Read’s own.', custom: !!sent && sent !== 'Read’s own.' })
    }
    if (url === '/api/v1/sound/try') return json({ ok: true, model: 'whisper' })
    if (url === '/api/v1/sound') {
      const { write } = init.body ? JSON.parse(String(init.body)) : { write: null }
      const set = write ? { ready: true, ...write, key: undefined, hasKey: !!write.key } : { ready: false }
      return json({ write: set, speak: { ready: false } })
    }
    if (url === '/api/v1/ai/wait')
      return json({ minutes: 3, ...(init.body ? JSON.parse(String(init.body)) : {}), choices: [3, 10, 30, 60] })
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
    if (url === '/api/v1/search' && init.method === 'PUT')
      return json({
        ...JSON.parse(String(init.body)),
        name: 'remote:embeddinggemma',
        hasKey: true,
        days: 365,
        articles: { done: 0, all: 120 },
        kept: { done: 0, all: 4 },
      })
    if (url === '/api/v1/search')
      return json({
        use: 'builtin',
        name: 'builtin:multilingual-256',
        days: 365,
        articles: { done: 120, all: 120 },
        kept: { done: 4, all: 4 },
      })
    if (url === '/api/v1/search/try') return json({ ok: true, model: 'embeddinggemma', dims: 768 })
    if (url === '/api/v1/discover/engine') return json({ engine: '', hasKey: false, ready: false })
    if (url === '/api/v1/tokens' && init.method === 'POST') {
      const { name, app } = JSON.parse(String(init.body)) as { name: string; app?: boolean }
      const token = { id: name, name, app, created: '2026-12-23T08:00:00Z' }
      return json({ token, secret: app ? 'abcd-efgh-jkmn-pqrs-tvwx' : 'otr_secret' })
    }
    if (url === '/api/v1/tokens') return json({ tokens: [] })
    return emptyReader(url, init.method) ?? json({})
  })
  return calls
}

const status = async () => ({ version: '0.4.0', demo: false, setup: false, me })

describe('Settings', () => {
  it('is a page with its sections, each at its own address', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings')
    render(<App words={en} load={status} />)
    const list = await screen.findByRole('navigation', { name: en.settingsSections })
    expect(within(list).getByRole('heading', { name: en.groupReading })).toBeTruthy()
    fireEvent.click(list.querySelector('a[href="/settings/rules"]')!)
    expect(location.pathname).toBe('/settings/rules')
    expect(await screen.findByText('sponsor')).toBeTruthy()
    fireEvent.click(screen.getByRole('switch', { name: en.ruleOn(en.ruleActions.read) }))
    await waitFor(() => expect(calls).toContain('PATCH /api/v1/rules/r1 {"paused":true}'))
    expect((await screen.findByRole('switch', { name: en.ruleOn(en.ruleActions.read), checked: false })) !== null).toBe(
      true,
    )
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.editRule) }))
    fireEvent.click(await screen.findByRole('button', { name: en.remove }))
    fireEvent.click(screen.getByRole('button', { name: en.removeSure }))
    await waitFor(() => expect(calls).toContain('DELETE /api/v1/rules/r1'))
    // The breadcrumb leads back to the home of the settings, which has every section again.
    fireEvent.click(screen.getByRole('link', { name: en.settings }))
    expect(location.pathname).toBe('/settings')
    expect(screen.getByRole('heading', { level: 1, name: en.settings })).toBeTruthy()
    fireEvent.click(within(screen.getByRole('main')).getByRole('link', { name: new RegExp(en.searchSettings) }))
    expect(location.pathname).toBe('/settings/search')
  })

  it('keeps the sidebar beside it, and a place in it leads back to reading', async () => {
    server([go])
    history.replaceState(null, '', '/settings/about')
    render(<App words={en} load={status} />)
    const places = within(await screen.findByRole('navigation', { name: en.show }))
    expect(places.queryByRole('button', { current: 'page' })).toBeNull()
    expect(screen.getByRole('button', { name: en.settings }).getAttribute('aria-current')).toBe('page')
    fireEvent.click(places.getByRole('button', { name: en.explore }))
    expect(location.pathname).toBe('/explore')
    expect(screen.queryByRole('navigation', { name: en.settingsSections })).toBeNull()
    // The settings lie over the page they were opened from.
    fireEvent.click(screen.getByRole('button', { name: en.settings }))
    expect(await screen.findByRole('navigation', { name: en.settingsSections })).toBeTruthy()
    history.back()
    await waitFor(() => expect(location.pathname).toBe('/explore'))
    await waitFor(() => expect(screen.queryByRole('navigation', { name: en.settingsSections })).toBeNull())
    // From the settings, the search is the library's, with the keyboard on it.
    fireEvent.click(screen.getByRole('button', { name: en.settings }))
    fireEvent.keyDown(document.body, { key: '/' })
    expect(location.pathname).toBe('/library')
    expect(document.activeElement).toBe(screen.getByRole('searchbox'))
  })

  it('says what an action did only in its own section', async () => {
    server([go])
    history.replaceState(null, '', '/settings/sources')
    render(<App words={en} load={status} />)
    fireEvent.click(await screen.findByRole('button', { name: en.fetchAllButton }))
    expect(await screen.findByText(en.fetchingAll(4))).toBeTruthy()
    fireEvent.click(document.querySelector('a[href="/settings/about"]')!)
    expect(screen.queryByText(en.fetchingAll(4))).toBeNull()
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
  it('keeps an analysis of new articles at once, and leaves what is being written in the form', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/ai')
    render(<App words={en} load={status} />)
    fireEvent.change(await screen.findByDisplayValue('claude-opus-5-5'), { target: { value: 'claude-haiku-5-5' } })
    fireEvent.click(screen.getByRole('switch', { name: en.collectNew }))
    await waitFor(() => expect(calls.some((c) => c.startsWith('PUT /api/v1/ai'))).toBe(true))
    const sent = JSON.parse(calls.find((c) => c.startsWith('PUT /api/v1/ai'))!.slice('PUT /api/v1/ai '.length))
    expect(sent).toMatchObject({ model: 'claude-opus-5-5', collect: true, tag: false })
    expect(screen.getByRole('switch', { name: en.collectNew }).getAttribute('aria-checked')).toBe('true')
    expect(screen.getByDisplayValue('claude-haiku-5-5')).toBeTruthy()
    expect(screen.getByRole('region', { name: en.unsaved })).toBeTruthy()
  })
  it('tries and saves a longer wait for a model at home', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/ai')
    render(<App words={en} load={status} />)
    const provider = await screen.findByLabelText(en.provider)
    await screen.findByDisplayValue('claude-opus-5-5')
    expect(screen.queryByLabelText(en.aiWait)).toBeNull()
    fireEvent.change(provider, { target: { value: 'ollama' } })
    fireEvent.change(await screen.findByLabelText(en.aiWait), { target: { value: '30' } })
    fireEvent.click(screen.getByRole('button', { name: en.testAI }))
    await waitFor(() => expect(calls.find((c) => c.startsWith('POST /api/v1/ai/try'))).toContain('"wait":30'))
    expect(calls.some((c) => c.startsWith('PUT '))).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: en.saveAI }))
    await waitFor(() => expect(calls).toContain('PUT /api/v1/ai/wait {"minutes":30}'))
    expect((screen.getByLabelText(en.aiWait) as HTMLSelectElement).value).toBe('30')
  })
  it('changes the instructions for summaries without touching the AI, and goes back to those of Read', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/ai')
    render(<App words={en} load={status} />)
    const field = (await screen.findByLabelText(en.summaryPrompt)) as HTMLTextAreaElement
    expect(field.value).toBe('Read’s own.')
    expect(screen.queryByRole('button', { name: en.summaryPromptBack })).toBeNull()
    fireEvent.change(field, { target: { value: 'One sentence. ' } })
    fireEvent.click(screen.getByRole('button', { name: en.saveAI }))
    await waitFor(() => expect(calls).toContain('PUT /api/v1/summary/prompt {"prompt":"One sentence. "}'))
    await waitFor(() => expect(screen.queryByRole('region', { name: en.unsaved })).toBeNull())
    expect(field.value).toBe('One sentence.')
    expect(calls.some((c) => c.startsWith('PUT /api/v1/ai'))).toBe(false)
    // An empty field is Read's own, and says so once saved.
    fireEvent.change(field, { target: { value: '' } })
    fireEvent.click(screen.getByRole('button', { name: en.saveAI }))
    await waitFor(() => expect(field.value).toBe('Read’s own.'))
    fireEvent.change(field, { target: { value: 'Two.' } })
    fireEvent.click(screen.getByRole('button', { name: en.summaryPromptBack }))
    expect(field.value).toBe('Read’s own.')
    expect(screen.queryByRole('region', { name: en.unsaved })).toBeNull()
  })
  it('chooses what searches by meaning, tries an external model and says how far the vectors got', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/search')
    render(<App words={en} load={status} />)
    expect(await screen.findByText(en.vectorsDone(120, 4))).toBeTruthy()
    expect(screen.getByText(en.builtinLine)).toBeTruthy()
    fireEvent.click(screen.getByRole('radio', { name: en.useExternal }))
    expect(screen.getByText(en.externalLine)).toBeTruthy()
    fireEvent.change(screen.getByLabelText(en.embedAddress), { target: { value: 'http://localhost:11434/v1' } })
    fireEvent.change(screen.getByLabelText(en.embedName), { target: { value: 'embeddinggemma' } })
    fireEvent.click(screen.getByRole('button', { name: en.testAI }))
    expect(await screen.findByText(en.embedWorks('embeddinggemma', 768) + ` ${en.saveToUse}`)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.saveSearch }))
    await waitFor(() =>
      expect(calls).toContain(
        'PUT /api/v1/search {"use":"external","url":"http://localhost:11434/v1","model":"embeddinggemma"}',
      ),
    )
    expect(await screen.findByText(en.vectorsMaking(0, 124))).toBeTruthy()
    expect(screen.getByRole('progressbar', { name: en.vectors })).toBeTruthy()
  })
  it('sets up what writes podcasts and what says articles, trying it first', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/listening')
    render(<App words={en} load={status} />)
    fireEvent.click((await screen.findAllByRole('button', { name: en.soundSetUp }))[0])
    // A provider needs only its key; a server at home, its address too.
    fireEvent.click(screen.getByRole('radio', { name: 'Groq' }))
    expect((screen.getByLabelText(en.embedName) as HTMLInputElement).value).toBe('whisper-large-v3-turbo')
    expect(screen.queryByLabelText(en.embedAddress)).toBeNull()
    fireEvent.click(screen.getByRole('radio', { name: en.soundHome }))
    fireEvent.change(screen.getByLabelText(en.embedAddress), { target: { value: 'http://home:8000/v1' } })
    fireEvent.change(screen.getByLabelText(en.embedName), { target: { value: 'whisper' } })
    fireEvent.change(screen.getByLabelText(en.apiKey), { target: { value: 'sk' } })
    fireEvent.click(screen.getByRole('button', { name: en.testAI }))
    expect(await screen.findByText(`${en.writeWorks('whisper')} ${en.saveToUse}`)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.saveSearch }))
    await waitFor(() =>
      expect(calls).toContain(
        'PUT /api/v1/sound {"write":{"url":"http://home:8000/v1","model":"whisper","voice":"","key":"sk"},"speak":{"url":"","model":"","voice":""}}',
      ),
    )
    expect(await screen.findByPlaceholderText(en.keyStored)).toBeTruthy()
  })
  it('says in AI which embedding model is in use, and leads to its choice', async () => {
    server()
    history.replaceState(null, '', '/settings/ai')
    render(<App words={en} load={status} />)
    expect(await screen.findByText(en.useBuiltin)).toBeTruthy()
    fireEvent.click(screen.getByRole('link', { name: en.chooseEmbedding }))
    expect(location.pathname).toBe('/settings/search')
    expect(await screen.findByRole('radio', { name: en.useExternal })).toBeTruthy()
  })
  it('has no support buttons in About inside the iPhone app, and has them in the Android one', async () => {
    server()
    history.replaceState(null, '', '/settings/about')
    try {
      window.webkit = { messageHandlers: { readApp: { postMessage: () => {} } } }
      const iphone = render(<App words={en} load={status} />)
      expect(await screen.findByRole('link', { name: new RegExp(en.sourceCode) })).toBeTruthy()
      expect(screen.queryByRole('link', { name: en.coffee })).toBeNull()
      expect(screen.queryByRole('link', { name: en.sponsor })).toBeNull()
      iphone.unmount()
      delete window.webkit
      window.ReadApp = { postMessage: () => {} }
      render(<App words={en} load={status} />)
      expect(await screen.findByRole('link', { name: en.coffee })).toBeTruthy()
    } finally {
      delete window.webkit
      delete window.ReadApp
    }
  })
  it('has the support buttons in About, and reports a problem by email or as an issue', async () => {
    server()
    history.replaceState(null, '', '/settings/about')
    render(<App words={en} load={status} />)
    expect((await screen.findByRole('link', { name: en.coffee })).getAttribute('href')).toBe(
      'https://buymeacoffee.com/pixari',
    )
    expect(screen.getByRole('link', { name: en.sponsor }).getAttribute('href')).toBe(
      'https://github.com/sponsors/pixari',
    )
    const contact = screen.getByRole('link', { name: new RegExp(en.contactUs) })
    expect(contact.getAttribute('href')).toBe('https://read.open-todo.app/contact/')
    expect(contact.textContent).toContain('info@open-todo.app')
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.feedback) }))
    const box = (await screen.findByLabelText(en.feedbackText)) as HTMLTextAreaElement
    expect(box.value).toContain('OpenTodo Read 0.4.0')
    fireEvent.change(box, { target: { value: 'The list jumps' } })
    expect(screen.getByRole('link', { name: en.feedbackEmail }).getAttribute('href')).toBe(
      'mailto:info@open-todo.app?subject=The%20list%20jumps&body=The%20list%20jumps',
    )
    expect(screen.getByRole('link', { name: en.feedbackGitHub }).getAttribute('href')).toContain('what=The+list+jumps')
    // A text too long for a link is copied, to paste.
    fireEvent.change(box, { target: { value: 'x'.repeat(2000) } })
    const email = screen.getByRole('link', { name: en.feedbackEmail })
    expect(email.getAttribute('href')).not.toContain('body=')
    email.addEventListener('click', (e) => e.preventDefault())
    fireEvent.click(email)
    expect(await screen.findByRole('status')).toBeTruthy()
  })
  it('says what is muted, ends it, and mutes a subject after showing what would leave', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/rules')
    render(<App words={en} load={status} />)
    expect(await screen.findByText(/Dec 30.* · 14 hidden/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.endMuteOf('election') }))
    expect(await screen.findByText(en.muteEnded(14))).toBeTruthy()
    expect(screen.queryByText('election')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.muteSubject }))
    const dialog = within(await screen.findByRole('dialog', { name: en.muteSubject }))
    fireEvent.change(dialog.getByLabelText(en.muteWords), { target: { value: 'world cup' } })
    expect(await dialog.findByText(en.mutePreview(3))).toBeTruthy()
    expect(dialog.getByText('The final')).toBeTruthy()
    fireEvent.click(dialog.getByRole('radio', { name: en.muteTimes.month }))
    fireEvent.click(dialog.getByRole('button', { name: en.mute }))
    expect(await screen.findByText(en.mutedNow(3))).toBeTruthy()
    expect(calls).toContain('POST /api/v1/mutes?lang=en {"words":"world cup","for":"month"}')
  })
  it('builds a rule from blocks, shows what it would take, and takes a suggestion', async () => {
    const calls = server([go])
    history.replaceState(null, '', '/settings/rules')
    render(<App words={en} load={status} />)
    fireEvent.click(await screen.findByRole('button', { name: en.newRule }))
    const add = (field: keyof typeof en.ruleFields) =>
      fireEvent.click(
        within(screen.getByRole('group', { name: en.ruleAddCondition })).getByRole('button', {
          name: en.ruleFields[field],
        }),
      )
    const input = screen.getByRole('textbox', { name: `${en.ruleFields.title}: ${en.ruleAddWord}` })
    expect(screen.getByRole('button', { name: en.addRule })).toHaveProperty('disabled', true)
    fireEvent.change(input, { target: { value: 'crypto' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    fireEvent.change(input, { target: { value: 'nft,' } })
    expect(screen.getByRole('button', { name: en.removeWord('nft') })).toBeTruthy()
    // A dash before a word puts it among those to leave out, in a block of their own; a comma in quotes is text.
    fireEvent.change(input, { target: { value: '-art,' } })
    fireEvent.change(input, { target: { value: '-"press note' } })
    fireEvent.change(input, { target: { value: '-"press note, again",' } })
    expect(screen.getAllByRole('group', { name: en.ruleFields.title })).toHaveLength(2)
    add('source')
    fireEvent.change(screen.getByRole('combobox', { name: `${en.ruleFields.source}: ${en.ruleAddMore}` }), {
      target: { value: 's1' },
    })
    add('length')
    fireEvent.change(screen.getByRole('spinbutton', { name: en.ruleMinutes }), { target: { value: '12' } })
    add('folder') // left empty: it says nothing
    expect(await screen.findByText(en.ruleOf(40, 30))).toBeTruthy()
    expect((await screen.findByText('Crypto')).tagName).toBe('MARK')
    // What is marked read cannot wait too: one takes the other's place.
    fireEvent.click(screen.getByRole('button', { name: en.ruleActions.read }))
    fireEvent.click(within(screen.getByRole('main')).getByRole('button', { name: en.ruleActions.later }))
    fireEvent.click(screen.getByRole('radio', { name: en.ruleUntil.weekend }))
    fireEvent.click(screen.getByRole('button', { name: en.ruleActions.label }))
    expect(screen.getByRole('button', { name: en.addRule })).toHaveProperty('disabled', true)
    const label = screen.getByRole('combobox', { name: en.labelName })
    fireEvent.change(label, { target: { value: 'Money' } })
    fireEvent.blur(label)
    fireEvent.click(screen.getByRole('button', { name: en.addRule }))
    await waitFor(() => expect(calls.some((c) => c.startsWith('POST /api/v1/rules '))).toBe(true))
    expect(
      JSON.parse(calls.find((c) => c.startsWith('POST /api/v1/rules '))!.slice('POST /api/v1/rules '.length)),
    ).toEqual({
      when: [
        { field: 'title', values: ['crypto', 'nft'] },
        { field: 'title', not: true, values: ['art', '"press note, again"'] },
        { field: 'source', values: ['s1'] },
        { field: 'longer', minutes: 12 },
      ],
      then: [
        { do: 'later', until: 'weekend' },
        { do: 'label', label: 'Money' },
      ],
    })
    expect(await screen.findByText(en.ruleKept(1))).toBeTruthy()
    // A suggestion fills the builder.
    fireEvent.click(screen.getByRole('button', { name: en.makeRule }))
    expect(screen.getByRole('button', { name: en.removeWord('webinar') })).toBeTruthy()
  })

  it('makes a password for another RSS app, and says what to write there', async () => {
    const calls = server()
    history.replaceState(null, '', '/settings/tokens')
    render(<App words={en} load={status} />)
    fireEvent.click(await screen.findByRole('button', { name: new RegExp(en.connect.app.name) }))
    fireEvent.change(screen.getByLabelText(en.connectName), { target: { value: 'Reeder' } })
    fireEvent.click(screen.getByRole('button', { name: en.connectIt }))
    const value = (name: string) => (screen.getByRole('textbox', { name }) as HTMLInputElement).value
    expect(await screen.findByText(en.connectSteps.app)).toBeTruthy()
    expect(value(en.rssAppAddress)).toBe(`${location.origin}/api/greader.php`)
    expect(value(en.rssAppUser)).toBe(me.email)
    expect(value(en.rssAppPassword)).toBe('abcd-efgh-jkmn-pqrs-tvwx')
    expect(calls).toContain('POST /api/v1/tokens {"name":"Reeder","app":true}')
    fireEvent.click(screen.getByRole('button', { name: en.done }))
    // Then it is among what is connected, above what else can be.
    expect(screen.getByText(new RegExp(`^${en.rssApp} · .* · ${en.neverUsed}$`))).toBeTruthy()
    expect(screen.getByRole('heading', { name: en.connectMore })).toBeTruthy()
    // The command line has its own command instead.
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.connect.otr.name) }))
    fireEvent.click(screen.getByRole('button', { name: en.connectIt }))
    expect(await screen.findByDisplayValue(/^otr login .* otr_secret$/)).toBeTruthy()
    expect(calls).toContain(`POST /api/v1/tokens {"name":"${en.connect.otr.example}"}`)
    fireEvent.click(screen.getByRole('button', { name: en.done }))
    // Claude has its steps in order: the address, the token, and the whole header for the older form.
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.connect.claude.line) }))
    fireEvent.click(screen.getByRole('button', { name: en.connectIt }))
    expect((await screen.findByRole('link', { name: en.claudeSteps.openLink })).getAttribute('href')).toBe(
      'https://claude.ai/customize/connectors',
    )
    expect(value(en.mcpAddress)).toBe(`${location.origin}/mcp`)
    expect(value(en.tokenValue)).toBe('otr_secret')
    expect(value('authorization')).toBe('Bearer otr_secret')
    fireEvent.click(screen.getByRole('button', { name: en.done }))
    // Claude Code has a command, or the plugin, which asks for the server's own address.
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.connect.claudeCode.line) }))
    fireEvent.click(screen.getByRole('button', { name: en.connectIt }))
    expect(
      await screen.findByDisplayValue(/^claude mcp add .*\/mcp --header "Authorization: Bearer otr_secret"$/),
    ).toBeTruthy()
    expect(value(en.mcpAddress)).toBe(location.origin)
    fireEvent.click(screen.getByRole('button', { name: en.done }))
    // Removing asks once more.
    fireEvent.click(screen.getAllByRole('button', { name: en.remove })[0])
    expect(calls.some((c) => c.startsWith('DELETE /api/v1/tokens/'))).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: en.removeSure }))
    await waitFor(() => expect(calls.some((c) => c.startsWith('DELETE /api/v1/tokens/'))).toBe(true))
  })
})
