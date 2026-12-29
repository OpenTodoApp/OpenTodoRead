import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { api, Refusal } from '../api'
import { en as words } from '../i18n/words'
import { Follows } from './Follows'

afterEach(() => vi.restoreAllMocks())
const person = (name: string, following = false) => ({
  name,
  handle: `@${name.toLowerCase()}@m.example`,
  url: `https://m.example/@${name.toLowerCase()}.rss`,
  siteUrl: '',
  following,
})
const show = (onFollowed = vi.fn()) => {
  render(
    <Follows
      words={words}
      account="https://m.example/@ada.rss"
      network="Mastodon"
      name="Ada"
      folders={[]}
      onBack={() => {}}
      onFollowed={onFollowed}
    />,
  )
  return onFollowed
}

it('follows the accounts picked, and not those followed already', async () => {
  vi.spyOn(api, 'follows').mockResolvedValue({
    network: 'Mastodon',
    people: [person('Bob'), person('Eve', true), person('Dan')],
    left: 1,
    more: false,
  })
  const follow = vi.spyOn(api, 'followFollows').mockResolvedValue({ added: 1 })
  const done = show()
  expect(await screen.findByText('Ada follows 3 accounts.')).toBeTruthy()
  expect((screen.getByRole('checkbox', { name: /Eve/ }) as HTMLInputElement).disabled).toBe(true)
  fireEvent.click(screen.getByRole('button', { name: words.pickAll }))
  fireEvent.click(screen.getByRole('checkbox', { name: /Dan/ }))
  fireEvent.click(screen.getByRole('button', { name: 'Follow 1' }))
  await waitFor(() => expect(done).toHaveBeenCalledWith(1))
  expect(follow).toHaveBeenCalledWith('https://m.example/@ada.rss', ['https://m.example/@bob.rss'], 'Mastodon')
})

it('says so when the account hides whom it follows', async () => {
  vi.spyOn(api, 'follows').mockRejectedValue(new Refusal(409, 'follows_hidden', 'hidden'))
  show()
  expect(await screen.findByText(words.sourceRefused.follows_hidden!)).toBeTruthy()
})
