import { describe, expect, it, vi } from 'vitest'
import { watchPull, PULL, pullFires, pullLockOf, pullOffset, pullStarts } from './pull'

const at = { touches: 1, x: 120, away: 0, busy: false, modal: false, selecting: false, owned: false }

describe('pull to refresh', () => {
  it('starts only with one finger, at the edge of the page, away from the edge, with nothing else going on', () => {
    expect(pullStarts(at)).toBe(true)
    expect(pullStarts({ ...at, touches: 2 })).toBe(false)
    expect(pullStarts({ ...at, away: 40 })).toBe(false)
    expect(pullStarts({ ...at, x: 4 })).toBe(false)
    expect(pullStarts({ ...at, busy: true })).toBe(false)
    expect(pullStarts({ ...at, modal: true })).toBe(false)
    expect(pullStarts({ ...at, selecting: true })).toBe(false)
    expect(pullStarts({ ...at, owned: true })).toBe(false)
  })

  it('gives a sideways move to the swipe and takes a move down', () => {
    expect(pullLockOf(14, 2)).toBe('leave')
    expect(pullLockOf(0, 6)).toBe(null)
    expect(pullLockOf(3, 30)).toBe('pull')
    expect(pullLockOf(9, 14)).toBe('leave')
  })

  it('follows the finger at half its travel, up to a limit, and refreshes past the threshold', () => {
    expect(pullOffset(-20)).toBe(0)
    expect(pullOffset(100)).toBe(50)
    expect(pullOffset(1000)).toBe(PULL.max)
    expect(pullFires(pullOffset(2 * PULL.threshold))).toBe(true)
    expect(pullFires(pullOffset(2 * PULL.threshold - 2))).toBe(false)
  })
})

describe('pull past the end', () => {
  it('goes on with a finger that moves up at the end of the page, and far enough', () => {
    const ends: boolean[] = []
    const onPull = vi.fn()
    const stop = watchPull(document.body, { busy: () => false, onPull, onEnd: (fire) => ends.push(fire) }, 'end')
    const touch = (type: string, y?: number) => {
      const touches = y === undefined ? [] : [{ identifier: 1, clientX: 200, clientY: y }]
      document.body.dispatchEvent(Object.assign(new Event(type, { bubbles: true, cancelable: true }), { touches }))
    }
    const drag = (to: number) => {
      touch('touchstart', 600)
      touch('touchmove', 600 + Math.sign(to - 600) * 20)
      touch('touchmove', to)
      touch('touchend')
    }
    drag(700)
    expect(ends).toEqual([])
    drag(540)
    drag(400)
    expect(ends).toEqual([false, true])
    expect(onPull).toHaveBeenLastCalledWith(PULL.max)
    stop()
  })
})
