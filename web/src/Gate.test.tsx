import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Status } from './api'
import { Gate } from './Gate'
import { en } from './i18n/words'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  delete window.ReadApp
  history.replaceState(null, '', '/')
})

const status: Status = { version: '1', demo: false, setup: false }
const gate = (sso?: Status['sso']) => render(<Gate words={en} status={{ ...status, sso }} onIn={() => {}} />)
const link = () => screen.queryByRole('link', { name: en.signInWith('Authentik') })

describe('Gate', () => {
  it('offers the provider only when the server has one', () => {
    gate()
    expect(link()).toBeNull()
  })

  it('says how to reach the project before signing in', () => {
    gate()
    const contact = screen.getByRole('link', { name: en.contactUs })
    expect(contact.getAttribute('href')).toBe('https://read.open-todo.app/contact/')
    expect(screen.getByRole('link', { name: 'info@open-todo.app' }).getAttribute('href')).toBe(
      'mailto:info@open-todo.app',
    )
  })

  it('leads from the demo to the website, and only from the demo', () => {
    const website = () => screen.queryByRole('link', { name: 'read.open-todo.app' })
    gate()
    expect(website()).toBeNull()
    cleanup()
    render(<Gate words={en} status={{ ...status, demo: true }} onIn={() => {}} />)
    expect(website()?.getAttribute('href')).toBe('https://read.open-todo.app')
    expect(website()?.getAttribute('target')).toBe('_blank')
  })

  it('leads to another server in an app that can change it, from the demo and from signing in', () => {
    const told: unknown[] = []
    window.ReadApp = { postMessage: (m) => told.push(m) }
    const change = (name: string) => screen.queryByRole('button', { name })
    gate()
    expect(change(en.changeServer)).toBeNull() // an older app
    cleanup()
    vi.stubGlobal('navigator', { userAgent: 'OpenTodoRead-Android/0.14.0 SignIn/1 Notify/1 Server/1' })
    gate()
    expect(change(en.changeServer)).toBeTruthy()
    cleanup()
    render(<Gate words={en} status={{ ...status, demo: true }} onIn={() => {}} />)
    change(en.ownServer)!.click()
    expect(told).toEqual(['{"v":1,"kind":"server"}'])
    vi.unstubAllGlobals()
  })

  it('offers the provider beside the password', () => {
    gate({ name: 'Authentik', only: false })
    expect(link()?.getAttribute('href')).toBe('/api/v1/oidc/start')
    expect(screen.getByLabelText(en.password)).toBeTruthy()
  })

  it('asks for no password when only the provider signs in', () => {
    gate({ name: 'Authentik', only: true })
    expect(link()).toBeTruthy()
    expect(screen.queryByLabelText(en.password)).toBeNull()
  })

  it('says why signing in did not work, and only in words of its own', () => {
    history.replaceState(null, '', '/?signin=sso_stranger')
    gate({ name: 'Authentik', only: false })
    expect(screen.getByRole('alert').textContent).toBe(en.ssoEnded.sso_stranger)
    expect(location.search).toBe('')
    cleanup()
    history.replaceState(null, '', '/?signin=constructor')
    gate({ name: 'Authentik', only: false })
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('offers the provider in a phone app that can open it', () => {
    window.ReadApp = { postMessage: () => {} }
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Mozilla/5.0 OpenTodoRead-Android/0.9.0 SignIn/1')
    gate({ name: 'Authentik', only: true })
    expect(link()).toBeTruthy()
  })

  it('sends whoever is in an older phone app to the browser', () => {
    window.ReadApp = { postMessage: () => {} }
    gate({ name: 'Authentik', only: true })
    expect(link()).toBeNull()
    expect(screen.getByText(en.ssoInBrowser('Authentik'))).toBeTruthy()
  })
})
