import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import type { Player } from '../player/player'
import { PlayerBar } from '../player/PlayerBar'
import { still } from '../player/still'
import { PlayerContext } from '../player/usePlayer'
import { Episode } from './Episode'
import { clock, isEpisode, minutesOf } from './episodes'

afterEach(cleanup)

const episode = {
  id: 7,
  title: 'Seven',
  source: 'Pod',
  enclosureUrl: 'https://pod.test/7.mp3',
  enclosureType: 'audio/mpeg',
  position: 1880,
  duration: 3250,
} as Item

const page = (player: Player | null, item = episode) =>
  render(
    <PlayerContext value={player}>
      <Episode words={en} item={item} />
    </PlayerContext>,
  )

describe('the page of an episode', () => {
  it('shows where the person stopped, and plays from there or from where they press', () => {
    const play = vi.fn()
    page(still(null, { play }))
    expect(screen.getByText('31:20')).toBeTruthy()
    expect(screen.getByText('−22:50')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Listen' }))
    expect(play).toHaveBeenLastCalledWith(episode)
    fireEvent.click(screen.getByRole('button', { name: 'Ahead 30 seconds' }))
    expect(play).toHaveBeenLastCalledWith(episode, 1910)
  })

  it('moves the player when the episode is in it', () => {
    const [seek, pause] = [vi.fn(), vi.fn()]
    page(still({ item: episode, state: 'playing', at: 100, length: 3250 }, { seek, pause }))
    fireEvent.click(screen.getByRole('button', { name: 'Back 15 seconds' }))
    expect(seek).toHaveBeenLastCalledWith(85)
    fireEvent.change(screen.getByRole('slider'), { target: { value: '600' } })
    expect(seek).toHaveBeenLastCalledWith(600)
    fireEvent.click(screen.getByRole('button', { name: 'Pause' }))
    expect(pause).toHaveBeenCalled()
  })

  it('says when it cannot be played', () => {
    page(still({ item: episode, state: 'failed', at: 0, length: 0 }))
    expect(screen.getByRole('alert').textContent).toBe('This episode cannot be played now.')
  })

  it('is not there without sound, nor on the demo', () => {
    page(still(null), { ...episode, enclosureUrl: undefined })
    page(null)
    expect(screen.queryByRole('button')).toBeNull()
  })
})

describe('the bar of the player', () => {
  it('opens its episode, and closes', () => {
    const [onOpen, close] = [vi.fn(), vi.fn()]
    const player = still(null, { close })
    render(
      <PlayerBar
        words={en}
        player={player}
        now={{ item: episode, state: 'playing', at: 100, length: 3250 }}
        speed={1}
        onOpen={onOpen}
      />,
    )
    fireEvent.click(screen.getAllByRole('button', { name: /Seven/ })[0])
    expect(onOpen).toHaveBeenCalledWith(episode)
    fireEvent.click(screen.getByRole('button', { name: 'Close the player' }))
    expect(close).toHaveBeenCalled()
  })
})

describe('what a player writes', () => {
  it('writes seconds as a clock', () => {
    expect([0, 59.9, 1880, 3723].map(clock)).toEqual(['0:00', '0:59', '31:20', '1:02:03'])
  })
  it('knows an episode from a picture', () => {
    expect(isEpisode(episode)).toBe(true)
    expect(isEpisode({ ...episode, enclosureType: 'image/png' })).toBe(false)
    expect(isEpisode({ ...episode, enclosureUrl: undefined })).toBe(false)
  })
  it('counts what is left to hear, not the words of its notes', () => {
    expect(minutesOf({ ...episode, minutes: 1 })).toBe(23)
    expect(minutesOf({ ...episode, duration: undefined, minutes: 1 })).toBeUndefined()
    expect(minutesOf({ ...episode, enclosureUrl: undefined, minutes: 4 })).toBe(4)
  })
})
