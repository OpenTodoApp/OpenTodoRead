// @vitest-environment jsdom
import { expect, test, vi } from 'vitest'
import type { Item } from '../api'
import type { Player } from './player'
import { createQueue } from './queue'
import { still } from './still'

const item = (id: number, over: Partial<Item> = {}) =>
  ({ id, title: `T${id}`, enclosureUrl: 'x', enclosureType: 'audio/mpeg', duration: 600, ...over }) as Item

function setup(ids: number[], over: Partial<Player> = {}) {
  let there = ids.map((id) => item(id))
  let end = (_: Item) => {}
  const player = still(null, { play: vi.fn(), say: vi.fn(), onOver: (fn) => ((end = fn), () => {}), ...over })
  const answer = () => Promise.resolve({ items: there })
  const server = {
    queue: vi.fn(answer),
    lineUp: vi.fn((want: number[], after?: number) => {
      const rest = there.filter((i) => !want.includes(i.id))
      const at = after === undefined ? rest.length : rest.findIndex((i) => i.id === after) + 1
      there = rest.toSpliced(at, 0, ...want.map((id) => item(id)))
      return answer()
    }),
    leaveQueue: vi.fn((id: number) => ((there = there.filter((i) => i.id !== id)), answer())),
    fillQueue: vi.fn(answer),
    clearQueue: vi.fn(() => ((there = []), answer())),
    item: vi.fn((id: number) => Promise.resolve({ item: item(id, { enclosureUrl: undefined, content: 'Words' }) })),
  }
  const queue = createQueue(player, server)
  return { queue, player, server, over: (id: number) => end(item(id)), ids: () => queue.shown().items.map((i) => i.id) }
}
const playing = (id: number) => still({ item: item(id), state: 'playing', at: 1, length: 600 }).shown

test('goes on with what comes after the one that ended, which leaves', async () => {
  const s = setup([1, 2, 3])
  await s.queue.load()
  s.over(2)
  expect(s.player.play).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ id: 3 })) // at once, not a moment later
  await vi.waitFor(() => expect(s.ids()).toEqual([1, 3]))
  s.over(3) // the last one: from the top
  expect(s.player.play).toHaveBeenLastCalledWith(expect.objectContaining({ id: 1 }))
})

test('goes on with the first when what ended was not in it, and stops when asked, once', async () => {
  const s = setup([1, 2])
  await s.queue.load()
  s.queue.setStops(true)
  s.over(9)
  expect(s.player.play).not.toHaveBeenCalled()
  s.over(9)
  expect(s.player.play).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ id: 1 }))
  expect(s.server.leaveQueue).not.toHaveBeenCalled()
})

test('plays next to what plays, and moves', async () => {
  const s = setup([1, 2, 3], { shown: playing(2) })
  await s.queue.load()
  s.queue.add([item(7)], true)
  expect(s.ids()).toEqual([1, 2, 7, 3])
  expect(s.server.lineUp).toHaveBeenLastCalledWith([7], 2)
  s.queue.move(3, 0)
  expect(s.ids()).toEqual([3, 1, 2, 7])
  expect(s.server.lineUp).toHaveBeenLastCalledWith([3], 0)
  s.queue.move(3, 2)
  await vi.waitFor(() => expect(s.server.lineUp).toHaveBeenLastCalledWith([3], 2))
  expect(s.ids()).toEqual([1, 2, 3, 7])
})

test('says an article once its text is here', async () => {
  const s = setup([])
  s.queue.play(item(5, { enclosureUrl: undefined }))
  await vi.waitFor(() => expect(s.player.say).toHaveBeenCalledWith(expect.objectContaining({ content: 'Words' }), 0))
})

test('goes back to what the server has when a change fails', async () => {
  const s = setup([1, 2])
  await s.queue.load()
  s.server.clearQueue.mockRejectedValueOnce(new Error('away'))
  s.queue.clear()
  expect(s.ids()).toEqual([])
  await vi.waitFor(() => expect(s.ids()).toEqual([1, 2]))
  expect(s.queue.shown().failed).toBe(1)
})
