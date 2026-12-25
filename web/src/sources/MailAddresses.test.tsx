// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Mail } from '../api'
import { en } from '../i18n/words'
import { MailAddresses } from './MailAddresses'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const mail: Mail = { connected: true, address: 'me@example.com', addresses: [], senders: [] }

describe('MailAddresses', () => {
  it('writes an address for newsletters and one for Later, of any name', async () => {
    const calls: string[] = []
    const saved = [
      { address: 'me+news@example.com', for: 'newsletters' },
      { address: 'me+anything@example.com', for: 'later' },
    ]
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      calls.push(`${init.method} ${url} ${String(init.body)}`)
      return new Response(JSON.stringify({ ...mail, addresses: saved }))
    })
    const changed = vi.fn()
    render(<MailAddresses words={en} mail={mail} onChanged={changed} />)
    expect(screen.queryByRole('button', { name: en.save })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.mailAddressAdd }))
    // The example comes from the person's own address.
    fireEvent.change(screen.getByPlaceholderText('me+news@example.com'), { target: { value: 'me+news@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: en.mailAddressAdd }))
    fireEvent.change(screen.getByPlaceholderText('me+later@example.com'), {
      target: { value: 'me+anything@example.com' },
    })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(changed).toHaveBeenCalled())
    expect(calls).toEqual([`PUT /api/v1/mail/addresses ${JSON.stringify({ addresses: saved })}`])
  })

  it('says what is wrong, and keeps what was written', async () => {
    vi.stubGlobal(
      'fetch',
      async () => new Response(JSON.stringify({ error: { code: 'mail_addresses', message: 'x' } }), { status: 400 }),
    )
    const addresses = [{ address: 'me+news@example.com', for: 'newsletters' as const }]
    render(<MailAddresses words={en} mail={{ ...mail, addresses }} onChanged={() => {}} />)
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'later' } })
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    expect(await screen.findByText(en.mailAddressesWrong)).toBeTruthy()
    expect((screen.getByRole('combobox') as HTMLSelectElement).value).toBe('later')
    fireEvent.click(screen.getByRole('button', { name: en.mailAddressRemove('me+news@example.com') }))
    expect(screen.queryByRole('combobox')).toBeNull()
  })
})
