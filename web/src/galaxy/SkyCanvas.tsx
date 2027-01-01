import { useEffect, useImperativeHandle, useMemo, useRef, type Ref } from 'react'
import type { Galaxy, GalaxyStar, World, Worlds } from '../api'
import { small } from '../podcasts/Cover'
import {
  all,
  around,
  between,
  fitted,
  inside,
  panned,
  sizeOf,
  toView,
  towards,
  under,
  whole,
  wrapped,
  zoomed,
  type Group,
  type Label,
  type Look,
  type Size,
  type StarHue,
} from './sky'
import { edgesOf } from './worlds'

export type SkyHandle = {
  flyTo: (stars: { x: number; y: number }[]) => void
  zoom: (times: number) => void
  whole: () => void
  /** Points at a star, as the pointer over it does. */
  over: (id: number | null) => void
}

/** Where the look was, for when the person comes back from an article. */
let lastLook: Look | null = null
/** The stars take their places once, the first time the map is seen. */
let entered = false
/** For a map that another one takes the place of. */
export const forgetLook = () => {
  lastLook = null
}

type Paint = {
  hues: Map<string, string>
  strong: string
  muted: string
  ground: string
  accent: string
  card: string
  edge: string
  serif: string
  shade: string
  dark: boolean
}
type Spot = { x: number; y: number }

/** What the map has when it is of the sources. */
export type Universe = {
  worlds: World[]
  far: Worlds['far']
  /** Those selected, while the person selects. */
  picked: ReadonlySet<string> | null
  onFar: (id: string) => void
  /** The worlds a line was drawn around. */
  onDrawn: (ids: string[]) => void
}

const REACH = 14
/** From this close, the stars of a world can be told apart, and touched. */
const INSIDE = 2.6
/** How long the stars take from one map to the other, in milliseconds. */
const MOVING = 1100
/** With this many stars in view or fewer, they open into cards. */
const CARDED = 90
const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches

/** The map itself: a canvas to drag, zoom and touch, and to draw on. Far away it is a sky of groups with a name; closer, each
 * star is joined to those most like it; closer still, stars open into cards. What it shows is also in the lists beside
 * it, which a screen reader uses; focused, the arrows move it or go from star to star. */
export function SkyCanvas({
  galaxy,
  hues,
  groups,
  group,
  on,
  quiet,
  best,
  star,
  trail,
  picked,
  hints,
  drawing,
  pictures,
  covered,
  label,
  onStar,
  onGroup,
  onDrawn,
  onOpen,
  onBack,
  onLook,
  universe,
  ref,
}: {
  galaxy: Galaxy
  /** The worlds, when each star is in that of its source. */
  universe?: Universe
  /** The colour of each star; one without is faint. */
  hues: Map<number, StarHue>
  groups: Group[]
  /** The chosen group. */
  group: string | null
  /** Whether a star is lit: of the chosen group, found by the search, among those shown. */
  on: (s: GalaxyStar) => boolean
  /** Whether some stars are not lit on purpose. */
  quiet: boolean
  /** What a search found, best first. */
  best: number[] | null
  star: number | null
  /** The stars the person came by, the chosen one last. */
  trail: number[]
  /** Those selected, while the person selects. */
  picked: ReadonlySet<number> | null
  /** Stars to look at: what is close to the chosen collection. */
  hints: ReadonlySet<number> | null
  /** Whether one finger draws around stars instead of moving the map. */
  drawing: boolean
  pictures: Map<number, string>
  /** How much of its foot something lies over, in pixels. */
  covered: number
  label: string
  onStar: (id: number | null) => void
  onGroup: (id: string) => void
  /** The stars a line was drawn around. */
  onDrawn: (ids: number[]) => void
  onOpen: (id: number) => void
  onBack: () => void
  /** The stars that opened into cards, once the map is still. */
  onLook: (ids: number[]) => void
  ref?: Ref<SkyHandle>
}) {
  const box = useRef<HTMLDivElement>(null)
  const canvas = useRef<HTMLCanvasElement>(null)
  const swatches = useRef<HTMLSpanElement>(null)
  const worlds = universe?.worlds
  const byWorld = useMemo(() => new Map(worlds?.map((w) => [w.id, w])), [worlds])
  /** Those that carry the same news as another. */
  const twinned = useMemo(() => new Set(worlds?.flatMap((w) => w.same.flatMap((s) => [w.id, s.id]))), [worlds])
  /** What the whole of the map has to show. */
  const edges = useMemo(
    () => (universe ? [...edgesOf(universe.worlds), ...edgesOf(universe.far)] : galaxy.stars),
    [galaxy, universe],
  )
  const byId = useMemo(() => new Map(galaxy.stars.map((s) => [s.id, s])), [galaxy])
  // The faint first and the kept last, so that what matters is on top.
  const ordered = useMemo(() => {
    const rank = (s: GalaxyStar) => (hues.has(s.id) ? 3 : 0) + (s.kept ? 2 : s.read ? 0 : 1)
    return [...galaxy.stars].sort((a, b) => rank(a) - rank(b))
  }, [galaxy, hues])
  const lit = useMemo(() => new Set(ordered.filter(on)), [ordered, on])
  const can = (s: GalaxyStar) => lit.has(s)

  // What the drawing reads: kept out of React, which has nothing to do sixty times a second.
  const sky = useRef({
    look: null as Look | null,
    size: { w: 0, h: 0 } as Size,
    covered,
    paint: null as Paint | null,
    dots: new Map<string, HTMLCanvasElement>(),
    mist: null as { of: Map<number, StarHue>; on: Galaxy; drawn: HTMLCanvasElement } | null,
    /** The map that is drawn, and where its stars come from while they move. */
    galaxy: null as Galaxy | null,
    moving: null as { from: Map<number, Spot>; start: number } | null,
    overWorld: null as string | null,
    labels: [] as Label[],
    /** When each card that is shown appeared. */
    cards: new Map<string, number>(),
    /** The lines of a card's title, which take long to measure. */
    lines: new Map<string, string[]>(),
    images: new Map<string, HTMLImageElement>(),
    told: '',
    telling: 0,
    line: null as Spot[] | null,
    over: null as number | null,
    /** Where the last flight goes, until the person moves the map. */
    aim: null as (() => Look) | null,
    frame: 0,
    flight: null as null | { from: Look; to: Look; start: number; took: number },
    glide: null as null | { vx: number; vy: number },
    enter: 0,
    draw: () => {},
  })

  /** A look at stars that leaves out what lies over the map's foot, and a phone's filter and tools at its top. */
  const framed = (of: (stars: Spot[], s: Size) => Look) => (stars: Spot[]) => {
    const { size, covered: foot } = sky.current
    const top = size.w < 640 ? 56 : 0
    const l = of(stars, { w: size.w, h: Math.max(120, size.h - foot - top) })
    return { ...l, y: l.y + (foot - top) / 2 / l.zoom }
  }

  /** What stays in place while the map zooms in at a point: the star closest to it, so that nobody lands in the void. */
  const nearest = (p: Spot) => {
    const { look, size } = sky.current
    const s = look && under(galaxy.stars, look, size, p, 240, can)
    return s ? toView(look, size, s) : p
  }
  const held = useRef(nearest)
  useEffect(() => {
    held.current = nearest
  })

  useEffect(() => {
    const o = sky.current
    const moved = o.covered !== covered
    o.covered = covered
    if (o.galaxy !== galaxy) {
      const was = o.galaxy && new Map(o.galaxy.stars.map((s) => [s.id, { x: s.x, y: s.y }]))
      o.galaxy = galaxy
      const other = galaxy.stars.some((s) => {
        const p = was?.get(s.id)
        return p && (Math.abs(p.x - s.x) > 1e-3 || Math.abs(p.y - s.y) > 1e-3)
      })
      if (was && other && entered && !still()) o.moving = { from: was, start: performance.now() }
      o.mist = null
    }
    o.draw = () => {
      if (!canvas.current || !swatches.current || o.size.w === 0) return
      if (!o.look) {
        if (!o.aim) o.look = lastLook
        if (!o.look) o.look = (o.aim ??= () => framed(all)(edges))()
      }
      if (!o.paint) {
        o.paint = readPaint(swatches.current)
        o.dots.clear()
        o.mist = null
      }
      if (o.mist?.of !== hues || o.mist.on !== galaxy)
        o.mist = { of: hues, on: galaxy, drawn: mistOf(galaxy, hues, o.paint) }
      paint(canvas.current, o.look, o.size, o.paint)
    }
    // What lies over the foot moved: what was flown to is brought back in sight, unless the person went elsewhere.
    if (moved && o.aim && o.look) {
      if (entered) fly(o.aim())
      else o.look = o.aim()
    }
    ask()

    function paint(el: HTMLCanvasElement, look: Look, size: Size, p: Paint) {
      const c = el.getContext('2d')
      if (!c) return
      const ratio = Math.min(2, devicePixelRatio || 1)
      c.setTransform(ratio, 0, 0, ratio, 0, 0)
      c.clearRect(0, 0, size.w, size.h)
      const near = look.zoom / whole(size).zoom
      const grown = o.enter
      const phone = size.w < 640

      const gone = o.moving ? Math.min(1, (performance.now() - o.moving.start) / MOVING) : 1
      const from = gone < 1 ? o.moving!.from : undefined

      const corner = toView(look, size, { x: -MIST, y: -MIST })
      c.globalAlpha =
        (quiet || picked?.size ? 0.45 : 1) *
        (p.dark ? 1 : 0.4) *
        Math.max(0.35, Math.min(1, near ** -0.5)) *
        grown *
        gone ** 3
      c.drawImage(o.mist!.drawn, corner.x, corner.y, 2 * MIST * look.zoom, 2 * MIST * look.zoom)

      const chosen = star === null ? undefined : byId.get(star)
      const close = chosen ? chosen.near.map((id) => byId.get(id)).filter((s) => s !== undefined) : []

      const pull = 0.55 + 0.45 * grown
      const inView: { s: GalaxyStar; x: number; y: number; on: boolean }[] = []
      let open = 0
      for (const s of ordered) {
        let [sx, sy] = [s.x, s.y]
        const was = from?.get(s.id)
        if (was) {
          // Not all at once, and slower as each arrives.
          const t = Math.max(0, Math.min(1, gone * 1.35 - (Math.abs(s.id) % 8) * 0.05))
          const done = t < 0.5 ? 4 * t ** 3 : 1 - (2 - 2 * t) ** 3 / 2
          sx = was.x + (sx - was.x) * done
          sy = was.y + (sy - was.y) * done
        }
        const x = (sx * pull - look.x) * look.zoom + size.w / 2
        const y = (sy * pull - look.y) * look.zoom + size.h / 2
        if (x < -20 || y < -20 || x > size.w + 20 || y > size.h + 20) continue
        const is = lit.has(s) || s === chosen || close.includes(s) || !!picked?.has(s.id)
        if (is) open++
        inView.push({ s, x, y, on: is })
      }

      if (worlds) drawTies(c, look, size, p, grown * gone ** 3)
      // Close enough, each star is joined to the two most like it.
      if (!worlds && near > 2 && open <= 1500) {
        c.globalAlpha = Math.min(1, (near - 2) / 1.5) * (chosen ? 0.1 : 0.22)
        c.strokeStyle = p.muted
        c.lineWidth = 0.75
        c.beginPath()
        for (const v of inView) {
          if (!v.on) continue
          for (let i = 0; i < 2; i++) {
            const n = byId.get(v.s.near[i])
            if (!n || !lit.has(n)) continue
            const to = toView(look, size, n)
            if (Math.hypot(to.x - v.x, to.y - v.y) > 160) continue // it would only cross the others
            c.moveTo(v.x, v.y)
            c.lineTo(to.x, to.y)
          }
        }
        c.stroke()
      }
      // The way the person came, and the closest to where they are.
      if (trail.length > 1) {
        c.globalAlpha = 0.55
        c.strokeStyle = p.accent
        c.lineWidth = 1.5
        c.setLineDash([2, 5])
        c.lineCap = 'round'
        c.beginPath()
        trail.forEach((id, i) => {
          const s = byId.get(id)
          if (!s) return
          const v = toView(look, size, s)
          if (i === 0) c.moveTo(v.x, v.y)
          else c.lineTo(v.x, v.y)
        })
        c.stroke()
        c.setLineDash([])
      }
      if (chosen) {
        const from = toView(look, size, chosen)
        c.globalAlpha = 0.75
        c.strokeStyle = p.accent
        c.lineWidth = 1.5
        c.beginPath()
        for (const s of close) {
          const to = toView(look, size, s)
          c.moveTo(from.x, from.y)
          // A little bent, so that it does not read as a wire.
          c.quadraticCurveTo(
            (from.x + to.x) / 2 - (to.y - from.y) * 0.12,
            (from.y + to.y) / 2 + (to.x - from.x) * 0.12,
            to.x,
            to.y,
          )
        }
        c.stroke()
      }

      for (const { s, x, y, on: is } of inView) {
        const hue = hues.get(s.id)
        const mine = !!picked?.has(s.id)
        // Once some are selected, they are the ones that are lit; the others can still be added.
        const full = (s.read && !s.kept && !mine ? 0.62 : 1) * (hue ? 1 : 0.4) * (picked?.size && !mine ? 0.25 : 1)
        c.globalAlpha = (is ? full : p.dark ? 0.13 : 0.16) * grown
        const across = sizeOf(s, near) * (phone ? 0.85 : 1) * (mine || (best && lit.has(s)) ? 1.5 : 1)
        const dot = dotOf(o.dots, p, hue ?? 'slate', !!s.kept)
        // The sprite is wider than its star, for the glow.
        c.drawImage(dot, x - across * 1.5, y - across * 1.5, across * 3, across * 3)
      }
      c.globalAlpha = 1
      const ring = (s: GalaxyStar | undefined, width: number) => {
        if (!s) return
        const { x, y } = toView(look, size, s)
        c.strokeStyle = p.accent
        c.lineWidth = width
        c.beginPath()
        c.arc(x, y, sizeOf(s, near) / 2 + 5, 0, 7)
        c.stroke()
      }
      // What can be added has the plus it has in the list.
      if (hints?.size) {
        c.strokeStyle = p.accent
        c.lineWidth = 2
        c.lineCap = 'round'
        c.beginPath()
        for (const id of hints) {
          const s = byId.get(id)
          if (!s) continue
          const { x, y } = toView(look, size, s)
          c.moveTo(x - 4, y)
          c.lineTo(x + 4, y)
          c.moveTo(x, y - 4)
          c.lineTo(x, y + 4)
        }
        c.stroke()
      }
      ring(chosen, 2)
      ring(o.over === null ? undefined : byId.get(o.over), 1.5)
      if (worlds) drawRims(c, look, size, p, grown * gone ** 3)

      if (o.line && o.line.length > 1) {
        c.beginPath()
        o.line.forEach((q, i) => (i ? c.lineTo(q.x, q.y) : c.moveTo(q.x, q.y)))
        c.strokeStyle = c.fillStyle = p.accent
        c.globalAlpha = 0.1
        c.fill()
        c.globalAlpha = 1
        c.lineWidth = 2
        c.lineJoin = c.lineCap = 'round'
        c.stroke()
        // Where it would close.
        c.setLineDash([3, 5])
        c.beginPath()
        c.moveTo(o.line.at(-1)!.x, o.line.at(-1)!.y)
        c.lineTo(o.line[0].x, o.line[0].y)
        c.stroke()
        c.setLineDash([])
      }

      if (grown < 1 || gone < 1) return
      c.textAlign = 'center'
      c.textBaseline = 'middle'
      c.lineJoin = 'round'
      const family = getComputedStyle(el).fontFamily
      const large = `600 ${phone ? 13 : 14}px ${family}`
      const little = `500 12px ${family}`
      const wanted: Label[] = []
      // With an article chosen, the names are of what is around it.
      if (universe) {
        // The one chosen and those like it before the others, then the largest.
        const like = group === null ? undefined : byWorld.get(group)?.like.map((l) => l.id)
        const rank = (w: World) =>
          w.id === group || w.id === o.overWorld
            ? 2
            : universe.picked?.has(w.id) || like?.includes(w.id) || (group === null && twinned.has(w.id))
              ? 1
              : 0
        const discs = universe.worlds.map((w) => ({ ...toView(look, size, w), id: w.id, r: w.size * look.zoom }))
        if (group === null && !best)
          for (const f of universe.far) discs.push({ ...toView(look, size, f), id: f.id, r: 14 })
        // A name that would lie over another source waits for a closer look.
        const clear = (id: string, x: number, y: number, w: number) =>
          !discs.some(
            (d) =>
              d.id !== id &&
              (!like || d.id === group || like.includes(d.id)) &&
              Math.hypot(Math.max(0, Math.abs(d.x - x) - w / 2), d.y - y) < d.r + 7,
          )
        for (const w of [...universe.worlds].sort((a, b) => rank(b) - rank(a) || b.articles - a.articles)) {
          if (chosen ? w.id !== chosen.sourceId : like && rank(w) === 0) continue
          // Among many, one that is silent says its name from close by.
          if (rank(w) === 0 && w.articles === 0 && discs.length > 40 && near < 2) continue
          const { x, y } = toView(look, size, w)
          const room = w.size * look.zoom
          if (near > INSIDE && room > size.h / 2) continue // inside it
          const loud = rank(w) === 2 || !!universe.picked?.has(w.id) || (group === null && room > 34)
          c.font = loud ? large : little
          const key = `${w.id} ${loud}`
          let text = o.lines.get(key)
          if (!text) {
            text = wrapped(w.name, phone ? 120 : 170, 1, (t) => c.measureText(t).width)
            o.lines.set(key, text)
          }
          const off = Math.max(room, 7) + 13
          const wide = c.measureText(text[0]).width
          // A large one has room for it on itself.
          const ys = [y + off, y - off, ...(room > 16 ? [y] : [])].filter(
            (y) => rank(w) === 2 || clear(w.id, x, y, wide),
          )
          // Around the one chosen, each has its name.
          if (!ys.length && like?.includes(w.id)) ys.push(y + off, y - off)
          if (ys.length)
            wanted.push({ text: text[0], x, y: ys[0], or: ys[1], w: wide, h: 15, id: w.id, kind: 'world', quieter: !loud, faint: w.articles === 0 }) // prettier-ignore
        }
        c.font = little
        if (group === null && !chosen && !best)
          for (const f of universe.far) {
            const { x, y } = toView(look, size, f)
            wanted.push({ text: f.name, x, y: y + 26, or: y - 26, w: c.measureText(f.name).width, h: 15, id: f.id, kind: 'far' }) // prettier-ignore
          }
      } else if (!best && !chosen) {
        for (const g of groups) {
          if (!g.at || !g.name || (group !== null && g.id !== group) || near > 9) continue
          // From afar only the large ones say all of their name, and louder.
          const quieter = near < 1.6 && g.articles * 2.5 < groups[0].articles
          const text = quieter ? g.name.split(' · ')[0] : g.name
          c.font = quieter ? little : large
          wanted.push({ text, ...toView(look, size, g.at), w: c.measureText(text).width, h: 16, id: g.id, kind: 'group', quieter }) // prettier-ignore
        }
        c.font = little
        for (const g of groups)
          if (group === null ? near >= 2 : g.id === group || g.inside.some((i) => i.id === group))
            for (const i of g.inside)
              if (i.at && i.name && (group === null || g.id === group || i.id === group))
                wanted.push({ text: i.name, ...toView(look, size, i.at), w: c.measureText(i.name).width, h: 14, id: i.id, kind: 'inside' }) // prettier-ignore
      }

      // The stars that open into cards: the one under the pointer, the chosen one and its closest, what a search found
      // best, or those in view once they are few.
      const at = new Map(inView.map((v) => [v.s.id, v]))
      const over = o.over === null ? undefined : at.get(o.over)
      const mine = chosen && at.get(chosen.id)
      const few = open <= CARDED && (!worlds || near > INSIDE * 1.5)
      const some = chosen
        ? [chosen, ...close].map((s) => at.get(s.id))
        : best
          ? best.map((id) => at.get(id)).filter((v) => v && lit.has(v.s))
          : few
            ? inView.filter((v) => v.on).reverse()
            : []
      const wide = phone ? 168 : 212
      const text = `500 14px ${p.serif}`
      c.font = text
      const cardOf = (v: { s: GalaxyStar; x: number; y: number }): Label => {
        const room = wide - 20 - (pictureOf(v.s.id) ? 50 : 0)
        const key = `${v.s.id} ${room}`
        let lines = o.lines.get(key)
        if (!lines) {
          lines = wrapped(v.s.title, room, 2, (t) => c.measureText(t).width)
          o.lines.set(key, lines)
        }
        const h = Math.max(pictureOf(v.s.id) ? 58 : 0, 18 * lines.length + 31)
        const off = sizeOf(v.s, near) / 2 + (v.s === chosen ? 18 : 8) + h / 2
        return {
          text: '',
          x: v.x,
          y: v.y + off,
          or: v.y - off,
          w: wide,
          h,
          id: `${v.s.id}`,
          kind: 'card',
        }
      }
      const own = mine && mine !== over ? [cardOf(mine)] : []
      const cards = some
        .filter((v) => v !== undefined && v !== over && v !== mine)
        .slice(0, 60)
        .map((v) => cardOf(v!))
      // One that is there stays, as long as it can: nothing flickers while the map moves.
      if (few && !chosen && !best) cards.sort((a, b) => Number(o.cards.has(b.id)) - Number(o.cards.has(a.id)))
      // The chosen star is not covered: its place is taken first, by a name of nothing.
      const taken: Label[] = mine ? [{ text: '', x: mine.x, y: mine.y, w: 14, h: 14, id: '', kind: 'inside' }] : []
      // The tools are over the sky, and a phone's filter.
      const controls: Label[] = phone
        ? [
            { text: '', x: size.w / 2, y: 30, w: size.w - 20, h: 60, id: '', kind: 'inside' },
            { text: '', x: size.w - 35, y: 58, w: 46, h: 92, id: '', kind: 'inside' },
          ]
        : [{ text: '', x: size.w - 31, y: size.h - 85, w: 46, h: 156, id: '', kind: 'inside' }]
      // The card under the pointer first, then the names, then the other cards.
      const placed = fitted(
        [...controls, ...(over ? [cardOf(over)] : []), ...own, ...taken, ...wanted, ...cards],
        { w: size.w, h: size.h - o.covered },
        phone ? 10 : 6,
      ).filter((l) => l.id !== '' || l.text)

      const now = performance.now()
      const shownBefore = o.cards
      o.cards = new Map()
      let fading = false
      for (const l of placed) {
        if (l.kind !== 'card') {
          c.font = (l.kind === 'group' || l.kind === 'world') && !l.quieter ? large : little
          c.strokeStyle = p.ground
          c.lineWidth = 4
          c.strokeText(l.text, l.x, l.y)
          c.fillStyle = (l.kind === 'group' || l.kind === 'world') && !l.faint ? p.strong : p.muted
          c.fillText(l.text, l.x, l.y)
          continue
        }
        const since = shownBefore.get(l.id) ?? now
        o.cards.set(l.id, since)
        const seen = still() ? 1 : Math.min(1, (now - since) / 180)
        if (seen < 1) fading = true
        drawCard(c, l, byId.get(+l.id)!, seen, p, text, `400 11px ${family}`)
      }
      c.globalAlpha = 1
      c.textAlign = 'center'
      o.labels = placed.filter((l) => l.text || l.kind === 'card')
      if (fading) ask()
      tell()
    }

    /** The lines between worlds: those that write about the same and, stronger, those that carry the same news. */
    function drawTies(c: CanvasRenderingContext2D, look: Look, size: Size, p: Paint, seen: number) {
      for (const w of worlds!) {
        const a = toView(look, size, w)
        for (const l of w.like) {
          const mine = w.id === group
          const other = byWorld.get(l.id)
          if (!other || (group === null ? l.close < 0.5 : !mine)) continue
          // Each line once, from either end.
          if (!mine && w.id > l.id && other.like.some((o) => o.id === w.id)) continue
          const b = toView(look, size, other)
          const twin = w.same.some((s) => s.id === l.id) || other.same.some((s) => s.id === w.id)
          c.globalAlpha = seen * (twin ? 0.9 : (mine ? 0.7 : 0.28) * l.close)
          c.strokeStyle = twin ? p.accent : p.muted
          c.lineWidth = twin ? 2.5 : mine ? 1 + l.close : 1
          const far = Math.hypot(b.x - a.x, b.y - a.y)
          const [from, to] = [w.size * look.zoom + 4, far - other.size * look.zoom - 4]
          if (to <= from) continue
          const [dx, dy] = [(b.x - a.x) / far, (b.y - a.y) / far]
          c.beginPath()
          c.moveTo(a.x + dx * from, a.y + dy * from)
          c.lineTo(a.x + dx * to, a.y + dy * to)
          c.stroke()
        }
      }
      c.globalAlpha = 1
    }

    /** The edges of the worlds chosen, those without a star, and the subjects out of all of them. */
    function drawRims(c: CanvasRenderingContext2D, look: Look, size: Size, p: Paint, seen: number) {
      const round = (at: Spot, r: number) => {
        const { x, y } = toView(look, size, at)
        c.beginPath()
        c.arc(x, y, r, 0, 7)
        c.stroke()
      }
      for (const w of worlds!) {
        const on = w.id === group || universe!.picked?.has(w.id)
        const r = w.size * look.zoom
        if (w.articles === 0) {
          c.globalAlpha = seen * (group === null ? 0.5 : 0.2)
          c.strokeStyle = p.muted
          c.lineWidth = 1
          round(w, Math.max(5, r * 0.5))
        }
        // Those that carry the same news are ringed: side by side, the line between them is short.
        const twin = group === null && !best && !universe!.picked && twinned.has(w.id)
        if (!on && !twin && w.id !== o.overWorld) continue
        c.globalAlpha = seen
        c.strokeStyle = p.accent
        c.lineWidth = on ? 2 : 1.25
        round(w, r + 6)
      }
      if (group === null && !best) {
        c.globalAlpha = seen * 0.8
        c.strokeStyle = p.muted
        c.lineWidth = 1.25
        for (const f of universe!.far) {
          c.setLineDash([2, 4])
          round(f, 14)
          c.setLineDash([])
          const { x, y } = toView(look, size, f)
          c.beginPath()
          c.moveTo(x - 4, y)
          c.lineTo(x + 4, y)
          c.moveTo(x, y - 4)
          c.lineTo(x, y + 4)
          c.stroke()
        }
      }
      c.globalAlpha = 1
    }

    function drawCard(
      c: CanvasRenderingContext2D,
      l: Label,
      s: GalaxyStar,
      seen: number,
      p: Paint,
      title: string,
      small: string,
    ) {
      const x = l.x - l.w / 2
      const y = l.y - l.h / 2 + (1 - seen) * 6
      c.globalAlpha = seen
      c.save()
      c.shadowColor = p.shade
      c.shadowBlur = 12
      c.shadowOffsetY = 3
      c.fillStyle = p.card
      c.beginPath()
      c.roundRect(x, y, l.w, l.h, 9)
      c.fill()
      c.restore()
      c.strokeStyle = s.id === star || picked?.has(s.id) ? p.accent : p.edge
      c.lineWidth = s.id === star || picked?.has(s.id) ? 2 : 1
      c.stroke()
      c.textAlign = 'start'
      c.fillStyle = s.read && !s.kept ? p.muted : p.strong
      c.font = title
      const image = pictureOf(s.id)
      const room = l.w - 20 - (image ? 50 : 0)
      const lines = o.lines.get(`${s.id} ${room}`) ?? []
      lines.forEach((t, i) => c.fillText(t, x + 10, y + 17 + 18 * i))
      c.font = small
      c.fillStyle = p.muted
      const foot = `${s.id} ${room} source`
      let source = o.lines.get(foot)
      if (!source) {
        source = wrapped(s.source, room - 12, 1, (t) => c.measureText(t).width)
        o.lines.set(foot, source)
      }
      const line = y + 17 + 18 * lines.length + 1
      c.fillText(source[0] ?? '', x + 22, line)
      c.fillStyle = p.hues.get(hues.get(s.id) ?? 'slate') ?? p.muted
      c.beginPath()
      c.arc(x + 13.5, line - 0.5, 3, 0, 7)
      c.fill()
      const src = pictures.get(s.id)
      if (src && !image) bring(src)
      if (!image) return
      c.beginPath()
      c.roundRect(x + l.w - 52, y + 8, 42, 42, 6)
      c.save()
      c.clip()
      const side = Math.min(image.naturalWidth, image.naturalHeight)
      c.drawImage(
        image,
        (image.naturalWidth - side) / 2,
        (image.naturalHeight - side) / 2,
        side,
        side,
        x + l.w - 52,
        y + 8,
        42,
        42,
      )
      c.restore()
    }

    /** The picture of a star's article, once it is here. */
    function pictureOf(id: number) {
      const image = o.images.get(pictures.get(id) ?? '')
      return image?.complete && image.naturalWidth ? image : undefined
    }

    function bring(src: string) {
      if (o.images.has(src)) return
      const image = new Image()
      image.decoding = 'async'
      image.onload = ask
      image.src = small(src)
      o.images.set(src, image)
    }

    /** Says which stars opened, once the map has been still for a moment. */
    function tell() {
      const ids = [...o.cards.keys()]
      const key = ids.join()
      if (!key || key === o.told) return
      clearTimeout(o.telling)
      o.telling = window.setTimeout(() => {
        o.told = key
        onLook(ids.map(Number))
      }, 160)
    }
  })

  /** Asks for a frame: one is drawn for however many changes, and another while something moves. */
  function ask() {
    const o = sky.current
    if (o.frame) return
    o.frame = requestAnimationFrame((now) => {
      o.frame = 0
      if (o.flight) {
        const t = Math.min(1, Math.max(0, (now - o.flight.start) / o.flight.took))
        o.look = between(o.flight.from, o.flight.to, t < 0.5 ? 4 * t ** 3 : 1 - (2 - 2 * t) ** 3 / 2)
        if (t === 1) o.flight = null
      } else if (o.glide && o.look) {
        o.look = panned(o.look, o.glide.vx * 16, o.glide.vy * 16)
        o.glide = { vx: o.glide.vx * 0.93, vy: o.glide.vy * 0.93 }
        if (Math.hypot(o.glide.vx, o.glide.vy) < 0.02) o.glide = null
      }
      if (o.enter < 1) {
        o.enter = entered || still() ? 1 : Math.min(1, o.enter + 0.03)
        if (o.enter === 1) entered = true
      }
      o.draw()
      if (o.look) lastLook = o.look
      if (o.moving && now - o.moving.start > MOVING) {
        o.moving = null
        ask() // once more, with the names
      }
      if (o.flight || o.glide || o.moving || o.enter < 1) ask()
    })
  }

  function fly(to: Look) {
    const o = sky.current
    o.glide = null
    if (!o.look || still()) {
      o.look = to
      o.flight = null
    } else o.flight = { from: o.look, to, start: performance.now(), took: 620 }
    ask()
  }

  /** Flies to some stars, and again when what lies over the map moves. */
  function aim(to: () => Look) {
    sky.current.aim = to
    if (sky.current.size.w) fly(to()) // else it begins there
  }

  /** Goes to a star that the arrows chose, when it is at the edge or out of sight. */
  function follow(s: GalaxyStar) {
    const o = sky.current
    if (!o.look) return
    const v = toView(o.look, o.size, s)
    const [w, h] = [o.size.w, o.size.h - o.covered]
    if (v.x < w * 0.15 || v.x > w * 0.85 || v.y < h * 0.15 || v.y > h * 0.8)
      fly({ ...o.look, x: s.x, y: s.y + o.covered / 2 / o.look.zoom })
  }

  // The other map is seen whole first.
  const ofWorlds = !!universe
  const wasOfWorlds = useRef(ofWorlds)
  useEffect(() => {
    if (wasOfWorlds.current === ofWorlds) return
    wasOfWorlds.current = ofWorlds
    sky.current.over = sky.current.overWorld = null
    aim(() => framed(all)(edges))
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [ofWorlds])

  useImperativeHandle(ref, () => ({
    flyTo: (stars) => aim(() => framed(around)(stars)),
    zoom: (times) => {
      sky.current.aim = null
      if (sky.current.look) fly(zoomed(sky.current.look, sky.current.size, times))
    },
    whole: () => aim(() => framed(all)(edges)),
    over: (id) => {
      sky.current.over = id
      ask()
    },
  }))

  useEffect(() => {
    const el = box.current!
    const o = sky.current
    const measure = () => {
      const { width: w, height: h } = el.getBoundingClientRect()
      const c = canvas.current
      if (!c || !w || !h) return
      // Another size shows as much of the map as before.
      if (o.look && o.size.w) o.look = { ...o.look, zoom: (o.look.zoom * whole({ w, h }).zoom) / whole(o.size).zoom }
      const ratio = Math.min(2, devicePixelRatio || 1)
      c.width = Math.round(w * ratio)
      c.height = Math.round(h * ratio)
      o.size = { w, h }
      o.draw() // at once: a canvas that changes size is empty
      ask()
    }
    const sized = new ResizeObserver(measure)
    sized.observe(el)
    // Another theme, or light and dark: the colours are read again.
    const repaint = () => {
      o.paint = null
      ask()
    }
    const themed = new MutationObserver(repaint)
    themed.observe(document.documentElement, { attributes: true })
    const dark = matchMedia('(prefers-color-scheme: dark)')
    dark.addEventListener('change', repaint)
    void document.fonts?.ready.then(() => {
      o.lines.clear()
      ask()
    })

    const wheel = (e: WheelEvent) => {
      e.preventDefault()
      if (!o.look) return
      const r = el.getBoundingClientRect()
      const step = e.deltaMode === 1 ? e.deltaY * 16 : e.deltaY
      o.flight = o.glide = o.aim = null
      const p = { x: e.clientX - r.left, y: e.clientY - r.top }
      o.look = zoomed(o.look, o.size, Math.exp(-step * (e.ctrlKey ? 0.01 : 0.002)), step < 0 ? held.current(p) : p)
      ask()
    }
    el.addEventListener('wheel', wheel, { passive: false })
    return () => {
      sized.disconnect()
      themed.disconnect()
      dark.removeEventListener('change', repaint)
      el.removeEventListener('wheel', wheel)
      cancelAnimationFrame(o.frame)
      clearTimeout(o.telling)
      o.frame = 0
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // One finger or the mouse moves the map, two zoom it, a touch without moving chooses. Drawing, or with Shift, one draws.
  const fingers = useRef(new Map<number, Spot>())
  const press = useRef({ x: 0, y: 0, moved: false, at: 0, vx: 0, vy: 0 })
  const tapped = useRef({ x: 0, y: 0, at: -1000 })
  const spot = (e: { clientX: number; clientY: number }) => {
    const r = box.current!.getBoundingClientRect()
    return { x: e.clientX - r.left, y: e.clientY - r.top }
  }
  const found = (p: Spot, reach: number) => {
    const o = sky.current
    return o.look ? under(galaxy.stars, o.look, o.size, p, reach, can) : undefined
  }
  const named = (p: Spot) =>
    sky.current.labels.find((l) => Math.abs(l.x - p.x) < l.w / 2 + 6 && Math.abs(l.y - p.y) < l.h / 2 + 5)
  /** The star at a point, or the one whose card is there. */
  const starAt = (p: Spot, reach: number) => {
    const l = named(p)
    if (l?.kind === 'card') return byId.get(+l.id)
    const o = sky.current
    if (worlds && o.look && o.look.zoom < whole(o.size).zoom * INSIDE) return undefined
    const s = found(p, reach)
    return s && !(l && !found(p, 6)) ? s : undefined
  }
  /** The world at a point, by its stars or its name; or a subject out of them. */
  const worldAt = (p: Spot): { world?: string; far?: string } => {
    const o = sky.current
    if (!universe || !o.look) return {}
    const l = named(p)
    if (l?.kind === 'world') return { world: l.id }
    if (l?.kind === 'far') return { far: l.id }
    let [world, least]: [string | undefined, number] = [undefined, Infinity]
    for (const w of universe.worlds) {
      const v = toView(o.look, o.size, w)
      const d = Math.hypot(v.x - p.x, v.y - p.y)
      if (d < Math.max(w.size * o.look.zoom + 4, 16) && d < least) [world, least] = [w.id, d]
    }
    if (world) return { world }
    const far =
      group === null &&
      universe.far.find((f) => {
        const v = toView(o.look!, o.size, f)
        return Math.hypot(v.x - p.x, v.y - p.y) < 22
      })
    return far ? { far: far.id } : {}
  }
  function enclosed(line: Spot[]) {
    const o = sky.current
    if (!o.look || line.length < 3) return []
    return galaxy.stars.filter((s) => can(s) && inside(line, toView(o.look!, o.size, s))).map((s) => s.id)
  }

  return (
    <div
      ref={box}
      role="group"
      tabIndex={0}
      aria-label={label}
      className={`absolute inset-0 touch-none overflow-hidden outline-none select-none focus-visible:ring-2 focus-visible:ring-focus focus-visible:ring-inset ${drawing ? 'cursor-crosshair' : 'cursor-grab active:cursor-grabbing'}`}
      onKeyDown={(e) => {
        const o = sky.current
        if (!o.look || e.metaKey || e.ctrlKey || e.altKey) return
        const ways: Record<string, [number, number]> = {
          ArrowLeft: [-1, 0],
          ArrowRight: [1, 0],
          ArrowUp: [0, -1],
          ArrowDown: [0, 1],
        }
        const way = ways[e.key]
        const home = star === null && group !== null ? byWorld.get(group) : undefined
        const at = star === null ? undefined : byId.get(star)
        if (way && at) {
          const next = towards(galaxy.stars, at, way, can)
          if (next) {
            onStar(next.id)
            follow(next)
          }
        } else if (way && home) {
          const next = towards([...byWorld.values()], home, way, () => true)
          if (next) onGroup(next.id)
        } else if (way) o.look = panned(o.look, -80 * way[0], -80 * way[1])
        else if (e.key === '+' || e.key === '=') fly(zoomed(o.look, o.size, 1.6))
        else if (e.key === '-') fly(zoomed(o.look, o.size, 1 / 1.6))
        else if (e.key === '0') aim(() => framed(all)(edges))
        else if (e.key === 'Enter' && at) onOpen(at.id)
        else if (e.key === 'Escape') {
          if (!o.line) onBack()
          o.line = null
        } else return
        e.preventDefault()
        e.stopPropagation()
        ask()
      }}
      onPointerDown={(e) => {
        if (e.button > 0) return
        const p = spot(e)
        const o = sky.current
        o.flight = o.glide = o.over = null
        fingers.current.set(e.pointerId, p)
        if (fingers.current.size === 1) {
          press.current = { ...p, moved: false, at: e.timeStamp, vx: 0, vy: 0 }
          o.line = drawing || (e.shiftKey && e.pointerType === 'mouse') ? [p] : null
        } else {
          press.current.moved = true
          o.line = null
        }
        e.currentTarget.setPointerCapture?.(e.pointerId)
      }}
      onPointerMove={(e) => {
        const o = sky.current
        const p = spot(e)
        const was = fingers.current.get(e.pointerId)
        if (!was) {
          if (e.pointerType !== 'mouse') return
          const over = starAt(p, REACH)?.id ?? null
          const { world = null, far } = over === null ? worldAt(p) : {}
          box.current!.style.cursor = !drawing && (over !== null || world || far || named(p)) ? 'pointer' : ''
          if (over !== o.over || world !== o.overWorld) {
            o.over = over
            o.overWorld = world
            ask()
          }
          return
        }
        if (!o.look) return
        const down = press.current
        if (!down.moved && Math.hypot(p.x - down.x, p.y - down.y) < 5) return
        down.moved = true
        o.aim = null
        const other = [...fingers.current].find(([id]) => id !== e.pointerId)?.[1]
        if (o.line && !other) {
          const end = o.line.at(-1)!
          if (Math.hypot(p.x - end.x, p.y - end.y) > 3) o.line.push(p)
        } else if (other) {
          const before = Math.hypot(was.x - other.x, was.y - other.y)
          const after = Math.hypot(p.x - other.x, p.y - other.y)
          o.look = panned(o.look, (p.x - was.x) / 2, (p.y - was.y) / 2)
          if (before > 0)
            o.look = zoomed(o.look, o.size, after / before, nearest({ x: (p.x + other.x) / 2, y: (p.y + other.y) / 2 }))
        } else {
          o.look = panned(o.look, p.x - was.x, p.y - was.y)
          const took = Math.max(1, e.timeStamp - down.at)
          down.vx = 0.7 * ((p.x - was.x) / took) + 0.3 * down.vx
          down.vy = 0.7 * ((p.y - was.y) / took) + 0.3 * down.vy
          down.at = e.timeStamp
        }
        fingers.current.set(e.pointerId, p)
        ask()
      }}
      onPointerUp={(e) => {
        const o = sky.current
        const only = fingers.current.size === 1
        if (!fingers.current.delete(e.pointerId)) return
        const down = press.current
        if (!only) return
        const line = o.line
        o.line = null
        if (down.moved) {
          if (line) {
            if (universe) {
              const some = universe.worlds.filter((w) => inside(line, toView(o.look!, o.size, w)))
              if (some.length) universe.onDrawn(some.map((w) => w.id))
              return ask()
            }
            const ids = enclosed(line)
            if (ids.length) onDrawn(ids)
          } else if (!still() && e.timeStamp - down.at < 60) o.glide = { vx: down.vx, vy: down.vy }
          return ask()
        }
        const p = spot(e)
        const again =
          e.timeStamp - tapped.current.at < 320 && Math.hypot(p.x - tapped.current.x, p.y - tapped.current.y) < 24
        tapped.current = { ...p, at: again ? -1000 : e.timeStamp }
        const s = starAt(p, e.pointerType === 'mouse' ? REACH : 24)
        const theirs = named(p)
        ask()
        if (universe && !s) {
          const { world, far } = worldAt(p)
          const w = world === undefined ? undefined : byWorld.get(world)
          if (w && again && !universe.picked) aim(() => framed(around)(edgesOf([w])))
          else if (w) onGroup(w.id)
          else if (far) universe.onFar(far)
          else if (!again) onStar(null)
          else if (o.look) fly(zoomed(o.look, o.size, 2.2, nearest(p)))
          return
        }
        if (again && o.look && !picked) return s ? onOpen(s.id) : fly(zoomed(o.look, o.size, 2.2, nearest(p)))
        if (s) onStar(s.id)
        else if (theirs && theirs.kind !== 'card') onGroup(theirs.id)
        else onStar(null)
      }}
      onPointerCancel={(e) => {
        fingers.current.delete(e.pointerId)
        sky.current.line = null
        ask()
      }}
      onPointerLeave={() => {
        if (sky.current.over === null && sky.current.overWorld === null) return
        sky.current.over = sky.current.overWorld = null
        ask()
      }}
    >
      <canvas ref={canvas} aria-hidden="true" className="block size-full font-sans" />
      <span ref={swatches} hidden>
        <span className="bg-surface text-strong" />
        <span className="text-muted" />
        <span className="text-accent" />
        <span className="border border-default bg-pop font-serif" />
        <span className="bg-scrim" />
        {(
          [
            'red',
            'orange',
            'yellow',
            'lime',
            'green',
            'teal',
            'cyan',
            'blue',
            'indigo',
            'violet',
            'pink',
            'slate',
          ] as const
        ).map((h: StarHue) => (
          <span key={h} data-hue={h} className="bg-hue-solid" />
        ))}
      </span>
    </div>
  )
}

/** The colours of the person's theme, as a canvas takes them. */
function readPaint(from: HTMLElement): Paint {
  const [base, muted, accent, card, shade, ...hues] = [...from.children].map((el) => ({
    text: getComputedStyle(el).color,
    ground: getComputedStyle(el).backgroundColor,
    edge: getComputedStyle(el).borderTopColor,
    font: getComputedStyle(el).fontFamily,
    hue: (el as HTMLElement).dataset.hue,
  }))
  const dark = getComputedStyle(from).colorScheme.includes('dark')
  return {
    dark,
    card: card.ground,
    edge: card.edge,
    serif: card.font,
    shade: shade.ground,
    strong: base.text,
    ground: base.ground,
    muted: muted.text,
    accent: accent.text,
    hues: new Map(hues.map((h) => [h.hue!, h.ground])),
  }
}

const canvasOf = (w: number) => {
  const el = document.createElement('canvas')
  el.width = el.height = w
  return el
}

/** A round puff of a colour, thick in the middle and nothing at its edge. */
function puffOf(colour: string, wide: number, core = 0) {
  const el = canvasOf(wide)
  const c = el.getContext('2d')
  if (!c) return el
  c.fillStyle = colour
  c.fillRect(0, 0, wide, wide)
  // The colour stays the same to the edge and only its thickness goes: a gradient to "transparent" would turn grey.
  const r = wide / 2
  const soft = c.createRadialGradient(r, r, r * core, r, r, r)
  soft.addColorStop(0, 'black')
  soft.addColorStop(1, 'transparent')
  c.globalCompositeOperation = 'destination-in'
  c.fillStyle = soft
  c.fillRect(0, 0, wide, wide)
  return el
}

/** A star, drawn once for each colour: a disc, with a glow in the dark; what is kept has a ring around it. */
function dotOf(made: Map<string, HTMLCanvasElement>, p: Paint, hue: string, kept: boolean) {
  const key = hue + kept
  const had = made.get(key)
  if (had) return had
  const el = canvasOf(72)
  const c = el.getContext('2d')
  if (c) {
    const colour = p.hues.get(hue) ?? p.muted
    if (p.dark) {
      c.globalAlpha = 0.35
      c.drawImage(puffOf(colour, 72, 0.2), 0, 0)
      c.globalAlpha = 1
    }
    c.fillStyle = colour
    c.beginPath()
    c.arc(36, 36, kept ? 8 : 12, 0, 7)
    c.fill()
    if (kept) {
      c.strokeStyle = colour
      c.lineWidth = 3
      c.beginPath()
      c.arc(36, 36, 14, 0, 7)
      c.stroke()
    }
  }
  made.set(key, el)
  return el
}

/** How far the mist goes on the map, from its middle. */
const MIST = 1.5

/** The mist behind the stars, thicker where they are many: drawn once, small, and stretched. */
function mistOf(g: Galaxy, hues: Map<number, StarHue>, p: Paint): HTMLCanvasElement {
  const el = canvasOf(384)
  const c = el.getContext('2d')
  if (!c) return el
  const puffs = new Map<string, HTMLCanvasElement>()
  // A canvas has too few shades for thousands of faint puffs: some of the stars stand for all.
  const every = Math.max(1, Math.floor(g.stars.length / 700))
  c.globalAlpha = 0.055
  for (let i = 0; i < g.stars.length; i += every) {
    const s = g.stars[i]
    const hue = hues.get(s.id)
    if (!hue) continue
    let puff = puffs.get(hue)
    if (!puff) {
      puff = puffOf(p.hues.get(hue) ?? p.muted, 64)
      puffs.set(hue, puff)
    }
    const x = ((s.x + MIST) / (2 * MIST)) * 384
    const y = ((s.y + MIST) / (2 * MIST)) * 384
    c.drawImage(puff, x - 26, y - 26, 52, 52)
  }
  return el
}
