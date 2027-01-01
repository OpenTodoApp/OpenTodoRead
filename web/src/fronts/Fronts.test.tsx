import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { Reader } from '../Reader'
import { sources } from '../proposals/api-fixtures'
import { drawsOf, fromPlace, noDraws, subjectOf } from './draws'

afterEach(() => {
  cleanup()
  localStorage.clear()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
})
Element.prototype.scrollTo = () => {}
Element.prototype.scrollIntoView = () => {}
window.scrollTo = () => {}

const boats = { ...noDraws, id: 'f1', name: 'Boats', words: ['regatta'] }
const pick = (id: number, title: string, read = false) => ({
  id,
  title,
  sourceId: 's1',
  source: sources[0].name,
  url: '',
  summary: '',
  labels: [],
  read,
  signals: [],
})

/** A server with what the person made, which answers a page with two articles. */
function server(made: unknown[] = [boats]) {
  const calls: { method: string; url: string; body?: string }[] = []
  let fronts = made
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const body = init.body as string | undefined
    calls.push({ method, url, body })
    const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
    const page = { ...boats, by: 'rules', pickedAt: '2026-12-20T10:00:00Z', more: false }
    if (url.startsWith('/api/v1/fronts/preview'))
      return json({ picks: [pick(1, 'A regatta in the fog')], fits: 3, ai: false })
    if (url.startsWith('/api/v1/fronts')) {
      if (method === 'POST') {
        fronts = [...fronts, { ...JSON.parse(body!), id: 'f1', name: 'Boats' }]
        return json(fronts.at(-1), 201)
      }
      if (method === 'DELETE') {
        fronts = []
        return new Response(null, { status: 204 })
      }
      if (/fronts\/f1/.test(url))
        return json({ ...page, picks: [pick(1, 'A regatta in the fog'), pick(2, 'The boat yard closes')] })
      return json({ fronts })
    }
    if (url.startsWith('/api/v1/today')) return json({ picks: [] })
    return json({
      sources,
      labels: [],
      suggestions: [],
      entities: [],
      watchers: [],
      pins: [],
      apps: [],
      items: [],
      mutes: [],
      proposals: [],
      next: '',
    })
  })
  return calls
}
const open = (path = '/') => {
  history.replaceState(null, '', path)
  render(<Reader words={en} me={{ email: 'a@b.c', name: 'A' }} version="1" demo={false} onOut={() => {}} />)
}

describe('front pages', () => {
  it('are made from the sidebar, tried while the person writes, and open once made', async () => {
    const calls = server([])
    open()
    fireEvent.click((await screen.findAllByRole('button', { name: en.fronts.add }))[0])
    const dialog = await screen.findByRole('dialog')
    const create = within(dialog).getByRole<HTMLButtonElement>('button', { name: en.fronts.create })
    expect(create.disabled).toBe(true)
    fireEvent.change(within(dialog).getByLabelText(en.fronts.about), { target: { value: 'regattas' } })
    await within(dialog).findByText('A regatta in the fog')
    within(dialog).getByText(en.fronts.fits(3))
    fireEvent.click(create)
    await screen.findByRole('heading', { level: 1, name: 'Boats' })
    expect(location.pathname).toBe('/fronts/f1')
    const made = calls.find((c) => c.method === 'POST' && c.url === '/api/v1/fronts')
    expect(JSON.parse(made!.body!)).toMatchObject({ about: 'regattas', either: false })
  })

  it('open by their address, and say nothing of the other places', async () => {
    server()
    open('/fronts/f1')
    const page = await screen.findByRole('main', { name: 'Boats' })
    await within(page).findByText('A regatta in the fog')
    within(page).getByText('The boat yard closes')
    expect(
      screen.getAllByRole('button', { name: 'Boats' }).some((b) => b.getAttribute('aria-current') === 'page'),
    ).toBe(true)
  })

  it('come back after Remove, with Undo', async () => {
    const calls = server()
    open('/fronts/f1')
    const page = await screen.findByRole('main', { name: 'Boats' })
    fireEvent.click(within(page).getByRole('button', { name: en.listOptions }))
    fireEvent.click(await screen.findByText(en.remove))
    fireEvent.click(await screen.findByRole('button', { name: en.undo }))
    await waitFor(() => expect(calls.filter((c) => c.method === 'POST' && c.url === '/api/v1/fronts')).toHaveLength(1))
    expect(calls.some((c) => c.method === 'DELETE' && c.url === '/api/v1/fronts/f1')).toBe(true)
  })

  it('take an article off with less like this', async () => {
    const calls = server()
    open('/fronts/f1')
    const page = await screen.findByRole('main', { name: 'Boats' })
    await within(page).findByText('The boat yard closes')
    fireEvent.click(within(page).getAllByRole('button', { name: en.whyAndActions('A regatta in the fog') })[0])
    fireEvent.click(await screen.findByText(en.lessLikeThis))
    await waitFor(() => expect(calls.some((c) => c.url.startsWith('/api/v1/today/feedback/1'))).toBe(true))
  })
})

describe('what a page draws from', () => {
  it('begins with the list it is made of', () => {
    expect(fromPlace({ show: 'all', folder: 'Tech' }, 'Tech')).toMatchObject({ name: 'Tech', folders: ['Tech'] })
    expect(fromPlace({ show: 'all' }, 'All')).toBeUndefined()
  })
  it('takes either only with a subject and a place', () => {
    expect(drawsOf({ ...noDraws, about: 'x', either: true }).either).toBe(false)
    expect(drawsOf({ ...noDraws, about: 'x', folders: ['y'], either: true }).either).toBe(true)
  })
  it('is looked for on the web without the marks of a search', () => {
    expect(subjectOf({ ...boats, words: ['"Go 2"', 'rust'] })).toBe('Go 2, rust')
  })
})
