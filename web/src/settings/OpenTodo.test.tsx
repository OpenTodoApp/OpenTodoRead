import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { OpenTodo } from './OpenTodo'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const me = { email: 'a@example.com', name: 'Ada' }
const choices = {
  moments: ['later'],
  shape: 'each',
  link: 'read',
  project: '',
  projectName: '',
  labels: [],
  back: true,
  forth: true,
  lang: 'en',
}
const linked = {
  linked: true,
  url: 'https://todo.test',
  account: 'Ada',
  choices,
  checkedAt: '2026-12-21T10:00:00Z',
  sent: 2,
  open: 1,
  passages: [
    {
      item: 7,
      title: 'Why SQLite',
      source: 'News',
      kind: 'opentodo',
      at: '2026-12-21T10:00:00Z',
      task: 'https://todo.test/task/t1',
    },
  ],
}

function server(start: unknown, tried: unknown = { ok: true, account: 'Ada', projects: [] }) {
  const calls: string[] = []
  let view = start
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url === '/api/v1/opentodo' && init.method === 'PUT') {
      view = linked
      return json(linked)
    }
    if (url === '/api/v1/opentodo') return json(view)
    if (url === '/api/v1/opentodo/try') return json(tried)
    if (url === '/api/v1/opentodo/projects')
      return json({ ok: true, projects: [{ id: 'p1', name: 'Da leggere' }], labels: [] })
    if (url === '/api/v1/opentodo/choices') return json(JSON.parse(String(init.body)))
    return json({})
  })
  return calls
}

const props = { words: en, me, demo: false, onNote: () => {}, onFail: () => {} }

describe('Settings › OpenTodo', () => {
  it('links after trying the address and the token', async () => {
    const calls = server({ linked: false, choices, sent: 0, open: 0, passages: [] })
    const onLinked = vi.fn() // the sidebar shows the apps of that OpenTodo at once
    render(<OpenTodo {...props} onLinked={onLinked} />)
    fireEvent.change(await screen.findByLabelText(en.otdAddress), { target: { value: 'https://todo.test' } })
    fireEvent.change(screen.getByLabelText(en.otdToken), { target: { value: 'ot_good' } })
    fireEvent.click(screen.getByRole('button', { name: en.otdTryLink }))
    await screen.findByText(en.otdLinked('todo.test'))
    expect(onLinked).toHaveBeenCalledOnce()
    expect(calls.some((c) => c.startsWith('POST /api/v1/opentodo/try') && c.includes('ot_good'))).toBe(true)
    expect(calls.some((c) => c.startsWith('PUT /api/v1/opentodo '))).toBe(true)
  })

  it('says why a token is refused, and saves nothing', async () => {
    const calls = server({ linked: false, choices, sent: 0, open: 0, passages: [] }, { ok: false, why: 'token' })
    render(<OpenTodo {...props} />)
    fireEvent.change(await screen.findByLabelText(en.otdAddress), { target: { value: 'https://todo.test' } })
    fireEvent.change(screen.getByLabelText(en.otdToken), { target: { value: 'ot_bad' } })
    fireEvent.click(screen.getByRole('button', { name: en.otdTryLink }))
    await screen.findByText(en.otdWhy.token)
    expect(calls.some((c) => c.startsWith('PUT'))).toBe(false)
  })

  it('reads as two sentences whose words are choices', async () => {
    const calls = server(linked)
    render(<OpenTodo {...props} />)
    const shape = await screen.findByLabelText(en.otdLabel.shape)
    await screen.findByRole('option', { name: 'Da leggere' })
    fireEvent.change(shape, { target: { value: 'day' } })
    fireEvent.change(screen.getByLabelText(en.otdLabel.project), { target: { value: 'p1' } })
    fireEvent.change(screen.getByLabelText(en.otdLabel.moment), { target: { value: 'button' } })
    await waitFor(() => expect(calls.filter((c) => c.startsWith('PUT /api/v1/opentodo/choices')).length).toBe(3))
    const last = calls.filter((c) => c.startsWith('PUT /api/v1/opentodo/choices')).at(-1) ?? ''
    expect(last).toContain('"shape":"day"')
    expect(last).toContain('"projectName":"Da leggere"')
    expect(last).toContain('"moments":[]')
    // The digest shows in the preview, and the passages below.
    expect(screen.getByText(en.otdDigest(false, 3))).toBeTruthy()
    expect(screen.getByText(en.otdPassage.opentodo('Why SQLite'))).toBeTruthy()
  })
})
