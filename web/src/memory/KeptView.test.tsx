import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import type { Kept } from '../api'
import { en } from '../i18n/words'
import { KeptView } from './KeptView'

afterEach(cleanup)

const kept: Kept = {
  id: 7,
  url: 'https://www.youtube.com/watch?v=abcdefghijk',
  title: 'How tides work',
  source: 'youtube.com',
  category: '',
  collections: [],
  keptAt: '2026-12-01T00:00:00Z',
  marks: [],
  markCount: 0,
  noteCount: 0,
  picture: '/api/v1/image?u=1',
  video: 'https://www.youtube-nocookie.com/embed/abcdefghijk',
  content: '<p data-at="0">Hello.</p><p data-at="75" data-clock="1:15">Twice a day.</p>',
}

const show = (k: Kept) =>
  render(
    <KeptView
      words={en}
      kept={k}
      lang="en"
      collections={[]}
      onBack={vi.fn()}
      onCollect={vi.fn()}
      onNote={vi.fn()}
      onForget={vi.fn()}
      onMark={vi.fn()}
      onMarkNote={vi.fn()}
      onUnmark={vi.fn()}
    />,
  )
const player = () => screen.getByTitle<HTMLIFrameElement>('How tides work')

it('plays a kept video, from the start or a paragraph, only once pressed', () => {
  const { container } = show(kept)
  expect(container.querySelector('iframe')).toBeNull()
  fireEvent.click(screen.getByRole('button', { name: en.playVideo }))
  expect(player().src).toMatch(/embed\/abcdefghijk\?.*start=0$/)
  fireEvent.click(screen.getByText('Twice a day.'))
  expect(player().src).toMatch(/start=75$/)
  expect(screen.getByText('Twice a day.').hasAttribute('data-now')).toBe(true)
  fireEvent.click(screen.getByRole('button', { name: en.closeVideo }))
  expect(container.querySelector('iframe')).toBeNull()
})

it('has the player of a video without its text, and none on another page', () => {
  show({ ...kept, linkOnly: true, content: undefined })
  expect(screen.getByRole('button', { name: en.playVideo })).toBeTruthy()
  cleanup()
  show({ ...kept, video: undefined })
  expect(screen.queryByRole('button', { name: en.playVideo })).toBeNull()
})
