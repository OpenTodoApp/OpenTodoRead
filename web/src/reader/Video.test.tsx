import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import { EpisodeText } from './EpisodeText'
import { Video } from './Video'

afterEach(cleanup)

const item = {
  id: 7,
  title: 'How tides work',
  page: 'said',
  picture: '/api/v1/image?u=1',
  video: 'https://www.youtube-nocookie.com/embed/abcdefghijk',
  content: '<p data-at="75" data-clock="1:15">Twice a day.</p>',
} as Item

it('asks YouTube for nothing until the video is pressed', () => {
  const onPlay = vi.fn()
  const { container, rerender } = render(<Video words={en} item={item} onPlay={onPlay} />)
  expect(container.innerHTML).not.toContain('youtube')
  fireEvent.click(screen.getByRole('button', { name: en.playVideo }))
  expect(onPlay).toHaveBeenCalledWith(0)
  rerender(<Video words={en} item={item} from={75} onPlay={onPlay} />)
  expect(screen.getByTitle<HTMLIFrameElement>('How tides work').src).toMatch(
    /^https:\/\/www\.youtube-nocookie\.com\/embed\/abcdefghijk\?.*start=75$/,
  )
  fireEvent.click(screen.getByRole('button', { name: en.closeVideo }))
  expect(onPlay).toHaveBeenLastCalledWith()
})

it('plays from the paragraph pressed', () => {
  const onSecond = vi.fn()
  render(<EpisodeText item={item} onSecond={onSecond} words={en} html={item.content!} cite="" />)
  fireEvent.click(screen.getByText('Twice a day.'))
  expect(onSecond).toHaveBeenCalledWith(75)
})

const youtube = 'https://www.youtube-nocookie.com'

/** The player pressed, with what its frame says to the page. */
function pressed() {
  const onTime = vi.fn()
  render(<Video words={en} item={item} from={75} onPlay={vi.fn()} onTime={onTime} />)
  const frame = screen.getByTitle<HTMLIFrameElement>('How tides work')
  const says = (info: unknown, from: Partial<MessageEventInit> = {}) =>
    window.dispatchEvent(
      new MessageEvent('message', {
        data: JSON.stringify({ event: 'infoDelivery', info }),
        origin: youtube,
        source: frame.contentWindow,
        ...from,
      }),
    )
  return { onTime, frame, says }
}

it('hears where the video is, once a second, from when it plays', () => {
  const { onTime, says } = pressed()
  says({ playerState: 3, currentTime: 0 }) // a new player is at the start before it goes where it was asked to
  says({ playerState: -1, currentTime: 75 })
  expect(onTime).not.toHaveBeenCalled()
  says({ playerState: 1, currentTime: 75.2 })
  says({ currentTime: 75.9 })
  says({ currentTime: 76.1 })
  says({ playerState: 2 })
  says({ playerState: 1, currentTime: 90 })
  expect(onTime.mock.calls).toEqual([[75], [76], [90]])
})

it('hears only its own frame, and only a time', () => {
  const { onTime, says } = pressed()
  says({ playerState: 1 })
  says({ currentTime: 80 }, { origin: 'https://evil.test' })
  says({ currentTime: 80 }, { source: window })
  says({ currentTime: '80' })
  says({ currentTime: -1 })
  says(null)
  says(undefined, { data: 'not JSON' })
  says(undefined, { data: 'null' })
  says(undefined, { data: { info: { currentTime: 80 } } })
  expect(onTime).not.toHaveBeenCalled()
})

it('asks the player until it answers', () => {
  vi.useFakeTimers()
  const { frame, says } = pressed()
  const ask = vi.spyOn(frame.contentWindow!, 'postMessage').mockImplementation(() => {})
  fireEvent.load(frame)
  vi.advanceTimersByTime(1000)
  expect(ask).toHaveBeenCalledTimes(3)
  expect(ask).toHaveBeenCalledWith('{"event":"listening"}', youtube)
  says(null)
  vi.advanceTimersByTime(5000)
  expect(ask).toHaveBeenCalledTimes(3)
  vi.useRealTimers()
})

it('marks what is said in the video, and goes there when it plays', () => {
  const scroll = vi.fn()
  Element.prototype.scrollIntoView = scroll
  const place = vi.spyOn(Element.prototype, 'getBoundingClientRect')
  place.mockReturnValue({ top: 5000, bottom: 5100 } as DOMRect)
  const html = '<p data-at="0">One.</p><p data-at="75">Two.</p><p data-at="90">Three.</p>'
  const text = (video?: { at: number; begun: boolean }) => (
    <EpisodeText item={item} video={video} onSecond={vi.fn()} words={en} html={html} cite="" />
  )
  const now = () => document.querySelector('[data-now]')?.textContent
  const { rerender } = render(text())
  expect(now()).toBeUndefined()
  rerender(text({ at: 75, begun: false }))
  expect(now()).toBe('Two.')
  expect(scroll).not.toHaveBeenCalled()
  rerender(text({ at: 75, begun: true }))
  expect(scroll).toHaveBeenCalledTimes(1)
  // They went to read something else: the mark goes on, the page stays.
  rerender(text({ at: 90, begun: true }))
  expect(now()).toBe('Three.')
  expect(scroll).toHaveBeenCalledTimes(1)
  rerender(text())
  expect(now()).toBeUndefined()
  place.mockRestore()
})
