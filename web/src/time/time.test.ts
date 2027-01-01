// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from 'vitest'
import type { Item, Piece } from '../api'
import type { Now, Player } from '../player/player'
import { createQueue } from '../player/queue'
import { still } from '../player/still'
import { another } from './choose'
import { createSitting } from './sitting'

const piece = (id: number, minutes: number, over: Partial<Piece> = {}, item: Partial<Item> = {}): Piece => ({
  item: {
    id,
    title: `T${id}`,
    sourceId: `s${id}`,
    ...(over.as === 'listen' && { enclosureUrl: 'x', enclosureType: 'audio/mpeg', duration: 3600 }),
    ...item,
  } as Item,
  as: 'read',
  minutes,
  why: 'new',
  ...over,
})
const heard = (id: number, minutes: number, over: Partial<Piece> = {}, item: Partial<Item> = {}) =>
  piece(id, minutes, { as: 'listen', long: true, ...over }, item)

beforeEach(() => localStorage.clear())

const ids = (to?: { pieces: Piece[] }) => to?.pieces.map((p) => p.item.id)

test('another takes the place of a piece and fills its time, the others stay', () => {
  const pieces = [piece(1, 8), piece(2, 5), heard(3, 10)]
  const others = [piece(4, 2), heard(5, 8), piece(6, 9), piece(7, 30)]
  const to = another(pieces, others, 0, 25)!
  expect(ids(to)).toEqual([6, 2, 3]) // not the crumb, nor what is heard, nor what is too long
  expect(to.others.map((p) => p.item.id)).toEqual([4, 5, 7, 1])
  expect(ids(another(pieces, others.slice(0, 1), 0, 25))).toEqual([4, 2, 3])
  expect(another(pieces, others.slice(1, 2), 0, 25)).toBeUndefined()
})

test('another never brings a second new one from a source, and may be a part of something long', () => {
  const pieces = [heard(1, 12), heard(2, 8, {}, { sourceId: 'same' })]
  const others = [heard(3, 10, {}, { sourceId: 'same' }), heard(4, 50)]
  const to = another(pieces, others, 0, 20)!
  expect(to.pieces.map((p) => [p.item.id, p.minutes, p.of])).toEqual([
    [2, 8, undefined], // what is whole is heard first
    [4, 12, 50],
  ])
  // Given back, the part is whole again.
  const back = another(to.pieces, to.others, 1, 20)!
  expect(back.others.find((p) => p.item.id === 4)).toMatchObject({ minutes: 50, of: undefined })
})

function setup(over: Partial<Player> = {}) {
  let now: Now | null = null
  let tell = () => {}
  let end = (_: Item) => {}
  const player = still(null, {
    shown: () => ({ now, speed: 1, plays: { episodes: true, articles: true } }),
    watch: (fn) => ((tell = fn), () => {}),
    onOver: (fn) => ((end = fn), () => {}),
    play: vi.fn((item: Item, at = 0) => void (now = { item, state: 'playing', at, length: item.duration ?? 0 })),
    say: vi.fn(),
    pause: vi.fn(() => void (now = now && { ...now, state: 'paused' })),
    close: vi.fn(() => void (now = null)),
    ...over,
  })
  const text = vi.fn((id: number) => Promise.resolve({ item: { id, content: 'Words', place: 7 } as Item }))
  const sitting = createSitting(player, { item: text })
  const at = (second: number) => {
    now = { ...now!, at: second }
    tell()
  }
  return { player, sitting, at, over: (item: Item) => end(item), text }
}

test('goes from reading to hearing, and ends where its time does', () => {
  const s = setup()
  s.sitting.begin([piece(1, 5), heard(2, 20, { of: 50 }, { position: 600 })])
  expect(s.player.play).not.toHaveBeenCalled()
  s.sitting.read(1, 0.4)
  s.sitting.read(9, 0.9) // another article says nothing of it
  s.sitting.read(1, 0.2) // going back takes nothing away
  expect(s.sitting.shown()!.done).toEqual([0.4, 0])
  s.sitting.next(true)
  expect(s.player.play).toHaveBeenCalledWith(expect.objectContaining({ id: 2 }), 600)
  s.at(1200)
  expect(s.sitting.shown()).toMatchObject({ at: 1, done: [1, 0.5] })
  s.at(1800)
  expect(s.sitting.shown()).toMatchObject({ at: 2, done: [1, 1] })
  expect(s.player.close).toHaveBeenCalledOnce()
  // Put on again, it goes on past there.
  s.player.play(heard(2, 30).item, 1800)
  s.at(1810)
  expect(s.player.close).toHaveBeenCalledOnce()
})

test('what is heard goes on by itself before the queue, and after the last one nothing does', async () => {
  const s = setup()
  const [a, b, lined] = [heard(1, 10), heard(2, 10), heard(3, 10)]
  const answer = () => Promise.resolve({ items: [lined.item] })
  const queue = createQueue(
    s.player,
    { queue: answer, lineUp: answer, leaveQueue: answer, fillQueue: answer, clearQueue: answer, item: s.text },
    s.sitting.over,
  )
  await queue.load()
  s.sitting.begin([a, b])
  s.over(a.item)
  expect(s.player.play).toHaveBeenLastCalledWith(expect.objectContaining({ id: 2 }), 0)
  s.over(b.item)
  expect(s.player.play).toHaveBeenCalledTimes(2)
  expect(s.sitting.shown()).toMatchObject({ at: 2, done: [1, 1] })
  // What is of nothing here goes on with the queue.
  s.over(heard(9, 3).item)
  expect(s.player.play).toHaveBeenLastCalledWith(expect.objectContaining({ id: 3 }))
})

test('an article to hear has its text at hand before its turn', async () => {
  const s = setup()
  const first = heard(1, 10)
  s.sitting.begin([first, piece(2, 4, { as: 'listen' }, { enclosureUrl: undefined })])
  expect(s.text).toHaveBeenCalledExactlyOnceWith(2)
  await Promise.resolve()
  s.sitting.over(first.item, false)
  expect(s.player.say).toHaveBeenCalledWith(expect.objectContaining({ content: 'Words' }), 7)
})

test('left, it is there again on this device, until the next day', () => {
  vi.useFakeTimers({ now: new Date(2027, 0, 1, 20) })
  const s = setup()
  s.sitting.begin([piece(1, 5), heard(2, 30)])
  s.sitting.next(true)
  s.at(1800)
  const again = setup()
  expect(again.sitting.shown()).toMatchObject({ at: 1, done: [1, 0.5] })
  again.sitting.go(1)
  expect(again.player.play).toHaveBeenCalledWith(expect.objectContaining({ id: 2 }), 1800)
  vi.setSystemTime(new Date(2027, 0, 2, 8))
  expect(again.sitting.shown()).toBeNull()
  expect(setup().sitting.shown()).toBeNull()
  vi.useRealTimers()
})
