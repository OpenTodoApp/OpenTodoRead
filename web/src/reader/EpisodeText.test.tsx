import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import type { Now, Player } from '../player/player'
import { still } from '../player/still'
import { PlayerContext } from '../player/usePlayer'
import { EpisodeText } from './EpisodeText'
import { WholeText } from './WholeText'

afterEach(() => {
  cleanup()
  window.getSelection()?.removeAllRanges()
})

const episode = {
  id: 7,
  title: 'Seven',
  enclosureUrl: 'https://pod.test/7.mp3',
  enclosureType: 'audio/mpeg',
  transcript: true,
  page: 'said',
} as Item
const html =
  '<p>Notes</p><hr><p data-at="0" data-clock="0:00">First words</p><p data-at="90" data-clock="1:30">Then <a href="#x">a link</a></p>'

const page = (player: Player | null, item = episode) => (
  <PlayerContext value={player}>
    <EpisodeText item={item} words={en} html={html} cite="" />
  </PlayerContext>
)
const at = (second: number): Now => ({ item: episode, state: 'playing', at: second, length: 3000 })
const now = () => document.querySelector('[data-now]')?.textContent

describe('what is said in an episode', () => {
  it('plays from the paragraph that is pressed', () => {
    const play = vi.fn()
    render(page(still(null, { play })))
    fireEvent.click(screen.getByText('Then'))
    expect(play).toHaveBeenCalledWith(episode, 90)
  })

  it('does not play from the notes, a link, or a press that selects words or ends a selection', () => {
    const play = vi.fn()
    render(page(still(null, { play })))
    fireEvent.click(screen.getByText('Notes'))
    fireEvent.click(screen.getByText('a link'))
    const words = screen.getByText('First words')
    window.getSelection()!.selectAllChildren(words)
    fireEvent.click(words)
    fireEvent.pointerDown(words)
    window.getSelection()!.removeAllRanges()
    fireEvent.click(words)
    expect(play).not.toHaveBeenCalled()
  })

  it('follows the sound, and no other episode’s', () => {
    const { rerender } = render(page(still(at(89))))
    expect(now()).toBe('First words')
    rerender(page(still(at(90))))
    expect(now()).toBe('Then a link')
    rerender(page(still({ ...at(90), item: { ...episode, id: 8 } })))
    expect(now()).toBeUndefined()
  })

  it('brings the next paragraph into view only when the person was at the one before', () => {
    const scroll = vi.fn()
    Element.prototype.scrollIntoView = scroll
    const place = vi.spyOn(Element.prototype, 'getBoundingClientRect')
    const box = (top: number) => ({ top, bottom: top + 100 }) as DOMRect
    const tops = (first: number, then: number) =>
      place.mockImplementation(function (this: Element) {
        return box(this.textContent === 'First words' ? first : then)
      })
    const { rerender } = render(page(still(at(1))))
    tops(-900, 700)
    rerender(page(still(at(91))))
    expect(scroll).not.toHaveBeenCalled()
    rerender(page(still(at(1))))
    tops(500, window.innerHeight)
    rerender(page(still(at(92))))
    expect(scroll).toHaveBeenCalledTimes(1)
    place.mockRestore()
  })

  it('goes to the paragraph being said when the person presses play, wherever they were', () => {
    const scroll = vi.fn()
    Element.prototype.scrollIntoView = scroll
    const place = vi
      .spyOn(Element.prototype, 'getBoundingClientRect')
      .mockReturnValue({ top: 5000, bottom: 5100 } as DOMRect)
    const { rerender } = render(page(still({ ...at(91), state: 'paused' })))
    rerender(page(still(at(91))))
    expect(scroll).toHaveBeenCalledTimes(1)
    rerender(page(still({ ...at(91), state: 'loading' }))) // the network is slow, nobody pressed anything
    rerender(page(still(at(92))))
    expect(scroll).toHaveBeenCalledTimes(1)
    place.mockRestore()
  })

  it('is only text where nothing plays, as on the demo', () => {
    render(page(null))
    fireEvent.click(screen.getByText('First words'))
    expect(now()).toBeUndefined()
  })
})

describe('the end of an episode’s text', () => {
  it('says where it is from, and goes back to the notes', () => {
    const onFeed = vi.fn()
    render(<WholeText words={en} item={episode} onPage={() => {}} onFeed={onFeed} />)
    expect(screen.getByRole('status').textContent).toBe('From the podcast’s transcript')
    fireEvent.click(screen.getByRole('button', { name: 'Show only the notes' }))
    expect(onFeed).toHaveBeenCalled()
  })

  it('says when the text has no times', () => {
    render(<WholeText words={en} item={{ ...episode, content: '<p>One.</p>' }} onPage={() => {}} onFeed={() => {}} />)
    expect(screen.getByRole('status').textContent).toBe(`From the podcast’s transcript. ${en.saidNoTimes}`)
  })
})

describe('an article being said', () => {
  const article = { id: 3, title: 'Bridge', content: '<p>One is old.</p><p>Two is new.</p>' } as Item
  const text = (player: Player) => (
    <PlayerContext value={player}>
      <EpisodeText item={article} words={en} html={article.content!} cite="" />
    </PlayerContext>
  )
  const said = (over: Partial<Now> = {}): Now => ({
    item: article,
    state: 'playing',
    at: 3,
    length: 9,
    place: 12,
    ...over,
  })

  it('marks the paragraph being said, and goes on from one that is pressed', () => {
    const say = vi.fn()
    render(text(still(said(), { say })))
    expect(now()).toBe('Two is new.')
    fireEvent.click(screen.getByText('One is old.'))
    expect(say).toHaveBeenCalledWith(article, 0)
  })

  it('plays nothing when a paragraph is pressed while it is still, or when nothing is said', () => {
    const say = vi.fn()
    const { rerender } = render(text(still(said({ state: 'paused' }), { say })))
    fireEvent.click(screen.getByText('One is old.'))
    rerender(text(still(null, { say })))
    fireEvent.click(screen.getByText('One is old.'))
    expect(say).not.toHaveBeenCalled()
  })

  it('marks nothing in another text of the article', () => {
    render(text(still(said({ item: { ...article, content: '<p>Short.</p>' } }))))
    expect(now()).toBeUndefined()
  })
})
