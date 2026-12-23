// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { api, type LabelFeed } from '../api'
import { en as words } from '../i18n/words'
import { ShareFeed } from './ShareFeed'

const feed: LabelFeed = { url: 'https://read.example.com/feed/abc', whole: false, since: '2026-12-23T08:00:00Z' }

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const show = (now: LabelFeed | null) => {
  vi.spyOn(api, 'labelFeed').mockResolvedValue({ feed: now })
  const onChanged = vi.fn()
  render(<ShareFeed words={words} label="For Anna" onClose={() => {}} onChanged={onChanged} />)
  return onChanged
}
const flip = async () => {
  const sw = screen.getByRole('switch', { name: new RegExp(words.shareFeedOn) })
  await vi.waitFor(() => expect(sw.hasAttribute('disabled')).toBe(false))
  fireEvent.click(sw)
}

test('nothing is shared until the switch is turned on, and then the address is copied', async () => {
  const share = vi.spyOn(api, 'shareLabel').mockResolvedValue({ feed })
  const writeText = vi.fn(() => Promise.resolve())
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  const onChanged = show(null)
  expect(screen.queryByLabelText(words.feedAddress)).toBeNull()
  expect(share).not.toHaveBeenCalled()
  await flip()
  expect((await screen.findByLabelText<HTMLInputElement>(words.feedAddress)).value).toBe(feed.url)
  expect(share).toHaveBeenCalledWith('For Anna')
  expect(onChanged).toHaveBeenCalledTimes(1)
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await vi.waitFor(() => expect(writeText).toHaveBeenCalledWith(feed.url))
})

test('a new address asks first, and turning it off ends the feed', async () => {
  const renew = vi.spyOn(api, 'renewLabelFeed').mockResolvedValue({ feed: { ...feed, url: `${feed.url}2` } })
  const stop = vi.spyOn(api, 'unshareLabel').mockResolvedValue()
  show(feed)
  fireEvent.click(await screen.findByRole('button', { name: words.feedRenew }))
  expect(renew).not.toHaveBeenCalled()
  fireEvent.click(screen.getByRole('button', { name: words.feedRenewSure }))
  await vi.waitFor(() => expect(screen.getByLabelText<HTMLInputElement>(words.feedAddress).value).toBe(`${feed.url}2`))
  await flip()
  await vi.waitFor(() => expect(screen.queryByLabelText(words.feedAddress)).toBeNull())
  expect(stop).toHaveBeenCalledWith('For Anna')
})

test('whole articles are chosen, never the default', async () => {
  const share = vi.spyOn(api, 'shareLabel').mockResolvedValue({ feed: { ...feed, whole: true } })
  show(feed)
  const whole = await screen.findByRole('radio', { name: words.feedWhole })
  expect(whole.getAttribute('aria-checked')).toBe('false')
  fireEvent.click(whole)
  await screen.findByText(words.feedWholeLine)
  expect(share).toHaveBeenCalledWith('For Anna', true)
})
