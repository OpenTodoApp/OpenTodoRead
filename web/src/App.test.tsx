import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { App, inviteFrom } from './App'
import { en, it as italian } from './i18n/words'

afterEach(cleanup)

describe('App', () => {
  it('asks for the code on a new server', async () => {
    render(<App words={en} load={async () => ({ version: '0.1.0', demo: false, setup: true })} />)
    expect(await screen.findByRole('heading', { name: en.setupTitle })).toBeTruthy()
    expect(screen.getByLabelText(en.code)).toBeTruthy()
  })

  it('asks to sign in on a server that has an owner', async () => {
    render(<App words={en} load={async () => ({ version: '0.1.0', demo: false, setup: false })} />)
    expect(await screen.findByRole('heading', { name: en.signInTitle })).toBeTruthy()
    expect(screen.queryByLabelText(en.code)).toBeNull()
  })

  it('offers the demo on the demo', async () => {
    render(<App words={italian} load={async () => ({ version: '0.1.0', demo: true, setup: false })} />)
    expect(await screen.findByRole('button', { name: italian.tryDemo })).toBeTruthy()
  })

  it('says so when the server does not answer', async () => {
    render(<App words={en} load={async () => Promise.reject(new Error('offline'))} />)
    expect((await screen.findByRole('alert')).textContent).toBe(en.offline)
  })

  it('reads an invite only from its own link', () => {
    expect(inviteFrom('#/join/abcdefghijklmnopqrstuvwxyz_-0123')).toBe('abcdefghijklmnopqrstuvwxyz_-0123')
    expect(inviteFrom('#/join/short')).toBeNull()
    expect(inviteFrom('#/other/abcdefghijklmnopqrstuvwxyz')).toBeNull()
  })
})
