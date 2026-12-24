import type { Galaxy, GalaxyStar, GalaxyTheme } from '../api'

// The arithmetic of the galaxy: where the look is, what is under the pointer, where the names go. Nothing here draws.

/** What is looked at: the middle of the view on the map, and how many pixels one of the map's units takes. */
export type Look = { x: number; y: number; zoom: number }
export type Size = { w: number; h: number }
export type Shown = 'all' | 'unread' | 'kept'

/** The look that shows all of the map. */
export const whole = ({ w, h }: Size): Look => ({ x: 0, y: 0, zoom: Math.max(60, Math.min(w, h) / 2.15) })

/** The look that shows every star, with room for the names and what is on the map's edges. */
export function all(stars: { x: number; y: number }[], s: Size): Look {
  if (stars.length === 0) return whole(s)
  let [x0, x1, y0, y1] = [Infinity, -Infinity, Infinity, -Infinity]
  for (const { x, y } of stars) {
    x0 = Math.min(x0, x)
    x1 = Math.max(x1, x)
    y0 = Math.min(y0, y)
    y1 = Math.max(y1, y)
  }
  const zoom = Math.min((s.w - 48) / Math.max(x1 - x0, 0.1), (s.h - 48) / Math.max(y1 - y0, 0.1))
  return held({
    x: (x0 + x1) / 2,
    y: (y0 + y1) / 2,
    zoom: Math.max(least(s), Math.min(whole(s).zoom * 1.3, zoom)),
  })
}

export const least = (s: Size) => whole(s).zoom * 0.6
export const most = (s: Size) => whole(s).zoom * 40

export function toView(l: Look, s: Size, p: { x: number; y: number }) {
  return { x: (p.x - l.x) * l.zoom + s.w / 2, y: (p.y - l.y) * l.zoom + s.h / 2 }
}

/** The look zoomed by times, with what is at the point (of the view) staying there. */
export function zoomed(l: Look, s: Size, times: number, at = { x: s.w / 2, y: s.h / 2 }): Look {
  const zoom = Math.max(least(s), Math.min(most(s), l.zoom * times))
  const x = l.x + (at.x - s.w / 2) / l.zoom
  const y = l.y + (at.y - s.h / 2) / l.zoom
  return held({ x: x - (at.x - s.w / 2) / zoom, y: y - (at.y - s.h / 2) / zoom, zoom })
}

/** The look moved by pixels. */
export const panned = (l: Look, dx: number, dy: number): Look =>
  held({ ...l, x: l.x - dx / l.zoom, y: l.y - dy / l.zoom })

/** The map never leaves the view. */
const held = (l: Look): Look => ({
  ...l,
  x: Math.max(-1.3, Math.min(1.3, l.x)),
  y: Math.max(-1.3, Math.min(1.3, l.y)),
})

/** The look that shows stars, most of them when a few are far from the rest. */
export function around(stars: { x: number; y: number }[], s: Size): Look {
  if (stars.length === 0) return whole(s)
  const cut = (v: number[]) => {
    v.sort((a, b) => a - b)
    const out = Math.floor(v.length * 0.06)
    return [v[out], v[v.length - 1 - out]]
  }
  const [x0, x1] = cut(stars.map((p) => p.x))
  const [y0, y1] = cut(stars.map((p) => p.y))
  const zoom = Math.min((s.w * 0.7) / Math.max(x1 - x0, 0.02), (s.h * 0.7) / Math.max(y1 - y0, 0.02))
  return held({
    x: (x0 + x1) / 2,
    y: (y0 + y1) / 2,
    zoom: Math.max(least(s), Math.min(whole(s).zoom * 6, zoom)),
  })
}

/** Part way from a look to another, t from 0 to 1: the zoom changes by the same factor at each step. */
export function between(a: Look, b: Look, t: number): Look {
  const zoom = a.zoom * (b.zoom / a.zoom) ** t
  // The middle moves as the zoom does, so that a flight goes straight to where it lands.
  const u = Math.abs(b.zoom - a.zoom) < 1e-6 ? t : (1 / a.zoom - 1 / zoom) / (1 / a.zoom - 1 / b.zoom)
  return { x: a.x + (b.x - a.x) * u, y: a.y + (b.y - a.y) * u, zoom }
}

/** How big a star is drawn, in pixels across: more as the look comes closer. */
export function sizeOf(star: Pick<GalaxyStar, 'kept' | 'read'>, near: number) {
  const base = star.kept ? 7 : star.read ? 2.6 : 4
  return base * Math.min(2.6, Math.max(1, near ** 0.45))
}

/** The star under a point of the view, the closest within reach pixels. */
export function under(
  stars: GalaxyStar[],
  l: Look,
  s: Size,
  at: { x: number; y: number },
  reach: number,
  can: (star: GalaxyStar) => boolean,
): GalaxyStar | undefined {
  let best: GalaxyStar | undefined
  let far = reach * reach
  for (const star of stars) {
    const dx = (star.x - l.x) * l.zoom + s.w / 2 - at.x
    const dy = (star.y - l.y) * l.zoom + s.h / 2 - at.y
    const d = dx * dx + dy * dy
    if (d < far && can(star)) {
      far = d
      best = star
    }
  }
  return best
}

/** Whether a star is among those shown. */
export const isShown = (star: GalaxyStar, shown: Shown) =>
  shown === 'all' || (shown === 'kept' ? !!star.kept : !star.kept && !star.read && !star.later)

/** What a theme is called: the first two things its articles say. */
export function nameOf(theme: GalaxyTheme): string {
  const name = theme.names.slice(0, 2).join(' · ')
  return name.charAt(0).toLocaleUpperCase() + name.slice(1)
}

/** The themes that take twice the room they usually do among this week's articles, with at least five. */
export function growing(themes: GalaxyTheme[]): Set<number> {
  const large = themes.filter((t) => t.parent < 0)
  const last = (t: GalaxyTheme) => t.weeks[t.weeks.length - 1] ?? 0
  const before = (t: GalaxyTheme) => t.weeks.slice(0, -1).reduce((a, b) => a + b, 0)
  const now = large.reduce((n, t) => n + last(t), 0)
  const past = large.reduce((n, t) => n + before(t), 0)
  if (past < 50) return new Set() // too little to know what is usual
  return new Set(large.filter((t) => last(t) >= 5 && last(t) / now >= (2 * (before(t) + 1)) / past).map((t) => t.id))
}

/** Where each theme's stars are the thickest: its middle, by the median. */
export function middles(g: Galaxy): Map<number, { x: number; y: number }> {
  const xs = new Map<number, number[]>()
  const ys = new Map<number, number[]>()
  for (const s of g.stars)
    for (const t of [s.theme, s.part])
      if (t >= 0) {
        if (!xs.has(t)) {
          xs.set(t, [])
          ys.set(t, [])
        }
        xs.get(t)!.push(s.x)
        ys.get(t)!.push(s.y)
      }
  const mid = (v: number[]) => v.sort((a, b) => a - b)[v.length >> 1]
  return new Map([...xs].map(([t, v]) => [t, { x: mid(v), y: mid(ys.get(t)!) }]))
}

/** The theme of another drawing that holds most of the articles a theme had, or null: each drawing numbers them anew. */
export function sameTheme(was: Galaxy, id: number | null, now: Galaxy): number | null {
  if (id === null) return null
  const mine = new Set(was.stars.filter((s) => s.theme === id || s.part === id).map((s) => s.id))
  const large = (was.themes.find((t) => t.id === id)?.parent ?? -1) < 0
  const held = new Map<number, number>()
  for (const s of now.stars) {
    const t = large ? s.theme : s.part
    if (t >= 0 && mine.has(s.id)) held.set(t, (held.get(t) ?? 0) + 1)
  }
  const [best] = [...held].sort((a, b) => b[1] - a[1])
  return best && best[1] * 2 > mine.size ? best[0] : null
}

const HUES = ['blue', 'orange', 'teal', 'pink', 'yellow', 'violet', 'green', 'red', 'cyan', 'indigo', 'lime'] as const
export type StarHue = (typeof HUES)[number] | 'slate'

/** A colour for each large theme: by its name, so that it mostly keeps it, and never that of the themes beside it.
 * The colour only tells neighbours apart; the name on the map says which theme it is. */
export function huesOf(g: Galaxy, at: Map<number, { x: number; y: number }>): Map<number, StarHue> {
  const out = new Map<number, StarHue>()
  for (const t of g.themes) {
    const mine = at.get(t.id)
    if (t.parent >= 0 || !mine) continue
    const beside = [...out]
      .map(([id, hue]) => ({ hue, d: Math.hypot(at.get(id)!.x - mine.x, at.get(id)!.y - mine.y) }))
      .sort((a, b) => a.d - b.d)
      .slice(0, 5)
      .map((o) => o.hue)
    let h = 0
    for (const c of t.names[0] ?? '') h = (h * 31 + c.charCodeAt(0)) >>> 0
    let i = 0
    while (i < HUES.length && beside.includes(HUES[(h + i) % HUES.length])) i++
    out.set(t.id, HUES[(h + i) % HUES.length])
  }
  return out
}

export type Label = {
  text: string
  x: number
  y: number
  w: number
  h: number
  id: number
  kind: 'theme' | 'part' | 'title'
}

/** The names that fit, the most important first: that of a theme that would cover another is moved a little above or
 * below; one that still does waits for a closer look. */
export function fitted(wanted: Label[], s: Size, gap = 6): Label[] {
  const out: Label[] = []
  for (const l of wanted) {
    if (l.x + l.w / 2 < 0 || l.x - l.w / 2 > s.w || l.y + l.h < 0 || l.y - l.h > s.h) continue
    // A name whose theme is at the edge is moved inside.
    const x = Math.max(l.w / 2 + 8, Math.min(s.w - l.w / 2 - 8, l.x))
    const free = (y: number) =>
      !out.some((o) => Math.abs(o.x - x) < (o.w + l.w) / 2 + gap && Math.abs(o.y - y) < (o.h + l.h) / 2 + gap)
    const step = l.h + gap
    const y = (l.kind === 'theme' ? [0, step, -step, 1.7 * step, -1.7 * step] : [0]).map((d) => l.y + d).find(free)
    if (y !== undefined) out.push({ ...l, x, y })
  }
  return out
}
