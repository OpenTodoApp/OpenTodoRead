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

function server() {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}`)
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url === '/api/v1/rules')
      return json({ rules: [{ id: 'r1', sourceId: '', field: 'title', words: ['sponsor'], action: 'read', hits: 3 }] })
    if (url === '/api/v1/sources') return json({ sources: [] })
    if (url === '/api/v1/ai')
      return json({ provider: '', baseUrl: '', model: '', hasKey: false, ready: false, tag: false, embed: 'words' })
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
})
