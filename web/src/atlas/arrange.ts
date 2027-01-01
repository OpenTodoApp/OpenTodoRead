import type { Tie } from '../api'

// Where the names of a map stand: those with more ties are closer, none is over another, and the same names always stand
// in the same places.

export type Box = { id: number; w: number; h: number }
export type Spot = { id: number; x: number; y: number }

/** The air around a name. */
const AIR = { x: 14, y: 9 }
const ROUNDS = 260

/** The middle of each name, in the order given, the most important first. One with no room is left out. With a centre, that
 * name stays in the middle of the map. */
export function arrange(boxes: Box[], ties: Tie[], size: { w: number; h: number }, centre?: number): Spot[] {
  const { w, h } = size
  const wide = w / h
  const at = boxes.map((b, i) => {
    if (b.id === centre) return { x: 0, y: 0 }
    const far = 0.47 * Math.sqrt((i + 0.6) / boxes.length) * h
    const turn = i * 2.39996 - 0.6
    return { x: Math.cos(turn) * far * wide, y: Math.sin(turn) * far }
  })
  const place = new Map(boxes.map((b, i) => [b.id, i]))
  const most = new Map<number, number>()
  for (const t of ties) for (const id of [t.a, t.b]) most.set(id, Math.max(most.get(id) ?? 0, t.count))
  const pulls = ties.flatMap((t) => {
    const [a, b] = [place.get(t.a), place.get(t.b)]
    if (a === undefined || b === undefined) return []
    return [{ a, b, by: t.count / Math.sqrt(most.get(t.a)! * most.get(t.b)!) }]
  })
  const fixed = (i: number) => boxes[i].id === centre
  for (let round = 0; round < ROUNDS; round++) {
    const heat = 1 - round / ROUNDS
    for (const { a, b, by } of pulls) {
      const dx = (at[b].x - at[a].x) / wide
      const dy = at[b].y - at[a].y
      const long = Math.hypot(dx, dy) || 1
      const pull = ((long - h * 0.22) / long) * by * 0.05 * heat
      if (!fixed(a)) at[a] = { x: at[a].x + dx * wide * pull, y: at[a].y + dy * pull }
      if (!fixed(b)) at[b] = { x: at[b].x - dx * wide * pull, y: at[b].y - dy * pull }
    }
    // Two that touch part along the side on which they touch least.
    for (let i = 0; i < boxes.length; i++)
      for (let j = i + 1; j < boxes.length; j++) {
        const over = between(boxes[i], at[i], boxes[j], at[j])
        if (!over) continue
        const share = fixed(i) ? 0 : fixed(j) ? 1 : 0.5
        if (over.x * 0.5 < over.y) {
          const way = at[i].x <= at[j].x ? -1 : 1
          at[i].x += way * over.x * share
          at[j].x -= way * over.x * (1 - share)
        } else {
          const way = at[i].y <= at[j].y ? -1 : 1
          at[i].y += way * over.y * share
          at[j].y -= way * over.y * (1 - share)
        }
      }
    for (let i = 0; i < boxes.length; i++) {
      const room = { x: Math.max(0, (w - boxes[i].w) / 2), y: Math.max(0, (h - boxes[i].h) / 2) }
      at[i].x = Math.max(-room.x, Math.min(room.x, at[i].x))
      at[i].y = Math.max(-room.y, Math.min(room.y, at[i].y))
    }
  }
  // The map takes all the room it has: from its middle, which stays there, the names of each half go out by the same measure.
  const full = (side: 'x' | 'y', room: number, of: (b: Box) => number) => {
    if (centre === undefined) {
      const [lo, hi] = [Math.min, Math.max].map((m, k) =>
        m(...at.map((p, i) => p[side] + ((k ? 1 : -1) * of(boxes[i])) / 2)),
      )
      for (const p of at) p[side] -= (lo + hi) / 2
    }
    // Each half by itself: one name far below would leave a hole above.
    for (const half of [-1, 1]) {
      const by = Math.min(
        ...at.map((p, i) => (p[side] * half < 1 ? Infinity : (room - of(boxes[i])) / 2 / (p[side] * half))),
      )
      if (by > 1 && by < Infinity) for (const p of at) if (p[side] * half > 0) p[side] *= Math.min(by, 2.2)
    }
  }
  full('x', w, (b) => b.w)
  full('y', h, (b) => b.h)
  const shown: number[] = []
  const order = centre === undefined ? boxes.keys() : [place.get(centre)!, ...boxes.keys()]
  for (const i of new Set(order)) {
    const clear = shown.every((j) => {
      const over = between(boxes[i], at[i], boxes[j], at[j])
      return !over || over.x < AIR.x || over.y < AIR.y
    })
    if (clear) shown.push(i)
  }
  return shown.sort((a, b) => a - b).map((i) => ({ id: boxes[i].id, x: w / 2 + at[i].x, y: h / 2 + at[i].y }))
}

/** How much two names are over one another, air included; nothing when they are apart. */
function between(a: Box, p: { x: number; y: number }, b: Box, q: { x: number; y: number }) {
  const x = (a.w + b.w) / 2 + AIR.x - Math.abs(p.x - q.x)
  const y = (a.h + b.h) / 2 + AIR.y - Math.abs(p.y - q.y)
  return x > 0 && y > 0 ? { x, y } : undefined
}

/** The ties worth a line: the strongest of each name, so that the map is not a knot; of a centre, all. */
export function drawn(ties: Tie[], shown: Set<number>, centre?: number, each = 2): Tie[] {
  const has = new Map<number, number>()
  return [...ties]
    .sort((a, b) => b.count - a.count)
    .filter((t) => {
      if (!shown.has(t.a) || !shown.has(t.b)) return false
      if (t.a === centre || t.b === centre) return true
      const [a, b] = [has.get(t.a) ?? 0, has.get(t.b) ?? 0]
      if ((a >= each && b >= each) || (centre !== undefined && (t.count < 2 || a >= each || b >= each))) return false
      has.set(t.a, a + 1)
      has.set(t.b, b + 1)
      return true
    })
}
