import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { FoundSites } from './FindSites'
import { notSearched, sites } from './fixtures'
import { isSubject, useDiscover } from './useDiscover'
import { EngineDialog } from './WebEngine'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })

function serve(answer: (method: string, path: string, body: unknown) => Response) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const path = url.replace('/api/v1', '')
    calls.push(`${method} ${path} ${init.body ?? ''}`.trim())
    return answer(method, path, init.body && JSON.parse(String(init.body)))
  })
  return calls
}

const nothing = () => {}

function Page({ onFollowed = nothing }: { onFollowed?: () => void }) {
  const found = useDiscover(onFollowed)
  return (
    <>
      <button onClick={() => void found.search('physics')}>go</button>
      {found.asking && <p>asked for an engine</p>}
      {found.about && (
        <FoundSites
          words={en}
          found={found}
          onLook={nothing}
          onFollowSubject={nothing}
          onOpen={nothing}
          onEngine={nothing}
        />
      )}
    </>
  )
}

it('tells a subject from an address', () => {
  for (const s of ['physics', 'fisica spiegata bene', 'node.js at work']) expect(isSubject(s), s).toBe(true)
  for (const s of ['', ' ', 'go.dev', 'https://go.dev', 'localhost:8080', '@ada@example.social', 'https://a.b/c d'])
    expect(isSubject(s), s).toBe(false)
})

it('shows the sites as they come, follows one, puts one away and brings it back', async () => {
  let more: (line: unknown) => void = nothing
  let end = nothing
  const calls = serve((_, path) => {
    if (path === '/discover')
      return new Response(
        new ReadableStream({
          start(c) {
            more = (line) => c.enqueue(new TextEncoder().encode(JSON.stringify(line) + '\n'))
            end = () => c.close()
          },
        }),
        { status: 200, headers: { 'Content-Type': 'application/x-ndjson' } },
      )
    if (path === '/sources') return json({ source: { id: 's9' } })
    return json({})
  })
  const followed = vi.fn<() => void>()
  render(<Page onFollowed={followed} />)
  fireEvent.click(screen.getByText('go'))
  await screen.findByText(en.find.looking)
  await waitFor(() => expect(more).not.toBe(nothing))
  more({ site: sites[0] })
  await screen.findByText(sites[0].title)
  expect(screen.getByText(en.find.looking)).toBeTruthy()
  more({ site: sites[1] })
  more({ done: true })
  end()
  await screen.findByText(en.find.done(2))

  fireEvent.click(screen.getByRole('button', { name: en.followName(sites[0].title) }))
  await screen.findByText(en.find.followed)
  await waitFor(() => expect(followed).toHaveBeenCalled())

  fireEvent.click(screen.getByRole('button', { name: en.find.refuse(sites[1].title) }))
  fireEvent.click(await screen.findByRole('button', { name: en.undo }))
  await screen.findByRole('button', { name: en.followName(sites[1].title) })
  expect(calls.filter((c) => c.includes('refused'))).toEqual([
    `POST /discover/refused {"url":"${sites[1].url}","back":false}`,
    `POST /discover/refused {"url":"${sites[1].url}","back":true}`,
  ])
})

it('shows two articles where a site describes itself with nothing', () => {
  const articles = [{ title: 'First' }, { title: 'Second' }] as (typeof sites)[0]['articles']
  const found = ['2', sites[0].title].map((description, n) => ({
    site: { ...sites[0], url: `https://${n}.example`, description, articles },
  }))
  render(
    <FoundSites
      words={en}
      found={{ ...notSearched, about: 'physics', sites: found }}
      onLook={nothing}
      onFollowSubject={nothing}
      onOpen={nothing}
      onEngine={nothing}
    />,
  )
  expect(screen.getAllByText('First · Second')).toHaveLength(2)
})

it('asks for an engine when there is none, and says what an engine refused', async () => {
  let code = 'no_engine'
  serve(() => json({ error: { code, message: '' } }, 409))
  render(<Page />)
  fireEvent.click(screen.getByText('go'))
  await screen.findByText('asked for an engine')
  code = 'engine_limit'
  fireEvent.click(screen.getByText('go'))
  await screen.findByText(en.find.problem.engine_limit)
  expect(screen.queryByText('asked for an engine')).toBeNull()
})

it('tries a key before it keeps it', async () => {
  let good = false
  const calls = serve((method, path) => {
    if (path.endsWith('/try'))
      return good ? json({ ok: true }) : json({ error: { code: 'engine_key', message: '' } }, 502)
    if (method === 'PUT') return json({ engine: 'tavily', hasKey: true, ready: true })
    return json({ engine: '', hasKey: false, ready: false })
  })
  const ready = vi.fn<() => void>()
  render(<EngineDialog words={en} searching onClose={nothing} onReady={ready} />)
  fireEvent.change(await screen.findByLabelText(en.apiKey), { target: { value: ' abc ' } })
  const go = screen.getByText(en.find.connectAndSearch)
  fireEvent.click(go)
  await screen.findByText(en.find.problem.engine_key)
  expect(calls.some((c) => c.startsWith('PUT'))).toBe(false)
  good = true
  fireEvent.click(go)
  await waitFor(() => expect(ready).toHaveBeenCalled())
  expect(calls).toContain('PUT /discover/engine {"engine":"tavily","key":"abc"}')
})
