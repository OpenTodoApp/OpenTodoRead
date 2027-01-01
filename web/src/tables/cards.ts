import type { CardChange, NoteHue, Table, TableBlock, TableCard, TableChange, TableLink } from '../api'

/** The widths of the cards, as the server has them too (internal/tabletop). */
export const WIDE = { article: 248, quote: 272, note: 232, heading: 560 } as const
export const HUES: NoteHue[] = ['yellow', 'green', 'blue', 'pink', 'violet']

export type Point = { x: number; y: number }
export type Box = Point & { w: number; h: number }
/** How much of a table is in view: the point at the corner of the window, and how large it is drawn. */
export type Look = Point & { zoom: number }

export const LEAST = 0.15
export const MOST = 2
/** Below this the words of the cards are too small to read, and only their titles are drawn, larger. */
export const FAR = 0.5
/** How large a phone draws a table that it cannot show whole. */
export const NEAR = 0.62

export const own = (c: TableCard) => c.kind === 'note' || c.kind === 'heading'
export const nameOf = (c: TableCard) => (own(c) ? c.words : c.kind === 'quote' ? c.words : (c.title ?? ''))
/** All a card shows, in the order it shows it, for who hears it. */
export const heard = (c: TableCard) =>
  (own(c) ? [c.words] : c.kind === 'quote' ? [c.words, c.note, c.title] : [c.source, c.title]).filter(Boolean).join(' ')
/** Enough of a name to tell which card it is. */
export const short = (name: string) => (name.length > 44 ? `${name.slice(0, 42).trimEnd()}…` : name)
export const onTable = (t: Table) => t.cards.filter((c) => !c.off)

/** A name for a new card, also where the page is not served over HTTPS. */
export function newID(): string {
  return [...crypto.getRandomValues(new Uint8Array(10))].map((b) => b.toString(36).padStart(2, '0')).join('')
}

const samePair = (a: TableLink, b: TableLink) =>
  (a.from === b.from && a.to === b.to) || (a.from === b.to && a.to === b.from)
export const linkOf = (links: TableLink[], a: string, b: string) => links.find((l) => samePair(l, { from: a, to: b }))

/** A table with a change made, as the server makes it. */
export function changed(t: Table, c: TableChange): Table {
  const cards = new Map(t.cards.map((x) => [x.id, x]))
  for (const { hue, ...to } of c.cards ?? []) {
    const was = cards.get(to.id) ?? { id: to.id, kind: 'note' as const, x: 0, y: 0, z: 0, words: '' }
    cards.set(to.id, { ...was, ...to, ...(hue !== undefined && { hue: hue || undefined }) })
  }
  let links = t.links
  for (const l of c.unlink ?? []) links = links.filter((x) => !samePair(x, l))
  for (const l of c.links ?? [])
    links = linkOf(links, l.from, l.to)
      ? links.map((x) => (samePair(x, l) ? { ...x, says: l.says } : x))
      : [...links, l]
  return { ...t, name: c.name ?? t.name, page: c.page ?? t.page, cards: [...cards.values()], links }
}

/** The change that takes another back. A card that was not there is taken off. */
export function inverse(t: Table, c: TableChange): TableChange {
  const back: TableChange = {}
  if (c.name !== undefined) back.name = t.name
  if (c.page) back.page = t.page
  if (c.cards)
    back.cards = c.cards.map((to): CardChange => {
      const was = t.cards.find((x) => x.id === to.id)
      if (!was) return { id: to.id, off: true }
      const one: CardChange = { id: to.id }
      if (to.kind) one.kind = was.kind
      if (to.x !== undefined) one.x = was.x
      if (to.y !== undefined) one.y = was.y
      if (to.z !== undefined) one.z = was.z
      if (to.words !== undefined) one.words = was.words
      if (to.hue !== undefined) one.hue = was.hue ?? ''
      if (to.off !== undefined) one.off = !!was.off
      return one
    })
  const links: TableLink[] = []
  const unlink: TableLink[] = []
  for (const l of [...(c.links ?? []), ...(c.unlink ?? [])]) {
    const was = linkOf(t.links, l.from, l.to)
    if (was) links.push(was)
    else if (c.links?.includes(l)) unlink.push(l)
  }
  if (links.length) back.links = links
  if (unlink.length) back.unlink = unlink
  return back
}

/** Two changes as one, the second after the first. */
export function joined(a: TableChange, b: TableChange): TableChange {
  const cards = new Map(a.cards?.map((c) => [c.id, c]))
  for (const c of b.cards ?? []) cards.set(c.id, { ...cards.get(c.id), ...c })
  const without = (list: TableLink[] = [], others: TableLink[] = []) =>
    list.filter((l) => !others.some((o) => samePair(l, o)))
  const links = [...without(a.links, [...(b.links ?? []), ...(b.unlink ?? [])]), ...(b.links ?? [])]
  const unlink = [...without(a.unlink, b.unlink), ...(b.unlink ?? [])]
  return {
    ...a,
    ...b,
    ...(cards.size && { cards: [...cards.values()] }),
    ...(a.links || b.links ? { links } : {}),
    ...(a.unlink || b.unlink ? { unlink } : {}),
  }
}

/** The groups to read a table by, one under the other: the server's, then what was put there since. */
export function groupsOf(t: Table): TableCard[][] {
  const left = new Map(onTable(t).map((c) => [c.id, c]))
  const groups = t.groups.map((g) =>
    g.flatMap((id) => {
      const c = left.get(id)
      left.delete(id)
      return c ? [c] : []
    }),
  )
  return [...groups, ...[...left.values()].map((c) => [c])].filter((g) => g.length)
}

export function around(boxes: Box[]): Box | undefined {
  if (!boxes.length) return
  const x = Math.min(...boxes.map((b) => b.x))
  const y = Math.min(...boxes.map((b) => b.y))
  return {
    x,
    y,
    w: Math.max(...boxes.map((b) => b.x + b.w)) - x,
    h: Math.max(...boxes.map((b) => b.y + b.h)) - y,
  }
}

export const hits = (a: Box, b: Box) => a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h

/** A free place for a card, as near as there is to a point: below it, then beside. */
export function free(boxes: Box[], at: Point, size: { w: number; h: number }): Point {
  const tries = [0, 1, -1, 2, -2, 3, -3].flatMap((col) =>
    Array.from({ length: 12 }, (_, row) => ({
      x: at.x + col * 150,
      y: at.y + row * 48,
      far: Math.abs(col) * 150 + row * 48,
    })),
  )
  tries.sort((a, b) => a.far - b.far)
  const place = tries.find(
    (p) => !boxes.some((b) => hits(b, { x: p.x - 16, y: p.y - 16, w: size.w + 32, h: size.h + 32 })),
  )
  if (place) return { x: place.x, y: place.y }
  return { x: at.x, y: Math.max(at.y, ...boxes.map((b) => b.y + b.h + 32)) }
}

/** How to see a part of the table whole in a window, never larger than it is. */
export function fitted(part: Box | undefined, size: { w: number; h: number }, margin = 56): Look {
  if (!part) return { x: -size.w / 2, y: -size.h / 2, zoom: 1 }
  const room = { w: Math.max(80, size.w - margin * 2), h: Math.max(80, size.h - margin * 2) }
  const zoom = Math.max(LEAST, Math.min(1, room.w / part.w, room.h / part.h))
  return { zoom, x: part.x + part.w / 2 - size.w / zoom / 2, y: part.y + part.h / 2 - size.h / zoom / 2 }
}

/** Larger or smaller around a point of the window, which stays where it is. */
export function zoomed(look: Look, times: number, at: Point): Look {
  const zoom = Math.min(MOST, Math.max(LEAST, look.zoom * times))
  return { zoom, x: look.x + at.x / look.zoom - at.x / zoom, y: look.y + at.y / look.zoom - at.y / zoom }
}

/** The line between two cards: from the sides that face each other, leaving and arriving straight. */
export function lineOf(a: Box, b: Box): { path: string; middle: Point; tip: Point; turn: number } {
  const beside = Math.max(b.x - (a.x + a.w), a.x - (b.x + b.w))
  const over = Math.max(b.y - (a.y + a.h), a.y - (b.y + b.h))
  const flat = beside >= over
  const end = (from: Box, to: Box): Point =>
    flat
      ? { x: from.x + from.w / 2 < to.x + to.w / 2 ? from.x + from.w : from.x, y: from.y + from.h / 2 }
      : { x: from.x + from.w / 2, y: from.y + from.h / 2 < to.y + to.h / 2 ? from.y + from.h : from.y }
  const p = end(a, b)
  const q = end(b, a)
  const m = { x: (p.x + q.x) / 2, y: (p.y + q.y) / 2 }
  const path = flat
    ? `M${p.x} ${p.y}C${m.x} ${p.y} ${m.x} ${q.y} ${q.x} ${q.y}`
    : `M${p.x} ${p.y}C${p.x} ${m.y} ${q.x} ${m.y} ${q.x} ${q.y}`
  const turn = flat ? (q.x > p.x ? 0 : 180) : q.y > p.y ? 90 : -90
  return { path, middle: m, tip: q, turn }
}

/** The closest card in a direction, for the arrows: what is straight ahead before what is aside. */
export function toward(boxes: Map<string, Box>, from: string, key: string): string | undefined {
  const a = boxes.get(from)
  if (!a) return
  const flat = key === 'ArrowLeft' || key === 'ArrowRight'
  const sign = key === 'ArrowRight' || key === 'ArrowDown' ? 1 : -1
  let best: string | undefined
  let least = Infinity
  for (const [id, b] of boxes) {
    const dx = b.x + b.w / 2 - a.x - a.w / 2
    const dy = b.y + b.h / 2 - a.y - a.h / 2
    const ahead = (flat ? dx : dy) * sign
    if (id === from || ahead <= 0) continue
    const far = ahead + Math.abs(flat ? dy : dx) * 2
    if (far < least) [least, best] = [far, id]
  }
  return best
}

/** Where the person is in the text: before a block, or at a letter of its words. */
export type Caret = { block: number; caret?: number }

/** Puts cards in the text, a note and a heading as words to go on from: where the person was writing, whose words are parted there, or at its end. */
export function inserted(page: TableBlock[], cards: TableCard[], at?: Caret): TableBlock[] {
  const fresh = cards
    .filter((c) => !page.some((b) => b.card === c.id) && (!own(c) || c.words.trim()))
    .map((c): TableBlock =>
      c.kind === 'note' ? { words: c.words } : c.kind === 'heading' ? { words: `## ${c.words}` } : { card: c.id },
    )
  const here = at && page[at.block]
  if (!at || at.block > page.length) return [...page, ...fresh]
  if (here?.words === undefined || at.caret === undefined) return page.toSpliced(at.block, 0, ...fresh)
  const before = here.words.slice(0, at.caret).trimEnd()
  const after = here.words.slice(at.caret).trimStart()
  return page.toSpliced(
    at.block,
    1,
    ...(before ? [{ words: before }] : []),
    ...fresh,
    ...(after ? [{ words: after }] : []),
  )
}

/** The cards of the text by the number of their source, which the exported text has too. */
export function cited(t: Table): { numbers: Map<string, number>; sources: TableCard[] } {
  const numbers = new Map<string, number>()
  const sources: TableCard[] = []
  for (const b of t.page) {
    const c = b.card && t.cards.find((x) => x.id === b.card)
    if (!c || own(c)) continue
    let i = sources.findIndex((o) => (c.url ? c.url === o.url : !o.url && c.title === o.title && c.source === o.source))
    if (i < 0) i = sources.push(c) - 1
    numbers.set(c.id, i + 1)
  }
  return { numbers, sources }
}
