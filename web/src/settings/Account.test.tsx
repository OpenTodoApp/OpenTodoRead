import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Person } from '../api'
import { en } from '../i18n/words'
import { Account } from './Account'

const me: Person = { email: 'ada@example.com', name: 'Ada Lovelace' }
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function page(answer: (path: string, body: Record<string, string>) => [number, unknown], demo = false, who = me) {
  const calls: [string, string, unknown][] = []
  vi.stubGlobal('fetch', async (path: string, init: RequestInit) => {
    const body = JSON.parse(String(init.body ?? '{}')) as Record<string, string>
    calls.push([init.method!, path, body])
    const [status, said] = answer(path, body)
    return new Response(status === 204 ? null : JSON.stringify(said), { status })
  })
  const onMe = vi.fn()
  const onNote = vi.fn()
  render(<Account words={en} me={who} demo={demo} onMe={onMe} onNote={onNote} onOut={() => {}} />)
  return { calls, onMe, onNote }
}
const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))
const write = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } })

describe('Account', () => {
  it('changes the name', async () => {
    const { calls, onMe } = page((_, b) => [200, { me: { ...me, name: b.name } }])
    press(en.changeName)
    write(en.nameLabel, 'Ada')
    press(en.save)
    await waitFor(() => expect(onMe).toHaveBeenCalledWith({ ...me, name: 'Ada' }))
    expect(calls).toEqual([['PATCH', '/api/v1/me', { name: 'Ada' }]])
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('changes the address only with the password, and says why it did not', async () => {
    const { onMe, onNote } = page((_, b) =>
      b.password === 'right password'
        ? [200, { me: { ...me, email: b.email } }]
        : [403, { error: { code: 'wrong_password', message: 'no' } }],
    )
    press(en.changeEmail)
    write(en.newEmail, 'ada@lovelace.org')
    write(en.yourPassword, 'wrong')
    press(en.save)
    expect((await screen.findByRole('alert')).textContent).toBe(en.wrongPassword)
    expect(onMe).not.toHaveBeenCalled()
    write(en.yourPassword, 'right password')
    press(en.save)
    await waitFor(() => expect(onNote).toHaveBeenCalledWith(en.emailChanged('ada@lovelace.org')))
  })

  it('chooses a drawing and a colour, with the arrows too', async () => {
    const { calls } = page(() => [200, { me }])
    press(en.changePicture)
    fireEvent.click(screen.getByRole('radio', { name: en.covers.sun }))
    fireEvent.keyDown(screen.getByRole('radio', { name: en.covers.sun }), { key: 'ArrowRight' })
    fireEvent.click(screen.getByRole('radio', { name: en.hues.indigo }))
    press(en.save)
    await waitFor(() => expect(calls).toEqual([['PUT', '/api/v1/me/face', { kind: 'arches', hue: 'indigo' }]]))
  })

  it('says when a file is not an image', async () => {
    page(() => [200, { me }])
    vi.stubGlobal('createImageBitmap', async () => {
      throw new Error('no')
    })
    press(en.changePicture)
    fireEvent.click(screen.getByRole('radio', { name: en.photo }))
    fireEvent.change(screen.getByLabelText(en.choosePhoto), { target: { files: [new File(['x'], 'x.txt')] } })
    expect((await screen.findByRole('alert')).textContent).toBe(en.photoUnread)
    expect(screen.getByRole('button', { name: en.save })).toHaveProperty('disabled', true)
  })

  it('disconnects the provider with the password, and connects it on the provider’s page', async () => {
    const sso = { name: 'Authentik', only: true, connected: true, as: 'ada@home.example' }
    const { calls, onMe } = page(() => [200, { me }], false, { ...me, sso })
    expect(screen.getByText('ada@home.example')).toBeTruthy()
    expect(screen.getByText(en.ssoOnly('Authentik'))).toBeTruthy()
    press(en.disconnectSSO('Authentik'))
    write(en.yourPassword, 'right password')
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: en.ssoDisconnect }))
    await waitFor(() => expect(onMe).toHaveBeenCalledWith(me))
    expect(calls).toEqual([['POST', '/api/v1/oidc/disconnect', { password: 'right password' }]])
  })

  it('says once how the trip to the provider ended', () => {
    history.replaceState(null, '', '/settings/account?signin=sso_failed')
    page(() => [200, {}], false, { ...me, sso: { name: 'Authentik', only: false, connected: false } })
    expect(screen.getByRole('alert').textContent).toBe(en.ssoEnded.sso_failed)
    expect(location.search).toBe('')
  })

  it('has nothing to change on the demo', () => {
    page(() => [200, {}], true)
    expect(screen.queryByRole('button', { name: en.changePicture })).toBeNull()
    expect(screen.queryByRole('button', { name: en.changeEmail })).toBeNull()
  })
})
