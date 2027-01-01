import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import { useArticle } from './useArticle'
import { WholeText } from './WholeText'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
})

const cut = { id: 1, url: 'https://a.test/1', content: 'Two lines […]', labels: [], page: 'wanted' } as unknown as Item

/** A server with one cut article; page answers the request for its page. */
function server(page: () => Response) {
  const calls: string[] = []
  const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}`)
    if (url === '/api/v1/items/1/page') {
      return init.method === 'DELETE' ? json({ item: { ...cut, page: undefined } }) : page()
    }
    if (url === '/api/v1/items/1') return json({ item: cut })
    return json({ items: [], known: [], linked: false })
  })
  return calls
}

async function opened() {
  const { result } = renderHook(() => useArticle(en, 'en'))
  await act(async () => {
    result.current.show(cut)
    await result.current.fill(1)
  })
  return result
}

describe('an article its feed cut', () => {
  it('shows the feed’s text, then the whole text, and goes back', async () => {
    let answer = (_: Response) => {}
    const calls = server(() => new Promise<Response>((done) => (answer = done)) as unknown as Response)
    const article = await opened()
    expect(article.current.open?.content).toBe('Two lines […]')
    expect(article.current.page).toBe('reading')
    await act(async () =>
      answer(new Response(JSON.stringify({ item: { ...cut, page: 'read', content: 'All of it' } }))),
    )
    await waitFor(() => expect(article.current.open?.content).toBe('All of it'))
    expect(article.current.page).toBeUndefined()
    await act(async () => article.current.leavePage(1))
    expect(calls).toContain('DELETE /api/v1/items/1/page')
    expect(article.current.open?.content).toBe('Two lines […]')
    expect(calls.filter((c) => c === 'POST /api/v1/items/1/page')).toHaveLength(1)
  })

  it.each([
    ['page_unreadable', 502, 'failed'],
    ['page_says_no_more', 422, 'no-more'],
  ])('keeps the feed’s text when its page gives nothing (%s)', async (code, status, said) => {
    server(() => new Response(JSON.stringify({ error: { code, message: 'No.' } }), { status }))
    const article = await opened()
    await waitFor(() => expect(article.current.page).toBe(said))
    expect(article.current.open?.content).toBe('Two lines […]')
    expect(article.current.problem).toBe('')
  })
})

describe('back from the article’s own page', () => {
  it('shows the whole text the extension gave Read meanwhile, and leaves a shorter one', async () => {
    let now = cut
    vi.stubGlobal('fetch', async (url: string) => {
      if (url === '/api/v1/items/1') return new Response(JSON.stringify({ item: now }))
      if (url === '/api/v1/items/1/page')
        return new Response('{"error":{"code":"page_says_no_more","message":"No."}}', { status: 422 })
      return new Response('{"items":[],"known":[],"linked":false}')
    })
    const article = await opened()
    await waitFor(() => expect(article.current.page).toBe('no-more'))
    now = { ...cut, page: 'read', content: 'All of it, as who pays reads it' } as Item
    await act(async () => void document.dispatchEvent(new Event('visibilitychange')))
    await waitFor(() => expect(article.current.open?.content).toBe('All of it, as who pays reads it'))
    expect(article.current.page).toBeUndefined()
    now = { ...cut, page: 'read', content: 'Less' } as Item
    await act(async () => void document.dispatchEvent(new Event('visibilitychange')))
    expect(article.current.open?.content).toBe('All of it, as who pays reads it')
  })
})

describe('the end of the text', () => {
  it('says where the text is from and offers the other', () => {
    const onPage = vi.fn()
    const onFeed = vi.fn()
    const { rerender } = render(
      <WholeText words={en} item={{ ...cut, page: 'read' }} onPage={onPage} onFeed={onFeed} />,
    )
    expect(screen.getByRole('status').textContent).toBe(en.pageRead)
    fireEvent.click(screen.getByRole('button', { name: en.pageBack }))
    expect(onFeed).toHaveBeenCalled()
    rerender(<WholeText words={en} item={{ ...cut, page: 'read', byService: true }} onPage={onPage} onFeed={onFeed} />)
    expect(screen.getByRole('status').textContent).toBe(en.pageByService)
    rerender(<WholeText words={en} item={cut} work="failed" onPage={onPage} onFeed={onFeed} />)
    fireEvent.click(screen.getByRole('button', { name: en.pageRetry }))
    expect(onPage).toHaveBeenCalled()
    rerender(<WholeText words={en} item={cut} />)
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.getByRole('link')).toBeTruthy()
  })
})
