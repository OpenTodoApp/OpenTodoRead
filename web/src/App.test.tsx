import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { App, readStatus } from './App'
import { en, it as italian } from './i18n/words'

describe('App', () => {
  it('shows the name and an empty state, and no demo banner on an ordinary server', async () => {
    render(<App words={en} load={async () => ({ version: '0.1.0', demo: false })} />)
    expect(screen.getByRole('heading', { level: 1, name: 'OpenTodo Read' })).toBeTruthy()
    expect(await screen.findByText(en.emptyTitle)).toBeTruthy()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('says it is the demo on the demo', async () => {
    render(<App words={italian} load={async () => ({ version: '0.1.0', demo: true })} />)
    expect((await screen.findByRole('status')).textContent).toBe(italian.demo)
  })

  it('opens when the server does not answer', async () => {
    expect(await readStatus(async () => Promise.reject(new Error('offline')))).toBeNull()
    expect(await readStatus(async () => new Response('', { status: 503 }))).toBeNull()
    const ok = await readStatus(async () => Response.json({ version: '1', demo: true }))
    expect(ok).toEqual({ version: '1', demo: true })
  })
})
