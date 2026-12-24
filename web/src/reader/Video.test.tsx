import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import { EpisodeText } from './EpisodeText'
import { Video } from './Video'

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
