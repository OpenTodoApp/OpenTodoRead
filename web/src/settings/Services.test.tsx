import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ServiceView } from '../api'
import { en } from '../i18n/words'
import { Services } from './Services'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const off = (name: ServiceView['name']): ServiceView => ({ name, connected: false, sent: 0, waiting: 0, refused: [] })
const notion: ServiceView = {
  ...off('notion'),
  connected: true,
  account: 'Ada’s notes',
  address: 'https://www.notion.so/d1',
  choices: { what: 'all', text: true, lang: 'en' },
  sent: 3,
}

function server(first: ServiceView, answers: Record<string, [number, unknown]> = {}) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const what = `${init.method ?? 'GET'} ${url}`
    calls.push(`${what}${init.body ? ` ${String(init.body)}` : ''}`)
    const [status, body] = answers[what] ?? [
      200,
      url === '/api/v1/services' ? { services: [first, off('folder'), off('hook')] } : { key: 'whsec_x' },
    ]
    return new Response(status === 204 ? null : JSON.stringify(body), { status })
  })
  return calls
}

const me = { email: 'a@example.com', name: 'Ada' }
async function open(name: string) {
  const card = within(await screen.findByRole('region', { name }))
  fireEvent.click(card.getByRole('button', { expanded: false }))
  return card
}

describe('Settings › Other services', () => {
  it('connects Notion: the token, then where, then what goes', async () => {
    const calls = server(off('notion'), {
      'POST /api/v1/services/notion/try': [
        200,
        {
          ok: true,
          account: 'Ada’s notes',
          pages: [
            { id: 'workspace', title: '' },
            { id: 'p1', title: 'Reading' },
          ],
        },
      ],
      'PUT /api/v1/services/notion': [200, notion],
    })
    const onNote = vi.fn()
    render(<Services words={en} me={me} demo={false} onNote={onNote} onFail={() => {}} />)
    const card = await open('Notion')
    expect(card.queryByLabelText(en.svcPage)).toBeNull()
    fireEvent.change(card.getByLabelText(en.svcToken), { target: { value: ' ntn_good ' } })
    fireEvent.click(card.getByRole('button', { name: en.svcNext }))
    fireEvent.change(await card.findByLabelText(en.svcPage), { target: { value: 'p1' } })
    fireEvent.click(card.getByRole('switch', { name: en.svcMarked }))
    fireEvent.click(card.getByRole('switch', { name: en.svcBefore }))
    fireEvent.click(card.getByRole('button', { name: en.svcConnect }))
    await waitFor(() => expect(onNote).toHaveBeenCalledWith(en.svcConnected))
    const sent = calls.find((c) => c.startsWith('PUT /api/v1/services/notion ')) ?? ''
    expect(sent).toContain('"secret":"ntn_good"')
    expect(sent).toContain('"page":"p1"')
    expect(sent).toContain('"before":false')
    expect(sent).toContain('"what":"marked"')
    expect(card.getByText('Ada’s notes · 3 sent')).toBeTruthy()
  })

  it('says in the person’s words why a folder was refused', async () => {
    server(off('notion'), {
      'PUT /api/v1/services/folder': [400, { error: { code: 'service_token', message: 'x' } }],
    })
    render(<Services words={en} me={me} demo={false} onNote={() => {}} onFail={() => {}} />)
    const card = await open(en.svcName.folder)
    fireEvent.change(card.getByLabelText(en.svcFolder), { target: { value: 'https://cloud.test/dav/Read' } })
    fireEvent.change(card.getByLabelText(en.svcUser), { target: { value: 'ada' } })
    fireEvent.change(card.getByLabelText(en.svcPassword), { target: { value: 'wrong' } })
    fireEvent.click(card.getByRole('button', { name: en.svcConnect }))
    expect((await card.findByRole('alert')).textContent).toBe(en.svcWhy.token)
  })

  it('changes what goes at once, and disconnects only when sure', async () => {
    const calls = server(notion, {
      'PUT /api/v1/services/notion/choices': [200, { ...notion, choices: { what: 'all', text: false } }],
      'DELETE /api/v1/services/notion': [204, null],
    })
    const onNote = vi.fn()
    render(<Services words={en} me={me} demo={false} onNote={onNote} onFail={() => {}} />)
    const card = await open('Notion')
    fireEvent.click(card.getByRole('switch', { name: en.svcText }))
    await waitFor(() => expect(onNote).toHaveBeenCalledWith(en.svcSaved))
    expect(calls).toContain('PUT /api/v1/services/notion/choices {"text":false}')
    fireEvent.click(card.getByRole('button', { name: en.svcDisconnect }))
    expect(calls.some((c) => c.startsWith('DELETE'))).toBe(false)
    fireEvent.click(card.getByRole('button', { name: en.svcDisconnectSure }))
    await waitFor(() => expect(onNote).toHaveBeenCalledWith(en.svcDisconnected))
    expect(card.getByRole('button', { name: en.svcConnect })).toBeTruthy()
  })

  it('takes a new token when the old one no longer works, for the same database', async () => {
    const calls = server(
      { ...notion, why: 'token', waiting: 2 },
      { 'PUT /api/v1/services/notion': [200, { ...notion, waiting: 0 }] },
    )
    render(<Services words={en} me={me} demo={false} onNote={() => {}} onFail={() => {}} />)
    const card = await open('Notion')
    expect(card.getByText(en.svcWhy.token)).toBeTruthy()
    fireEvent.change(card.getByLabelText(en.svcToken), { target: { value: 'ntn_new' } })
    fireEvent.click(card.getByRole('button', { name: en.svcNewSecret }))
    await waitFor(() => expect(card.queryByText(en.svcWhy.token)).toBeNull())
    expect(calls).toContain('PUT /api/v1/services/notion {"secret":"ntn_new"}')
  })
})
