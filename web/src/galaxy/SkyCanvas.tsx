import { useEffect, useImperativeHandle, useMemo, useRef, type Ref } from 'react'
import type { Galaxy, GalaxyStar } from '../api'
import {
  all,
  around,
  between,
  fitted,
  huesOf,
  isShown,
  middles,
  nameOf,
  panned,
  sizeOf,
  toView,
  under,
  whole,
  zoomed,
  type Label,
  type Look,
  type Shown,
  type Size,
  type StarHue,
} from './sky'

export type SkyHandle = {
  flyTo: (stars: { x: number; y: number }[]) => void
  zoom: (times: number) => void
  whole: () => void
}

/** Where the look was, for when the person comes back from an article. */
let lastLook: Look | null = null
/** The stars take their places once, the first time the map is seen. */
let entered = false

type Paint = { hues: Map<string, string>; strong: string; muted: string; ground: string; accent: string; dark: boolean }

const REACH = 14
const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches

/** The map itself: a canvas to drag, zoom and touch. What it shows is also in the lists beside it, which the keyboard
 * and a screen reader use; focused, it moves with the arrows, + and −. */
export function SkyCanvas({
  galaxy,
  shown,
  lit,
  theme,
  star,
  label,
  onStar,
  onTheme,
  ref,
}: {
  galaxy: Galaxy
  shown: Shown
  /** What a search found: the rest is dimmed. */
  lit: Set<number> | null
  /** The chosen theme and the chosen star. */
  theme: number | null
  star: number | null
  label: string
  onStar: (id: number | null) => void
  onTheme: (id: number) => void
  ref?: Ref<SkyHandle>
}) {
  const box = useRef<HTMLDivElement>(null)
  const canvas = useRef<HTMLCanvasElement>(null)
  const swatches = useRef<HTMLSpanElement>(null)
  const at = useMemo(() => middles(galaxy), [galaxy])
  const hues = useMemo(() => huesOf(galaxy, at), [galaxy, at])
  const byId = useMemo(() => new Map(galaxy.stars.map((s) => [s.id, s])), [galaxy])
  // The faint first and the kept last, so that what matters is on top.
  const ordered = useMemo(() => {
    const rank = (s: GalaxyStar) => (s.kept ? 2 : s.read ? 0 : 1)
    return [...galaxy.stars].sort((a, b) => rank(a) - rank(b))
  }, [galaxy])

  const can = (s: GalaxyStar) =>
    isShown(s, shown) && (!lit || lit.has(s.id)) && (theme === null || s.theme === theme || s.part === theme)

  // What the drawing reads: kept out of React, which has nothing to do sixty times a second.
  const sky = useRef({
    look: null as Look | null,
    size: { w: 0, h: 0 } as Size,
    paint: null as Paint | null,
    dots: new Map<string, HTMLCanvasElement>(),
    mist: null as HTMLCanvasElement | null,
    labels: [] as Label[],
    over: null as number | null,
    frame: 0,
    flight: null as null | { from: Look; to: Look; start: number; took: number },
    glide: null as null | { vx: number; vy: number },
    enter: 0,
    draw: () => {},
  })

  useEffect(() => {
    const o = sky.current
    o.mist = null
    o.draw = () => {
      if (!canvas.current || !swatches.current || o.size.w === 0) return
      o.look ??= lastLook ?? all(galaxy.stars, o.size)
      if (!o.paint) {
        o.paint = readPaint(swatches.current)
        o.dots.clear()
        o.mist = null
      }
      o.mist ??= mistOf(galaxy, hues, o.paint)
      paint(canvas.current, o.look, o.size, o.paint)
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
      const quiet = lit !== null || theme !== null || shown !== 'all'

      const corner = toView(look, size, { x: -MIST, y: -MIST })
      c.globalAlpha = (quiet ? 0.45 : 1) * (p.dark ? 1 : 0.4) * Math.max(0.35, Math.min(1, near ** -0.5)) * grown
      c.drawImage(o.mist!, corner.x, corner.y, 2 * MIST * look.zoom, 2 * MIST * look.zoom)

      const chosen = star === null ? undefined : byId.get(star)
      const close = chosen ? chosen.near.map((id) => byId.get(id)).filter((s) => s !== undefined) : []
      if (chosen) {
        const from = toView(look, size, chosen)
        c.globalAlpha = 0.7
        c.strokeStyle = p.accent
        c.lineWidth = 1.25
        c.beginPath()
        for (const s of close) {
          const to = toView(look, size, s)
          c.moveTo(from.x, from.y)
          c.lineTo(to.x, to.y)
        }
        c.stroke()
      }

      const pull = 0.55 + 0.45 * grown
      const inView: { s: GalaxyStar; x: number; y: number }[] = []
      for (const s of ordered) {
        const x = (s.x * pull - look.x) * look.zoom + size.w / 2
        const y = (s.y * pull - look.y) * look.zoom + size.h / 2
        if (x < -20 || y < -20 || x > size.w + 20 || y > size.h + 20) continue
        const on = can(s) || s === chosen || close.includes(s)
        c.globalAlpha = (on ? (s.read && !s.kept ? 0.62 : 1) : p.dark ? 0.13 : 0.16) * grown
        const across = sizeOf(s, near) * (size.w < 640 ? 0.8 : 1) * (lit?.has(s.id) ? 1.5 : 1)
        const dot = dotOf(o.dots, p, hues.get(s.theme) ?? 'slate', !!s.kept)
        // The sprite is wider than its star, for the glow.
        c.drawImage(dot, x - across * 1.5, y - across * 1.5, across * 3, across * 3)
        if (on) inView.push({ s, x, y })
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
      ring(chosen, 2)
      ring(o.over === null ? undefined : byId.get(o.over), 1.5)

      if (grown < 1) return
      c.textAlign = 'center'
      c.textBaseline = 'middle'
      c.lineJoin = 'round'
      const write = (text: string, x: number, y: number, font: string, colour: string) => {
        c.font = font
        c.strokeStyle = p.ground
        c.lineWidth = 4
        c.strokeText(text, x, y)
        c.fillStyle = colour
        c.fillText(text, x, y)
      }
      const family = getComputedStyle(el).fontFamily
      const large = `600 ${size.w < 640 ? 13 : 14}px ${family}`
      const small = `500 12px ${family}`
      const wanted: Label[] = []
      const add = (kind: 'theme' | 'part', font: string) => {
        c.font = font
        for (const t of [...galaxy.themes].sort((a, b) => b.articles - a.articles)) {
          const middle = at.get(t.id)
          if (!middle || t.parent < 0 !== (kind === 'theme') || t.names.length === 0) continue
          if (theme !== null && t.id !== theme && t.parent !== theme) continue
          if (kind === 'part' && near < 2 && t.parent !== theme) continue
          if (kind === 'theme' && near > 9) continue
          const text = nameOf(t)
          const v = toView(look, size, middle)
          wanted.push({ text, ...v, w: c.measureText(text).width, h: 16, id: t.id, kind })
        }
      }
      // With an article chosen, the names are of what is around it.
      if (!lit && !chosen) {
        add('theme', large)
        add('part', small)
      }
      // Close enough to tell the stars apart, their titles: of the chosen one and its closest first.
      const titled = chosen
        ? inView.filter((v) => v.s === chosen || (size.w >= 640 && close.includes(v.s)))
        : inView.length <= 60 || lit
          ? [...inView].reverse().slice(0, 60)
          : []
      if (o.over !== null && !titled.some((v) => v.s.id === o.over)) {
        const v = inView.find((i) => i.s.id === o.over)
        if (v) titled.unshift(v)
      }
      c.font = small
      const names = titled
        .sort(
          (a, b) =>
            Number(b.s.id === o.over) - Number(a.s.id === o.over) || Number(b.s === chosen) - Number(a.s === chosen),
        )
        .map(({ s, x, y }): Label => {
          const text = cut(c, s.title, size.w < 640 ? 170 : 260)
          return {
            text,
            x,
            y: y + sizeOf(s, near) / 2 + (s === chosen ? 23 : 14),
            w: c.measureText(text).width,
            h: 15,
            id: s.id,
            kind: 'title',
          }
        })
      // The chosen star is not covered: its place is taken first, by a name of nothing.
      const mine = chosen && inView.find((v) => v.s === chosen)
      if (mine) names.unshift({ text: '', x: mine.x, y: mine.y, w: 12, h: 12, id: 0, kind: 'title' })
      // The title under the pointer first, then the themes, then the other titles.
      const first = (o.over === null ? 0 : 1) + (mine ? 1 : 0)
      const placed = fitted([...names.slice(0, first), ...wanted, ...names.slice(first)], size, size.w < 640 ? 10 : 6)
      for (const l of placed)
        write(l.text, l.x, l.y, l.kind === 'theme' ? large : small, l.kind === 'part' ? p.muted : p.strong)
      o.labels = placed.filter((l) => l.kind !== 'title')
    }
  })

  /** Asks for a frame: one is drawn for however many changes, and another while something moves. */
  function ask() {
    const o = sky.current
    if (o.frame) return
    o.frame = requestAnimationFrame((now) => {
      o.frame = 0
      if (o.flight) {
        const t = Math.min(1, (now - o.flight.start) / o.flight.took)
        o.look = between(o.flight.from, o.flight.to, 1 - (1 - t) ** 3)
        if (t === 1) o.flight = null
      } else if (o.glide && o.look) {
        o.look = panned(o.look, o.glide.vx * 16, o.glide.vy * 16)
        o.glide = { vx: o.glide.vx * 0.92, vy: o.glide.vy * 0.92 }
        if (Math.hypot(o.glide.vx, o.glide.vy) < 0.02) o.glide = null
      }
      if (o.enter < 1) {
        o.enter = entered || still() ? 1 : Math.min(1, o.enter + 0.03)
        if (o.enter === 1) entered = true
      }
      o.draw()
      if (o.look) lastLook = o.look
      if (o.flight || o.glide || o.enter < 1) ask()
    })
  }

  function fly(to: Look) {
    const o = sky.current
    o.glide = null
    if (!o.look || still()) {
      o.look = to
      o.flight = null
    } else o.flight = { from: o.look, to, start: performance.now(), took: 650 }
    ask()
  }

  useImperativeHandle(ref, () => ({
    flyTo: (stars) => fly(around(stars, sky.current.size)),
    zoom: (times) => sky.current.look && fly(zoomed(sky.current.look, sky.current.size, times)),
    whole: () => fly(all(galaxy.stars, sky.current.size)),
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
    void document.fonts?.ready.then(ask)

    const wheel = (e: WheelEvent) => {
      e.preventDefault()
      if (!o.look) return
      const r = el.getBoundingClientRect()
      const step = e.deltaMode === 1 ? e.deltaY * 16 : e.deltaY
      o.flight = o.glide = null
      o.look = zoomed(o.look, o.size, Math.exp(-step * (e.ctrlKey ? 0.01 : 0.002)), {
        x: e.clientX - r.left,
        y: e.clientY - r.top,
      })
      ask()
    }
    el.addEventListener('wheel', wheel, { passive: false })
    return () => {
      sized.disconnect()
      themed.disconnect()
      dark.removeEventListener('change', repaint)
      el.removeEventListener('wheel', wheel)
      cancelAnimationFrame(o.frame)
      o.frame = 0
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // One finger or the mouse moves the map, two zoom it, a touch without moving chooses.
  const fingers = useRef(new Map<number, { x: number; y: number }>())
  const press = useRef({ x: 0, y: 0, moved: false, at: 0, vx: 0, vy: 0 })
  const spot = (e: { clientX: number; clientY: number }) => {
    const r = box.current!.getBoundingClientRect()
    return { x: e.clientX - r.left, y: e.clientY - r.top }
  }
  const found = (p: { x: number; y: number }, reach: number) => {
    const o = sky.current
    return o.look ? under(galaxy.stars, o.look, o.size, p, reach, can) : undefined
  }
  const named = (p: { x: number; y: number }) =>
    sky.current.labels.find((l) => Math.abs(l.x - p.x) < l.w / 2 + 6 && Math.abs(l.y - p.y) < l.h / 2 + 5)

  return (
    <div
      ref={box}
      role="group"
      tabIndex={0}
      aria-label={label}
      className="absolute inset-0 cursor-grab touch-none overflow-hidden outline-none select-none focus-visible:ring-2 focus-visible:ring-focus focus-visible:ring-inset active:cursor-grabbing"
      onKeyDown={(e) => {
        const o = sky.current
        if (!o.look || e.metaKey || e.ctrlKey || e.altKey) return
        const by: Record<string, [number, number]> = {
          ArrowLeft: [80, 0],
          ArrowRight: [-80, 0],
          ArrowUp: [0, 80],
          ArrowDown: [0, -80],
        }
        if (by[e.key]) o.look = panned(o.look, ...by[e.key])
        else if (e.key === '+' || e.key === '=') return fly(zoomed(o.look, o.size, 1.6))
        else if (e.key === '-') return fly(zoomed(o.look, o.size, 1 / 1.6))
        else if (e.key === '0') return fly(all(galaxy.stars, o.size))
        else return
        e.preventDefault()
        ask()
      }}
      onPointerDown={(e) => {
        const p = spot(e)
        const o = sky.current
        o.flight = o.glide = null
        fingers.current.set(e.pointerId, p)
        if (fingers.current.size === 1) press.current = { ...p, moved: false, at: e.timeStamp, vx: 0, vy: 0 }
        else press.current.moved = true
        e.currentTarget.setPointerCapture?.(e.pointerId)
      }}
      onPointerMove={(e) => {
        const o = sky.current
        const p = spot(e)
        const was = fingers.current.get(e.pointerId)
        if (!was) {
          if (e.pointerType !== 'mouse') return
          const over = found(p, REACH)?.id ?? null
          box.current!.style.cursor = over !== null || named(p) ? 'pointer' : ''
          if (over !== o.over) {
            o.over = over
            ask()
          }
          return
        }
        if (!o.look) return
        const down = press.current
        if (!down.moved && Math.hypot(p.x - down.x, p.y - down.y) < 5) return
        down.moved = true
        const other = [...fingers.current].find(([id]) => id !== e.pointerId)?.[1]
        if (other) {
          const before = Math.hypot(was.x - other.x, was.y - other.y)
          const after = Math.hypot(p.x - other.x, p.y - other.y)
          o.look = panned(o.look, (p.x - was.x) / 2, (p.y - was.y) / 2)
          if (before > 0)
            o.look = zoomed(o.look, o.size, after / before, { x: (p.x + other.x) / 2, y: (p.y + other.y) / 2 })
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
        const only = fingers.current.size === 1
        fingers.current.delete(e.pointerId)
        const down = press.current
        if (!only) return
        if (down.moved) {
          if (!still() && e.timeStamp - down.at < 60) sky.current.glide = { vx: down.vx, vy: down.vy }
          return ask()
        }
        const p = spot(e)
        const theirs = named(p)
        const star = found(p, e.pointerType === 'mouse' ? REACH : 24)
        if (star && !(theirs && !found(p, 6))) onStar(star.id)
        else if (theirs) onTheme(theirs.id)
        else onStar(null)
      }}
      onPointerCancel={(e) => fingers.current.delete(e.pointerId)}
      onPointerLeave={() => {
        if (sky.current.over === null) return
        sky.current.over = null
        ask()
      }}
      onDoubleClick={(e) => {
        const o = sky.current
        if (o.look && !found(spot(e), REACH)) fly(zoomed(o.look, o.size, 2.2, spot(e)))
      }}
    >
      <canvas ref={canvas} aria-hidden="true" className="block size-full font-sans" />
      <span ref={swatches} hidden>
        <span className="bg-surface text-strong" />
        <span className="text-muted" />
        <span className="text-accent" />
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
  const [base, muted, accent, ...hues] = [...from.children].map((el) => ({
    text: getComputedStyle(el).color,
    ground: getComputedStyle(el).backgroundColor,
    hue: (el as HTMLElement).dataset.hue,
  }))
  const dark = getComputedStyle(from).colorScheme.includes('dark')
  return {
    dark,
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
    const hue = hues.get(s.theme) ?? 'slate'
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

function cut(c: CanvasRenderingContext2D, text: string, most: number) {
  if (c.measureText(text).width <= most) return text
  let n = Math.floor((text.length * most) / c.measureText(text).width)
  while (n > 1 && c.measureText(text.slice(0, n) + '…').width > most) n--
  return text.slice(0, n).trimEnd() + '…'
}
