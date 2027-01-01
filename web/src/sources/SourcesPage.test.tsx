import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { SourcesPage } from './SourcesPage'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const nothing = () => {}
let opened = (_id: string) => {}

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
  groups: { broken: 0, quiet: 0, never: 0, noisy: 0, loved: 1 },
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

function server(
  sources: unknown[] = [],
  mail: unknown = { connected: false, senders: [] },
  proxy = false,
  seen: unknown = preview,
) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
    const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
    if (url === '/api/v1/sources' && init.method === 'POST')
      return json({ source: { ...go, id: 's2', name: 'Ocean Daily' } }, 201)
    if (String(init.body).includes('"textService"') && !String(init.body).includes('{url}'))
      return json({ error: { code: 'text_service', message: 'No.' } }, 400)
    if (url === '/api/v1/sources' || url === '/api/v1/sources/bulk') return json({ sources, care })
    if (url === '/api/v1/sources/preview')
      return String(init.body).includes('nothing here')
        ? json({ error: { code: 'address', message: 'from the server' } }, 400)
        : json({ preview: seen })
    if (url === '/api/v1/mail' || url === '/api/v1/mail/senders') return json(mail)
    if (url === '/api/v1/fetching') return json({ every: 30, choices: [15, 30, 60, 180, 360, 720, 1440], proxy })
    return json({})
  })
  return calls
}

const sender = (address: string, name: string) => ({
  address,
  name,
  perWeek: 2,
  lastSubject: 'Hello',
  following: false,
  dismissed: false,
})

describe('SourcesPage', () => {
  it('proposes the new newsletters of the mailbox, and follows those picked', async () => {
    const mail = {
      connected: true,
      address: 'me@example.com',
      senders: [sender('a@news.test', 'Alpha'), sender('b@news.test', 'Beta')],
    }
    const calls = server([go], mail)
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    expect(await screen.findByText(en.mailNew(2))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.mailChoose }))
    fireEvent.click(await screen.findByRole('checkbox', { name: /Beta/ }))
    fireEvent.click(screen.getByRole('button', { name: en.mailFollowN(1) }))
    await waitFor(() =>
      expect(calls).toContain(
        'POST /api/v1/mail/senders {"follow":["a@news.test"],"dismiss":["b@news.test"],"folder":"Newsletter"}',
      ),
    )
    expect(await screen.findByText(en.mailFollowed(1))).toBeTruthy()
  })

  it('shows the sources with care, explains one, and changes it', async () => {
    const calls = server([go])
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    expect(await screen.findByText(en.sourcesSummary(1, 1, 7, 3, 1))).toBeTruthy()
    expect(screen.getByRole('img', { name: en.openedOf(7, 20) })).toBeTruthy()
    // A care group filters the list; the card says in words how it writes and how it is read.
    // With few sources a group with nothing in it is not there, nor a search.
    expect(screen.queryByRole('button', { name: /Never read/ })).toBeNull()
    expect(screen.queryByRole('searchbox')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Loved/ }))
    fireEvent.click(screen.getByText('Go', { selector: 'span' }).closest('button')!)
    const card = screen.getByRole('complementary', { name: 'Go' })
    expect(card.textContent).toContain(en.writesWeek(4) + en.readSome(7, 20))
    expect(card.textContent).toContain(en.careAdvice.loved)
    fireEvent.change(screen.getByRole('combobox', { name: en.roomInFive }), { target: { value: '1' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"weight":1}'))
    fireEvent.change(screen.getByRole('combobox', { name: en.wholeText }), { target: { value: 'always' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"pages":"always"}'))
    fireEvent.change(screen.getByDisplayValue('Tech'), { target: { value: 'Languages' } })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(calls).toContain('PATCH /api/v1/sources/s1 {"name":"Go","folder":"Languages"}'))
    fireEvent.change((await screen.findAllByRole('combobox', { name: en.checkEvery })).at(-1)!, {
      target: { value: '15' },
    })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"every":15}'))
  })

  it('takes a service for the whole text, and says why it cannot', async () => {
    const calls = server([go])
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    fireEvent.click(screen.getByRole('button', { name: `${en.textService.title}: ${en.change}` }))
    const field = screen.getByRole('textbox', { name: en.textService.address })
    const save = () => fireEvent.submit(field.closest('form')!)
    fireEvent.change(field, { target: { value: 'https://text.test/' } })
    save()
    expect(await screen.findByText(en.sourceRefused.text_service!)).toBeTruthy()
    fireEvent.change(field, { target: { value: ' https://text.test/?url={url} ' } })
    save()
    await waitFor(() =>
      expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"textService":"https://text.test/?url={url}"}'),
    )
    await waitFor(() => expect(screen.queryByRole('textbox', { name: en.textService.address })).toBeNull())
  })

  it('with many sources, leaves out the empty groups and searches', async () => {
    server(Array.from({ length: 6 }, (_, i) => ({ ...go, id: `s${i}`, name: `Source ${i}` })))
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    await screen.findByRole('checkbox', { name: en.selectSource('Source 4') })
    // A group with no source in it says nothing worth a place on the page.
    expect(screen.queryByRole('button', { name: /Never read/ })).toBeNull()
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'Source 4' } })
    expect(screen.getByRole('checkbox', { name: en.selectSource('Source 4') })).toBeTruthy()
    expect(screen.queryByRole('checkbox', { name: en.selectSource('Source 3') })).toBeNull()
  })

  it('mends the broken sources in one press, and says what became of them', async () => {
    const list = ['a', 'b', 'c'].map((id) => ({ ...go, id, name: `Site ${id}`, care: 'broken', error: 'not there' }))
    const calls: string[] = []
    const groups = { broken: 3, quiet: 0, never: 0, noisy: 0, loved: 0 }
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      calls.push(`${init.method ?? 'GET'} ${url}`)
      const ends: Record<string, string> = { a: 'works', b: 'moved', c: 'still' }
      const id = /sources\/(.)\/mend/.exec(url)?.[1]
      if (id) return new Response(JSON.stringify({ outcome: ends[id], url: '' }))
      return new Response(JSON.stringify({ sources: list, care: { ...care, groups } }))
    })
    render(
      <SourcesPage
        words={en}
        demo={false}
        group="broken"
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('button', { name: en.tidy.mend(3) }))
    expect(await screen.findByText(en.tidy.mended(1, 1, 1))).toBeTruthy()
    expect(calls.filter((c) => c.endsWith('/mend'))).toHaveLength(3)
  })

  it('unfollows a whole group only once the person is sure, and gives noisy ones less room', async () => {
    const list = [
      { ...go, id: 'q', name: 'Quiet', care: 'quiet' },
      { ...go, id: 'n', name: 'Noise', care: 'noisy' },
    ]
    const calls: string[] = []
    const groups = { broken: 0, quiet: 1, never: 0, noisy: 1, loved: 0 }
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      if (init.body) calls.push(`${url} ${String(init.body)}`)
      return new Response(JSON.stringify({ sources: list, care: { ...care, groups } }))
    })
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('button', { name: /Gone quiet/ }))
    fireEvent.click(screen.getByRole('button', { name: en.unfollowN(1) }))
    expect(calls).toEqual([])
    fireEvent.click(screen.getByRole('button', { name: en.unfollowNSure(1) }))
    await waitFor(() => expect(calls).toEqual(['/api/v1/sources/bulk {"ids":["q"],"unfollow":true}']))
    fireEvent.click(screen.getByRole('button', { name: /Too noisy/ }))
    await waitFor(() =>
      expect((screen.getByRole('button', { name: en.tidy.lessRoom(1) }) as HTMLButtonElement).disabled).toBe(false),
    )
    fireEvent.click(screen.getByRole('button', { name: en.tidy.lessRoom(1) }))
    await waitFor(() => expect(calls[1]).toBe('/api/v1/sources/bulk {"ids":["n"],"weight":-1}'))
  })

  it('proposes folders for the sources without one, and moves those not left out', async () => {
    const list = ['a', 'b', 'c', 'd', 'e', 'f'].map((id) => ({
      ...go,
      id,
      name: `Site ${id}`,
      folder: id < 'c' ? '' : 'Sea',
      articles30: id === 'f' ? 90 : 20,
    }))
    const calls: string[] = []
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      if (init.body) calls.push(`${url} ${String(init.body)}`)
      if (url === '/api/v1/sources/folders')
        return new Response(
          JSON.stringify({
            folders: [
              {
                folder: 'Sea',
                sources: [
                  { id: 'a', name: 'Site a' },
                  { id: 'b', name: 'Site b' },
                ],
              },
            ],
          }),
        )
      return new Response(JSON.stringify({ sources: list, care }))
    })
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    // The order the person asks for.
    fireEvent.change(await screen.findByRole('combobox', { name: en.tidy.order }), { target: { value: 'writes' } })
    expect(screen.getAllByRole('listitem')[0]!.textContent).toContain('Site f')
    fireEvent.click(screen.getByRole('button', { name: new RegExp(`^${en.noFolder}\\s*2$`) }))
    const box = await screen.findByRole('region', { name: en.tidy.folders })
    fireEvent.click(within(box).getByRole('button', { name: 'Site b' }))
    fireEvent.click(within(box).getByRole('button', { name: en.tidy.move(1) }))
    await waitFor(() => expect(calls).toEqual(['/api/v1/sources/bulk {"ids":["a"],"folder":"Sea"}']))
  })

  it('does not say a source that writes little writes nothing', async () => {
    const few = { ...go, weeks: [0, 0, 0, 0, 0, 0, 0, 2], articles30: 2, opened30: 2 }
    server([few])
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    const card = screen.getByRole('complementary', { name: 'Go' })
    expect(card.textContent).toContain(en.writesFew(2) + en.readSome(2, 2))
    expect(card.textContent).not.toContain(en.writesNothing)
  })

  it('changes many sources at once', async () => {
    const calls = server([go])
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('checkbox', { name: en.selectSource('Go') }))
    const bar = screen.getByRole('toolbar', { name: en.selectedN(1) })
    expect(bar).toBeTruthy()
    fireEvent.change(screen.getByRole('combobox', { name: en.moveTo }), { target: { value: '-' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"folder":""}'))
    fireEvent.click(screen.getByRole('button', { name: en.unfollowN(1) }))
    fireEvent.click(screen.getByRole('button', { name: en.unfollowNSure(1) }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"unfollow":true}'))
  })

  it('offers the proxy only when the server has one, for one source and for many', async () => {
    server([go])
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('checkbox', { name: en.selectSource('Go') }))
    expect(await screen.findByRole('combobox', { name: en.checkEvery })).toBeTruthy()
    expect(screen.queryByRole('combobox', { name: en.connection })).toBeNull()
    cleanup()

    const calls = server([{ ...go, proxy: true }], undefined, true)
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    const choice = await screen.findByRole('combobox', { name: en.connection })
    expect((choice as HTMLSelectElement).value).toBe('proxy')
    fireEvent.change(choice, { target: { value: 'direct' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"proxy":false}'))
    fireEvent.click(screen.getByRole('button', { name: en.close }))
    fireEvent.click(screen.getByRole('checkbox', { name: en.selectSource('Go') }))
    fireEvent.change(screen.getByRole('combobox', { name: en.connection }), { target: { value: 'proxy' } })
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"proxy":true}'))
  })

  it('shows what a source would bring before following it', async () => {
    const calls = server([go])
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('button', { name: en.addSource }))
    // What is not an address says what to write, in the app's words.
    fireEvent.change(screen.getByLabelText(en.several.fieldPlain), { target: { value: 'nothing here' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    expect(await screen.findByText(en.sourceRefused.address)).toBeTruthy()
    fireEvent.change(screen.getByLabelText(en.several.fieldPlain), { target: { value: 'sea.test' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    expect(await screen.findByText(en.previewWrites(2.4, 3))).toBeTruthy()
    expect(screen.getByText('Whales sing')).toBeTruthy()
    expect(screen.getByText(en.willLandIn('Tech') + en.alikeThere('Go'))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.followName('Ocean Daily') }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources {"url":"https://sea.test/feed","folder":"Tech"}'))
    expect(await screen.findByText(en.nowFollowing('Ocean Daily'))).toBeTruthy()
  })

  it('asks for a name and a password only when the site wants them', async () => {
    const calls = server([go])
    const answer = globalThis.fetch
    const feed = 'https://www.sea.test/feed'
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const body = String(init.body ?? '')
      if (url !== '/api/v1/sources/preview' || body.includes('tide')) return answer(url, init)
      const code = body.includes('login') ? 'login_refused' : 'login_wanted'
      return new Response(JSON.stringify({ error: { code, message: '', url: feed } }), { status: 422 })
    })
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={nothing}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('button', { name: en.addSource }))
    fireEvent.change(screen.getByLabelText(en.several.fieldPlain), { target: { value: 'sea.test' } })
    expect(screen.queryByLabelText(en.loginPassword)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    // The site that asks is named: it is not the address written.
    await screen.findByText(en.loginAsked('www.sea.test'))
    expect(document.activeElement).toBe(screen.getByLabelText(en.loginName))
    fireEvent.change(screen.getByLabelText(en.loginName), { target: { value: 'ann' } })
    fireEvent.change(screen.getByLabelText(en.loginPassword), { target: { value: 'wrong' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    await screen.findByText(en.sourceRefused.login_refused!)
    fireEvent.change(screen.getByLabelText(en.loginPassword), { target: { value: 'low tide' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    fireEvent.click(await screen.findByRole('button', { name: en.followName('Ocean Daily') }))
    await waitFor(() =>
      expect(calls.find((c) => c.startsWith('POST /api/v1/sources {'))).toContain(
        '"login":{"name":"ann","password":"low tide"}',
      ),
    )
  })

  it('gives a source its name and password, and forgets them', async () => {
    const locked = { ...go, care: 'broken', error: 'the site asks for a name and a password', login: 'wanted' }
    const calls = server([locked])
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      if (!url.endsWith('/login')) return answer(url, init)
      await answer(url, init)
      const login = init.method === 'PUT' ? 'kept' : undefined
      return new Response(JSON.stringify({ sources: [{ ...go, login }], care }))
    })
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={nothing}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click(await screen.findByRole('button', { name: /asks for a user name and a password/ }))
    fireEvent.change(screen.getByLabelText(en.loginPassword), { target: { value: 'low tide' } })
    fireEvent.change(screen.getByLabelText(en.loginName), { target: { value: 'ann' } })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    fireEvent.click(await screen.findByRole('button', { name: en.loginForget }))
    await waitFor(() => expect(screen.queryByRole('button', { name: en.loginForget })).toBeNull())
    expect(calls).toContain('PUT /api/v1/sources/s1/login {"name":"ann","password":"low tide"}')
    expect(calls).toContain('DELETE /api/v1/sources/s1/login')
  })

  it('follows a page without a feed by the part the person chooses', async () => {
    const part = (list: string, title: string) => ({
      list,
      count: 12,
      perDay: 0,
      articles: [{ title, url: `https://sea.test/${title}` }],
    })
    const page = { ...go, url: 'https://sea.test/news', list: 'nav > a', error: 'x is no longer on this page' }
    const calls = server([page], undefined, false, {
      ...preview,
      url: 'https://sea.test/news',
      following: true,
      list: 'nav > a',
      followed: 'nav > a',
      lists: [part('h2 > a', 'Whales sing'), part('nav > a', 'About us')],
      articles: part('nav > a', 'About us').articles,
    })
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    expect(screen.getByRole('alert').textContent).toContain(en.listLost)
    expect(screen.getByRole('option', { name: en.everyPage(en.every(180)) })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.choosePart }))
    const parts = await screen.findByRole('combobox', { name: en.otherPart })
    expect(screen.getByText('About us')).toBeTruthy()
    expect(screen.getByRole<HTMLButtonElement>('button', { name: en.usePart }).disabled).toBe(true)
    fireEvent.change(parts, { target: { value: 'h2 > a' } })
    expect(screen.getByText('Whales sing')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.usePart }))
    await waitFor(() =>
      expect(calls).toContain('POST /api/v1/sources {"url":"https://sea.test/news","folder":"Tech","list":"h2 > a"}'),
    )
  })

  it('asks for the whole archive, says how far it is, and asks before letting it go', async () => {
    const page = (source: unknown) => {
      const calls = server([source])
      render(
        <SourcesPage
          words={en}
          demo={false}
          onMenu={nothing}
          onOpenSource={opened}
          onSettings={nothing}
          onChanged={nothing}
        />,
      )
      return calls
    }
    const open = async () => fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    let calls = page(go)
    await open()
    expect(screen.getByText(en.archiveOff)).toBeTruthy()
    fireEvent.click(screen.getByRole('switch', { name: new RegExp(en.wholeArchive) }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"archive":true}'))
    cleanup()

    const archive = {
      state: 'stopped',
      articles: 730,
      oldest: '2019-10-20T10:00:00Z',
      error: 'the server answered 403',
    }
    calls = page({ ...go, archive })
    await open()
    expect(screen.getByText(/730 articles, since October 2019/).textContent).toContain('the server answered 403')
    fireEvent.click(screen.getByRole('button', { name: en.archiveAgain }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"archive":true}'))
    fireEvent.click(screen.getByRole('switch', { name: new RegExp(en.wholeArchive) }))
    expect(calls.join()).not.toContain('"archive":false')
    fireEvent.click(screen.getByRole('button', { name: en.archiveLess }))
    await waitFor(() => expect(calls).toContain('POST /api/v1/sources/bulk {"ids":["s1"],"archive":false}'))
  })

  it('watches a page for what changes in it, by the piece with some words', async () => {
    const shop = { url: 'https://shop.test/lamp', title: 'Lamp', siteUrl: 'https://shop.test/lamp', following: false }
    const none = { articles: [], alike: [], cites: [], perDay: 0, minutes: 0 }
    const parts = [
      { watch: 'price', text: '€49' },
      { watch: 'page', text: 'A lamp of brass\nSold out' },
    ]
    const calls = server([{ ...go, url: shop.url, watch: 'price', says: '€49', care: undefined }])
    const answer = globalThis.fetch
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      const r = await answer(url, init)
      if (url !== '/api/v1/sources/preview') return r
      const body = String(init.body)
      const refuse = (code: string) => new Response(JSON.stringify({ error: { code, message: '' } }), { status: 422 })
      if (body.includes('free')) return refuse('no_words')
      if (body.includes('words')) {
        const piece = { watch: 'p.stock', text: 'Sold out' }
        return new Response(
          JSON.stringify({ preview: { ...shop, ...none, watch: 'p.stock', parts: [piece, ...parts] } }),
        )
      }
      if (!body.includes('watch')) return refuse('no_feed')
      return new Response(JSON.stringify({ preview: { ...shop, ...none, watch: 'price', parts } }))
    })
    const page = (
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={nothing}
        onSettings={nothing}
        onChanged={nothing}
      />
    )
    render(page)
    fireEvent.click(await screen.findByRole('button', { name: en.addSource }))
    fireEvent.change(screen.getByLabelText(en.several.fieldPlain), { target: { value: 'shop.test/lamp' } })
    fireEvent.click(screen.getByRole('button', { name: en.look }))
    // A page with nothing to follow is offered for its changes, its price first.
    expect(await screen.findByText(en.watching.noFeed)).toBeTruthy()
    expect(screen.getByRole<HTMLInputElement>('radio', { name: /€49/ }).checked).toBe(true)
    const asked = screen.getByLabelText(en.watching.words)
    fireEvent.change(asked, { target: { value: 'free' } })
    fireEvent.click(screen.getByRole('button', { name: en.watching.find }))
    expect(await screen.findByText(en.sourceRefused.no_words!)).toBeTruthy()
    fireEvent.change(asked, { target: { value: 'sold out' } })
    fireEvent.keyDown(asked, { key: 'Enter' })
    const piece = await screen.findByRole<HTMLInputElement>('radio', { name: new RegExp(en.watching.piece) })
    expect(piece.checked).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: en.watching.start }))
    await waitFor(() =>
      expect(calls).toContain('POST /api/v1/sources {"url":"https://shop.test/lamp","folder":"","watch":"p.stock"}'),
    )

    // Its card says what is watched and what it says, and opens the same choice again.
    fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    expect(screen.getByText('€49')).toBeTruthy()
    expect(screen.queryByRole('combobox', { name: en.wholeText })).toBeNull()
    expect(screen.queryByRole('switch', { name: new RegExp(en.wholeArchive) })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.choosePart }))
    fireEvent.click(await screen.findByRole('radio', { name: /A lamp of brass/ }))
    expect(screen.queryByLabelText(en.watcherNotify)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() =>
      expect(calls).toContain('POST /api/v1/sources {"url":"https://shop.test/lamp","folder":"","watch":"page"}'),
    )
  })

  it('opens the reader on one source', async () => {
    server([go])
    let got = ''
    opened = (id) => (got = id)
    render(
      <SourcesPage
        words={en}
        demo={false}
        onMenu={nothing}
        onOpenSource={opened}
        onSettings={nothing}
        onChanged={nothing}
      />,
    )
    fireEvent.click((await screen.findByText('Go', { selector: 'span' })).closest('button')!)
    fireEvent.click(screen.getByRole('link', { name: en.itsArticles }))
    expect(got).toBe('s1')
  })
})
