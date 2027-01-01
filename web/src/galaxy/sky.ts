import type { Galaxy, GalaxyStar, GalaxyTheme } from '../api'
import { below, isIn, levels } from '../reader/collections'
import { hueOf } from '../ui'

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
export const most = (s: Size) => whole(s).zoom * 24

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

/** The stars by place: what is in a part of the map is found without looking at all of them. */
export function gridOf(stars: GalaxyStar[], cell = 0.05) {
  const cells = new Map<string, GalaxyStar[]>()
  const at = (v: number) => Math.floor(v / cell)
  for (const s of stars) {
    const k = `${at(s.x)} ${at(s.y)}`
    const had = cells.get(k)
    if (had) had.push(s)
    else cells.set(k, [s])
  }
  /** How many stars are in the cell of a point and those around it. */
  const crowd = (p: { x: number; y: number }) => {
    let n = 0
    for (let i = -1; i <= 1; i++)
      for (let j = -1; j <= 1; j++) n += cells.get(`${at(p.x) + i} ${at(p.y) + j}`)?.length ?? 0
    return n
  }
  return { crowd }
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

/** The closest star in a direction (right is 1, 0), among those that can be: the arrows go from star to star. */
export function towards(
  stars: GalaxyStar[],
  from: GalaxyStar,
  [dx, dy]: [number, number],
  can: (star: GalaxyStar) => boolean,
): GalaxyStar | undefined {
  let best: GalaxyStar | undefined
  let least = Infinity
  for (const s of stars) {
    if (s.id === from.id) continue
    const ahead = (s.x - from.x) * dx + (s.y - from.y) * dy
    const aside = Math.abs((s.x - from.x) * dy) + Math.abs((s.y - from.y) * dx)
    // Within a right angle, and what is straight ahead before what is to a side.
    if (ahead <= 0 || aside > ahead) continue
    const far = ahead + 2 * aside
    if (far < least && can(s)) {
      least = far
      best = s
    }
  }
  return best
}

/** Whether a point is inside a line drawn around it. */
export function inside(line: { x: number; y: number }[], p: { x: number; y: number }): boolean {
  let is = false
  for (let i = 0, j = line.length - 1; i < line.length; j = i++) {
    const [a, b] = [line[i], line[j]]
    if (a.y > p.y !== b.y > p.y && p.x < ((b.x - a.x) * (p.y - a.y)) / (b.y - a.y) + a.x) is = !is
  }
  return is
}

/** Whether a star is among those shown. */
export const isShown = (star: GalaxyStar, shown: Shown) =>
  shown === 'all' || (shown === 'kept' ? !!star.kept : isUnread(star))

/** What a theme is called: the first two things its articles say. */
export function nameOf(theme: GalaxyTheme): string {
  const name = theme.names.slice(0, 2).join(' · ')
  // "iPhone" and "eBay" are written so.
  return /^\p{Ll}\p{Lu}/u.test(name) ? name : name.charAt(0).toLocaleUpperCase() + name.slice(1)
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

/** What the stars are coloured and listed by. */
export type By = 'theme' | 'collection' | 'source'

/** Some stars with a name: a theme, a collection or a source. A theme and a collection may have smaller ones inside. */
export type Group = {
  /** The theme's number, the collection's name, the source's id; '' for what is in no collection. */
  id: string
  name: string
  hue: StarHue
  articles: number
  unread: number
  kept: number
  /** Where its name is on the map: none for a group that is spread all over it. */
  at?: { x: number; y: number }
  growing?: boolean
  inside: Omit<Group, 'inside'>[]
}

/** What a star's source is known by: that of a thing kept from elsewhere has only a name. */
const sourceOf = (s: GalaxyStar) => s.sourceId || s.source

/** Whether a star is in a group. */
export function isOf(s: GalaxyStar, by: By, id: string): boolean {
  if (by === 'theme') return s.theme === +id || s.part === +id
  if (by === 'source') return sourceOf(s) === id
  return id === '' ? !s.collections?.length : !!s.collections?.some((c) => isIn(c, id))
}

/** Which group gives a star its colour; none for one in no theme or collection. */
function ownerOf(s: GalaxyStar, by: By): string | undefined {
  if (by === 'theme') return s.theme < 0 ? undefined : `${s.theme}`
  if (by === 'source') return sourceOf(s)
  return s.collections?.[0]?.split('/')[0]
}

export const isUnread = (s: GalaxyStar) => !s.kept && !s.read && !s.later

const counted = (stars: GalaxyStar[]) => ({
  articles: stars.length,
  unread: stars.filter(isUnread).length,
  kept: stars.filter((s) => s.kept).length,
})

/** Where the stars of a group are the thickest, if a good part of them is there. */
function heart(stars: GalaxyStar[]): { x: number; y: number } | undefined {
  if (stars.length === 0) return
  const { crowd } = gridOf(stars, 0.07)
  let best = stars[0]
  let most = 0
  const every = Math.max(1, Math.floor(stars.length / 300))
  for (let i = 0; i < stars.length; i += every) {
    const n = crowd(stars[i])
    if (n > most) [best, most] = [stars[i], n]
  }
  return most * 5 >= stars.length ? { x: best.x, y: best.y } : undefined
}

/** The groups of a kind, the largest first, each with the colour of its stars and where its name goes. */
export function groupsOf(g: Galaxy, by: By): Group[] {
  if (by === 'theme') {
    const at = middles(g)
    const hues = huesOf(g, at)
    const grown = growing(g.themes)
    const of = (t: GalaxyTheme) => g.stars.filter((s) => s.theme === t.id || s.part === t.id)
    const as = (t: GalaxyTheme) => ({
      id: `${t.id}`,
      name: nameOf(t),
      hue: hues.get(t.parent < 0 ? t.id : t.parent) ?? ('slate' as const),
      ...counted(of(t)),
      at: at.get(t.id),
      growing: grown.has(t.id),
    })
    const some = g.themes.filter((t) => t.articles > 0).sort((a, b) => b.articles - a.articles)
    return some
      .filter((t) => t.parent < 0)
      .map((t) => ({ ...as(t), inside: some.filter((p) => p.parent === t.id && p.names.length > 0).map(as) }))
  }
  const held = new Map<string, GalaxyStar[]>()
  const put = (k: string, s: GalaxyStar) => void (held.get(k)?.push(s) ?? held.set(k, [s]))
  const names = new Map<string, string>()
  if (by === 'source')
    for (const s of g.stars) {
      put(sourceOf(s), s)
      names.set(sourceOf(s), s.source)
    }
  else {
    const all = [...new Set(g.stars.flatMap((s) => s.collections ?? []))]
    // "Tecnologia" is a collection too when there is only "Tecnologia/Database".
    const every = [...new Set(all.flatMap((c) => c.split('/').map((_, i, l) => l.slice(0, i + 1).join('/'))))]
    for (const c of every) names.set(c, levels(c))
    for (const s of g.stars) for (const c of every) if (s.collections?.some((x) => isIn(x, c))) put(c, s)
  }
  const tops = by === 'source' ? [...held.keys()] : below([...held.keys()])
  tops.sort((a, b) => held.get(b)!.length - held.get(a)!.length || a.localeCompare(b))
  const used = new Map<string, number>()
  const as = (id: string, hue: StarHue) => ({
    id,
    name: names.get(id) ?? id,
    hue,
    at: heart(held.get(id)!),
    ...counted(held.get(id)!),
  })
  return tops.map((id) => {
    // The colour it has elsewhere in the app, unless a larger one has it here.
    const own = HUES.indexOf(hueOf(names.get(id) ?? id) as (typeof HUES)[number])
    const order = HUES.map((_, i) => HUES[(Math.max(0, own) + i) % HUES.length])
    const hue = order.reduce((a, b) => ((used.get(b) ?? 0) < (used.get(a) ?? 0) ? b : a))
    used.set(hue, (used.get(hue) ?? 0) + 1)
    return {
      ...as(id, hue),
      inside:
        by === 'source' ? [] : below([...held.keys()], id).map((c) => ({ ...as(c, hue), name: nameBelow(c, id) })),
    }
  })
}

const nameBelow = (c: string, of: string) => levels(c.slice(of.length + 1))

/** The colour of each star, by the groups of a kind; none for one that is in none of them. */
export function colours(g: Galaxy, by: By, groups: Group[]): Map<number, StarHue> {
  const hues = new Map(groups.map((o) => [o.id, o.hue]))
  const out = new Map<number, StarHue>()
  for (const s of g.stars) {
    const hue = hues.get(ownerOf(s, by) ?? '')
    if (hue) out.set(s.id, hue)
  }
  return out
}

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
  /** The middle of it. */
  x: number
  y: number
  w: number
  h: number
  /** The group's, or the star's. */
  id: string
  kind: 'group' | 'inside' | 'card'
  /** The name of a small group, seen from afar. */
  quieter?: boolean
  /** Where else its middle can be: a card above its star. */
  or?: number
}

/** The names and the cards that fit, the most important first: the name of a group that would cover another is moved a
 * little above or below, a card goes above its star; one that still does waits for a closer look, and so does a card that
 * would be cut. */
export function fitted(wanted: Label[], s: Size, gap = 6): Label[] {
  const out: Label[] = []
  for (const l of wanted) {
    if (l.x + l.w / 2 < 0 || l.x - l.w / 2 > s.w || l.y + l.h < 0 || l.y - l.h > s.h) continue
    // A name whose group is at the edge is moved inside.
    const x = Math.max(l.w / 2 + 8, Math.min(s.w - l.w / 2 - 8, l.x))
    const free = (y: number) =>
      !out.some((o) => Math.abs(o.x - x) < (o.w + l.w) / 2 + gap && Math.abs(o.y - y) < (o.h + l.h) / 2 + gap)
    const step = l.h + gap
    const ys = l.kind === 'group' ? [l.y, l.y + step, l.y - step] : [l.y, ...(l.or === undefined ? [] : [l.or])]
    const whole = (y: number) => l.kind !== 'card' || (y - l.h / 2 >= 4 && y + l.h / 2 <= s.h - 4)
    const y = ys.find((y) => whole(y) && free(y))
    if (y !== undefined) out.push({ ...l, x, y })
  }
  return out
}

/** A text on at most so many lines of a width, the last one cut when there is more. */
export function wrapped(text: string, width: number, lines: number, measure: (t: string) => number): string[] {
  const out: string[] = []
  const words = text.split(/\s+/).filter(Boolean)
  while (words.length && out.length < lines) {
    let line = words.shift()!
    while (words.length && measure(`${line} ${words[0]}`) <= width) line += ` ${words.shift()}`
    if (out.length === lines - 1 && words.length) line += ` ${words.splice(0).join(' ')}`
    if (measure(line) > width) {
      let n = Math.min(line.length, Math.ceil((line.length * width) / measure(line)))
      while (n > 1 && measure(`${line.slice(0, n)}…`) > width) n--
      line = `${line.slice(0, n).trimEnd()}…`
    }
    out.push(line)
  }
  return out
}
