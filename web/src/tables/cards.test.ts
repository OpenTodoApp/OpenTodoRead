import { expect, it } from 'vitest'
import type { Table, TableChange } from '../api'
import {
  changed,
  cited,
  fitted,
  free,
  groupsOf,
  hits,
  inserted,
  inverse,
  joined,
  lineOf,
  toward,
  zoomed,
} from './cards'
import { emptyTable, sampleTable } from './sample'

/** What the table holds, whatever the order of its links. */
const held = (t: Table) => ({
  name: t.name,
  page: t.page,
  cards: t.cards.filter((c) => !c.off).map(({ off: _, ...c }) => c),
  links: t.links.map((l) => `${l.from} ${l.to} ${l.says ?? ''}`).toSorted(),
})

const changes: TableChange[] = [
  { name: 'Altro' },
  { page: [{ words: 'Da capo' }] },
  { cards: [{ id: 'nota', x: 5, words: 'Dopo', hue: '' }] },
  {
    cards: [{ id: 'nuova', kind: 'note', x: 1, y: 2, words: 'Nuova', off: false }],
    links: [{ from: 'nota', to: 'nuova' }],
  },
  { cards: [{ id: 'tetto', off: true }] },
  { links: [{ from: 'tetto', to: 'nota', says: 'ma' }] },
  { unlink: [{ from: 'tetto', to: 'nota' }] },
]

it('takes every change back', () => {
  for (const c of changes) {
    const after = changed(sampleTable, c)
    expect(held(after)).not.toEqual(held(sampleTable))
    const back = held(changed(after, inverse(sampleTable, c)))
    // What was made is off, and the link to it is gone with it.
    expect(back).toEqual(held(sampleTable))
  }
})

it('joins two changes into one that does the same', () => {
  for (const a of changes)
    for (const b of changes)
      expect(held(changed(sampleTable, joined(a, b)))).toEqual(held(changed(changed(sampleTable, a), b)))
})

it('reads by groups, and what was put there since at the end', () => {
  const t = changed(sampleTable, {
    cards: [
      { id: 'nuova', kind: 'note' },
      { id: 'comune', off: true },
    ],
  })
  const ids = groupsOf(t).map((g) => g.map((c) => c.id))
  expect(ids[0]).toEqual(['titolo'])
  expect(ids.at(-1)).toEqual(['nuova'])
  expect(groupsOf(emptyTable)).toEqual([])
})

it('finds a free place, and none too far', () => {
  const boxes = [
    { x: 0, y: 0, w: 248, h: 100 },
    { x: 0, y: 120, w: 248, h: 100 },
  ]
  const size = { w: 232, h: 80 }
  const at = free(boxes, { x: 10, y: 10 }, size)
  expect(boxes.some((b) => hits(b, { ...at, ...size }))).toBe(false)
  expect(Math.hypot(at.x, at.y)).toBeLessThan(600)
  expect(free([], { x: 3, y: 4 }, size)).toEqual({ x: 3, y: 4 })
})

it('shows all there is, never larger than it is, and zooms around a point', () => {
  expect(fitted(undefined, { w: 800, h: 600 })).toEqual({ x: -400, y: -300, zoom: 1 })
  expect(fitted({ x: 0, y: 0, w: 100, h: 100 }, { w: 800, h: 600 }).zoom).toBe(1)
  const far = fitted({ x: 0, y: 0, w: 4000, h: 1000 }, { w: 800, h: 600 })
  expect(far.zoom).toBeLessThan(0.2)
  const look = { x: 10, y: 20, zoom: 1 }
  const near = zoomed(look, 1.5, { x: 100, y: 50 })
  expect(near.x + 100 / near.zoom).toBeCloseTo(110)
  expect(near.y + 50 / near.zoom).toBeCloseTo(70)
  expect(zoomed(look, 100, { x: 0, y: 0 }).zoom).toBe(2)
})

it('draws a line between the sides that face each other, and goes to the next card with the arrows', () => {
  const a = { x: 0, y: 0, w: 100, h: 40 }
  const right = { x: 300, y: 0, w: 100, h: 40 }
  const under = { x: 0, y: 200, w: 100, h: 40 }
  expect(lineOf(a, right).path).toMatch(/^M100 20C.* 300 20$/)
  expect(lineOf(a, under).path).toMatch(/^M50 40C.* 50 200$/)
  const boxes = new Map(Object.entries({ a, right, under }))
  expect(toward(boxes, 'a', 'ArrowRight')).toBe('right')
  expect(toward(boxes, 'a', 'ArrowDown')).toBe('under')
  expect(toward(boxes, 'a', 'ArrowLeft')).toBeUndefined()
})

it('puts cards in the text where the person is writing', () => {
  const of = (id: string) => sampleTable.cards.filter((c) => c.id === id)
  const page = [{ words: 'Prima dopo' }]
  expect(inserted(page, of('tetto'), { block: 0, caret: 5 })).toEqual([
    { words: 'Prima' },
    { card: 'tetto' },
    { words: 'dopo' },
  ])
  expect(inserted(page, of('tetto'))).toEqual([...page, { card: 'tetto' }])
  expect(inserted([], of('titolo'))).toEqual([{ words: '## Da dove cominciare' }])
  expect(inserted([{ card: 'tetto' }], of('tetto'))).toEqual([{ card: 'tetto' }])
})

it('numbers the sources of the text, one number for each article', () => {
  const t = { ...sampleTable, page: [{ card: 'server-q' }, { card: 'tetto' }, { card: 'server-q' }, { card: 'nota' }] }
  const { numbers, sources } = cited(t)
  expect([...numbers]).toEqual([
    ['server-q', 1],
    ['tetto', 2],
  ])
  expect(sources).toHaveLength(2)
})
