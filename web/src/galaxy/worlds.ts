import type { Galaxy, GalaxyStar, World, Worlds } from '../api'
import { isUnread, type Group, type StarHue } from './sky'

// The map of the sources is the map of the articles with each star in its source: the same stars, in other places.

/** How many articles of 30 days a source shares with another to be said to carry the same news. */
export const shareOf = (w: World, n: number) => (w.recent ? Math.round((n / w.recent) * 100) : 0)

/** The galaxy with each star in the world of its source: a spiral with an arm for each theme it writes about, the widest
 * for the one it writes most about, and the newest articles in the middle. What is of no source is left out. */
export function universeOf(g: Galaxy, w: Worlds): Galaxy {
  const worlds = new Map(w.sources.map((s) => [s.id, s]))
  const held = new Map<string, Map<number, GalaxyStar[]>>()
  for (const s of g.stars) {
    if (!s.sourceId || !worlds.has(s.sourceId)) continue
    let arms = held.get(s.sourceId)
    if (!arms) held.set(s.sourceId, (arms = new Map()))
    const arm = arms.get(s.theme)
    if (arm) arm.push(s)
    else arms.set(s.theme, [s])
  }
  const stars: GalaxyStar[] = []
  for (const [id, arms] of held) {
    const at = worlds.get(id)!
    const all = [...arms.values()].reduce((n, a) => n + a.length, 0)
    let from = 0
    for (const [, arm] of [...arms].sort((a, b) => b[1].length - a[1].length || a[0] - b[0])) {
      const wide = (2 * Math.PI * arm.length) / all
      arm.sort((a, b) => b.published.localeCompare(a.published) || b.id - a.id)
      arm.forEach((s, i) => {
        const r = Math.sqrt((i + 0.5) / arm.length)
        const turn = from + wide * ((i * 0.618034) % 1) + r * 2.2
        stars.push({ ...s, x: at.x + at.size * r * Math.cos(turn), y: at.y + at.size * r * Math.sin(turn) })
      })
      from += wide
    }
  }
  return { ...g, stars }
}

/** The sources as groups of the map, the largest first, each with the colour of what it writes about most. */
export function worldGroups(g: Galaxy, w: Worlds, hues: Map<number, StarHue>): Group[] {
  const unread = new Map<string, number>()
  const kept = new Map<string, number>()
  const more = (m: Map<string, number>, id: string) => m.set(id, (m.get(id) ?? 0) + 1)
  for (const s of g.stars) {
    if (isUnread(s)) more(unread, s.sourceId!)
    if (s.kept) more(kept, s.sourceId!)
  }
  return [...w.sources]
    .sort((a, b) => b.articles - a.articles || a.name.localeCompare(b.name))
    .map((s) => ({
      id: s.id,
      name: s.name,
      hue: hues.get(s.themes[0]?.id ?? -1) ?? 'slate',
      articles: s.articles,
      unread: unread.get(s.id) ?? 0,
      kept: kept.get(s.id) ?? 0,
      inside: [],
    }))
}

/** The corners of some worlds, to look at all of each. */
export const edgesOf = (some: { x: number; y: number; size?: number }[]) =>
  some.flatMap(({ x, y, size = 0.06 }) => [
    { x: x - size, y: y - size },
    { x: x + size, y: y + size },
  ])

/** The pairs of sources that carry the same news, each once, from the one that has less of its own. */
export function twins(w: Worlds): { of: World; in: World; share: number }[] {
  const byId = new Map(w.sources.map((s) => [s.id, s]))
  const out = new Map<string, { of: World; in: World; share: number }>()
  for (const of of w.sources)
    for (const s of of.same) {
      const other = byId.get(s.id)
      if (!other) continue
      const key = [of.id, other.id].sort().join()
      const one = { of, in: other, share: shareOf(of, s.articles) }
      if ((out.get(key)?.share ?? -1) < one.share) out.set(key, one)
    }
  return [...out.values()].sort((a, b) => b.share - a.share)
}
