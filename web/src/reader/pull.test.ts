import { describe, expect, it } from 'vitest'
import { PULL, pullFires, pullLockOf, pullOffset, pullStarts } from './pull'

const at = { touches: 1, x: 120, scrollTop: 0, busy: false, modal: false, selecting: false, owned: false }

describe('pull to refresh', () => {
  it('starts only with one finger, at the top, away from the edge, with nothing else going on', () => {
    expect(pullStarts(at)).toBe(true)
    expect(pullStarts({ ...at, touches: 2 })).toBe(false)
    expect(pullStarts({ ...at, scrollTop: 40 })).toBe(false)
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
