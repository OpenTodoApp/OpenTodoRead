import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import { Episode } from './Episode'
import { clock, isEpisode } from './episodes'

afterEach(cleanup)

const episode = { id: 7, enclosureUrl: 'https://pod.test/7.mp3', enclosureType: 'audio/mpeg' } as Item

/** The player as the browser moves it: at sets the second it is at and tells it so. */
function player(item: Item) {
  const onHeard = vi.fn()
  const view = render(<Episode words={en} item={item} onHeard={onHeard} />)
  const el = screen.getByLabelText<HTMLAudioElement>('Listen')
  let now = 0
  let ended = false
  Object.defineProperties(el, {
    currentTime: {
      get: () => now,
      set(n: number) {
        now = n
      },
    },
    duration: { get: () => 3600 },
    ended: { get: () => ended },
  })
  return {
    ...view,
    el,
    onHeard,
    at: (second: number) => {
      now = second
      fireEvent.timeUpdate(el)
    },
    end: () => {
      now = 3600
      ended = true
      fireEvent.pause(el)
      fireEvent.ended(el)
    },
  }
}

describe('an episode', () => {
  it('goes on from where the person stopped, through the server', () => {
    const { el } = player({ ...episode, position: 1880 })
    expect(el.getAttribute('src')).toBe('/api/v1/items/7/audio')
    expect(screen.getByText('Goes on from 31:20')).toBeTruthy()
    fireEvent.loadedMetadata(el)
    expect(el.currentTime).toBe(1880)
    fireEvent.playing(el)
    expect(screen.queryByText('Goes on from 31:20')).toBeNull()
  })

  it('says where the person is now and then, on a pause and on leaving', () => {
    const { el, at, onHeard, unmount } = player(episode)
    fireEvent.playing(el)
    at(5)
    expect(onHeard).not.toHaveBeenCalled()
    at(15.4)
    expect(onHeard).toHaveBeenLastCalledWith(7, { position: 15, duration: 3600 })
    at(20)
    fireEvent.pause(el)
    expect(onHeard).toHaveBeenLastCalledWith(7, { position: 20, duration: 3600 })
    at(23)
    fireEvent(window, new Event('pagehide'))
    expect(onHeard).toHaveBeenLastCalledWith(7, { position: 23, duration: 3600 })
    at(25)
    unmount()
    expect(onHeard).toHaveBeenLastCalledWith(7, { position: 25, duration: 3600 })
    expect(onHeard).toHaveBeenCalledTimes(4)
  })

  it('says nothing when nothing was played', () => {
    const { el, onHeard, unmount } = player({ ...episode, position: 60 })
    fireEvent.loadedMetadata(el)
    fireEvent.seeked(el)
    unmount()
    expect(onHeard).not.toHaveBeenCalled()
  })

  it('is heard once it ends, and only that is said', () => {
    const { el, end, onHeard, unmount } = player(episode)
    fireEvent.playing(el)
    end()
    unmount()
    expect(onHeard.mock.calls).toEqual([[7, { position: 3600, finished: true }]])
  })

  it('says when it cannot be played', () => {
    const { el } = player(episode)
    act(() => void fireEvent.error(el))
    expect(screen.getByRole('alert').textContent).toBe('This episode cannot be played now.')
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
})
