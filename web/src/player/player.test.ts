import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { createPlayer } from './player'

const episode = {
  id: 7,
  title: 'Seven',
  source: 'Pod',
  enclosureUrl: 'https://pod.test/7.mp3',
  enclosureType: 'audio/mpeg',
} as Item

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-12-23T12:00:00Z') })
})
afterEach(() => {
  vi.useRealTimers()
  localStorage.clear()
})

/** A player whose sound moves as the browser would move it: at sets the second it is at. */
function setup(half: Item[] = []) {
  const el = document.createElement('audio')
  let now = 0
  let ready = 0
  let ended = false
  Object.defineProperties(el, {
    currentTime: {
      get: () => now,
      set(n: number) {
        now = n
      },
    },
    readyState: { get: () => ready },
    duration: { get: () => 3600 },
    ended: { get: () => ended },
  })
  const fire = (name: string) => el.dispatchEvent(new Event(name))
  el.load = () => {}
  el.play = vi.fn(async () => {})
  el.pause = vi.fn(() => void fire('pause'))
  const server = {
    hear: vi.fn(async () => {}),
    place: vi.fn(async () => {}),
    half: vi.fn(async () => half),
    item: vi.fn(async () => episode),
  }
  const player = createPlayer(el, server)
  return {
    el,
    fire,
    server,
    player,
    now: () => player.shown().now,
    /** The sound is there and starts. */
    started: () => {
      ready = 4
      fire('loadedmetadata')
      fire('playing')
    },
    at: (second: number) => {
      now = second
      fire('timeupdate')
    },
    finish: () => {
      now = 3600
      ended = true
      fire('pause')
      fire('ended')
    },
  }
}

describe('the player', () => {
  it('goes on from where the person stopped, through the server', () => {
    const { player, el, started, now } = setup()
    player.play({ ...episode, position: 1880 })
    expect(el.getAttribute('src')).toBe('/api/v1/items/7/audio')
    expect(now()).toMatchObject({ state: 'loading', at: 1880 })
    started()
    expect(el.currentTime).toBe(1880)
    expect(now()).toMatchObject({ state: 'playing', at: 1880, length: 3600 })
  })

  it('tells where the person is now and then, on a pause and before leaving', () => {
    const { player, server, started, at } = setup()
    player.play(episode)
    started()
    at(5)
    expect(server.hear).not.toHaveBeenCalled()
    at(15.4)
    expect(server.hear).toHaveBeenLastCalledWith(7, { position: 15, duration: 3600 })
    at(20)
    player.pause()
    expect(server.hear).toHaveBeenLastCalledWith(7, { position: 20, duration: 3600 })
    at(23)
    player.tell()
    player.tell()
    expect(server.hear).toHaveBeenLastCalledWith(7, { position: 23, duration: 3600 })
    expect(server.hear).toHaveBeenCalledTimes(3)
  })

  it('tells nothing when nothing was played', () => {
    const { player, server, fire } = setup()
    player.play({ ...episode, position: 60 })
    fire('loadedmetadata')
    fire('seeked')
    player.close()
    expect(server.hear).not.toHaveBeenCalled()
  })

  it('is heard once it ends, only that is told, and the player goes', () => {
    const { player, server, started, finish, now } = setup()
    player.play(episode)
    started()
    finish()
    expect(server.hear.mock.calls).toEqual([[7, { position: 3600, finished: true }]])
    expect(now()).toBeNull()
  })

  it('keeps the place of the episode another one takes over from', () => {
    const { player, server, started, at, now } = setup()
    player.play(episode)
    started()
    at(9)
    player.play({ ...episode, id: 8 })
    expect(server.hear).toHaveBeenLastCalledWith(7, { position: 9, duration: 3600 })
    expect(now()?.item.id).toBe(8)
  })

  it('moves within the episode, also before its sound is there', () => {
    const { player, el, started, now } = setup()
    player.play({ ...episode, duration: 3600 })
    player.seek(-10)
    expect(now()?.at).toBe(0)
    player.seek(9999)
    expect(now()?.at).toBe(3600)
    player.seek(100)
    started()
    expect(el.currentTime).toBe(100)
    player.seek(130)
    expect(el.currentTime).toBe(130)
  })

  it('keeps the speed on the device', () => {
    const first = setup()
    first.player.setSpeed(1.5)
    const { player, el } = setup()
    expect(player.shown().speed).toBe(1.5)
    player.play(episode)
    expect(el.playbackRate).toBe(1.5)
  })

  it('goes to where the person read on in its text, still, and says it to the screens alone', () => {
    const { player, now, el, server, started } = setup()
    const heard = vi.fn()
    player.onHeard(heard)
    player.play({ ...episode, position: 60 })
    started()
    player.readTo(episode, 300, false)
    expect(now()?.at).toBe(60) // the sound decides while it plays
    player.pause()
    server.hear.mockClear()
    player.readTo(episode, 300, false)
    expect([now()?.at, el.currentTime]).toEqual([300, 300])
    expect(heard).toHaveBeenLastCalledWith(7, { position: 300 })
    player.tell()
    expect(server.hear).not.toHaveBeenCalled()
  })

  it('plays the sound made of an article from a place of it, and keeps the place', () => {
    const { player, el, fire, now, server, started } = setup()
    const marks = [
      { place: 0, at: 0 },
      { place: 100, at: 8.5 },
      { place: 300, at: 30 },
    ]
    const article = { id: 3, title: 'Bridge', spoken: { by: 'tts', voice: 'alba', seconds: 60, marks } } as Item
    player.say(article, 99)
    started()
    expect(el.src).toContain('/api/v1/items/3/audio')
    expect(now()).toMatchObject({ at: 8.5, length: 3600, place: 100, state: 'playing' })
    el.currentTime = 31
    fire('timeupdate')
    player.pause()
    expect(now()).toMatchObject({ place: 300, state: 'paused' })
    expect(server.place).toHaveBeenLastCalledWith(3, 300, false)
    expect(server.hear).not.toHaveBeenCalled()
    player.say(article, 0)
    expect(el.currentTime).toBe(0)
  })

  it('says when an episode cannot be played, and tries again', () => {
    const { player, fire, now } = setup()
    player.play(episode)
    fire('error')
    expect(now()?.state).toBe('failed')
    player.play(episode)
    expect(now()?.state).toBe('loading')
  })

  it('stays still when the browser wants a press first', async () => {
    const { player, el, now } = setup()
    el.play = async () => Promise.reject(new DOMException('no', 'NotAllowedError'))
    player.play(episode)
    await vi.waitFor(() => expect(now()?.state).toBe('paused'))
  })
})

describe('coming back', () => {
  const left = (id: number, listenedAt: string) => ({ ...episode, id, position: 60, listenedAt })

  it('brings back the last episode half heard, still', async () => {
    const { player, el, now } = setup([left(1, '2026-12-21T08:00:00Z'), left(2, '2026-12-22T08:00:00Z')])
    player.resume()
    await vi.waitFor(() => expect(now()).toMatchObject({ item: { id: 2 }, state: 'paused', at: 60 }))
    expect(el.play).not.toHaveBeenCalled()
  })

  it('leaves alone one of long ago', async () => {
    const { player, server, now } = setup([left(1, '2026-12-01T08:00:00Z')])
    player.resume()
    await server.half.mock.results[0].value
    expect(now()).toBeNull()
  })

  it('leaves alone what was closed here, until another device goes on', async () => {
    const closed = setup()
    closed.player.play(episode)
    closed.player.close()
    const same = setup([left(7, '2026-12-23T12:00:01Z')])
    same.player.resume()
    await same.server.half.mock.results[0].value
    expect(same.now()).toBeNull()
    const later = setup([left(7, '2026-12-23T12:30:00Z')])
    later.player.resume()
    await vi.waitFor(() => expect(later.now()?.item.id).toBe(7))
  })

  it('moves to where another device got, only while it is still', async () => {
    const { player, server, started, at, now } = setup()
    server.item.mockResolvedValue({ ...episode, position: 900 })
    player.play(episode)
    started()
    at(10)
    player.resume()
    expect(server.item).not.toHaveBeenCalled()
    player.pause()
    player.resume()
    await vi.waitFor(() => expect(now()?.at).toBe(900))
  })

  it('tells again what did not reach the server, rather than going back', async () => {
    const { player, server, started, at, now } = setup()
    player.play(episode)
    started()
    at(12)
    server.hear.mockRejectedValueOnce(new Error('offline'))
    player.pause()
    await Promise.resolve()
    await Promise.resolve()
    player.resume()
    expect(server.item).not.toHaveBeenCalled()
    expect(server.hear.mock.calls).toEqual([
      [7, { position: 12, duration: 3600 }],
      [7, { position: 12, duration: 3600 }],
    ])
    expect(now()?.at).toBe(12)
  })
})
