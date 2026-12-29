import { describe, expect, it } from 'vitest'
import type { Item } from '../api'
import { small } from './Cover'
import { shownOf } from './usePodcasts'

const episode = (id: number, over: Partial<Item> = {}) =>
  ({ id, read: false, published: `2026-12-${10 + id}T08:00:00Z`, ...over }) as Item
const ids = (items: Item[]) => items.map((i) => i.id)
const area = (half: Item[], fresh: Item[], later: Item[] = []) => shownOf({ half, fresh: { items: fresh }, later })

describe('the first page of the podcasts', () => {
  it('opens on the one heard last, or on the newest', () => {
    const at = area([episode(1, { position: 60 }), episode(2, { position: 9 })], [episode(5), episode(4)])
    expect([at.front?.id, ids(at.started), ids(at.fresh)]).toEqual([1, [2], [5, 4]])
    const none = area([], [episode(5), episode(4)])
    expect([none.front?.id, ids(none.fresh)]).toEqual([5, [4]])
    expect(area([], []).front).toBeUndefined()
    // The one already in the player comes first: there are never two to go on with.
    const both = [episode(1, { position: 60 }), episode(2, { position: 9 })]
    const mine = shownOf({ half: both, fresh: { items: [] }, later: [] }, 2)
    expect([mine.front?.id, ids(mine.started)]).toEqual([2, [1]])
  })

  it('moves what is decided at once, and lets go of what is heard', () => {
    const at = area(
      [episode(1), episode(7, { position: 60, read: true, state: 'read' })], // started over, and heard
      [
        episode(6, { later: 'someday', state: 'later' }),
        episode(5, { read: true, state: 'read' }),
        episode(4, { read: true, state: 'skipped' }),
        episode(3, { position: 5 }),
      ],
      [episode(2, { later: undefined, state: 'new' })], // brought back
    )
    expect([at.front?.id, ids(at.fresh), ids(at.later)]).toEqual([3, [2, 1], [6]])
  })
})

it('asks for the small copy of the covers this server gives', () => {
  expect(small('/api/v1/image?u=x&s=y')).toBe('/api/v1/image?u=x&s=y&w=640')
  expect(small('/covers/a.svg')).toBe('/covers/a.svg')
})
