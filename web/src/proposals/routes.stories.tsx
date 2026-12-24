import type { Meta, StoryObj } from '@storybook/react-vite'
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { Button, Icon, SegmentedControl, type Hue } from '../ui'
import {
  close,
  large,
  newId,
  small,
  stop,
  type Bond,
  type Kept,
  type Memory,
  type Route,
  type Stop,
} from './routes-sample'

// Routes to play with ("Rotte"): a prototype to touch, not a picture. The maintainer liked the first one (a route is a
// line, and an article that contradicts turns it), found it laborious, and asked whether it holds with many articles
// (2026-12-21). So, in this one: a single field finds a route or opens it; every route is one line in a list, whose
// shape is the shape of the thinking; a long route folds between one thought and the next; and there is one article at
// a time to go on with, and one control, how far to go. All of it works on a memory of 4,000 articles.
const meta: Meta = { title: 'Proposals/routes', parameters: { layout: 'fullscreen' } }
export default meta

const hues: Hue[] = ['orange', 'violet', 'blue', 'teal', 'pink', 'lime', 'indigo', 'red', 'cyan', 'yellow', 'green']
const bonds: Record<Bond, { label: string; word: string }> = {
  supports: { label: 'conferma', word: 'Infatti' },
  deepens: { label: 'approfondisce', word: 'Più a fondo' },
  contradicts: { label: 'contraddice', word: 'Ma' },
}

/** A change that glides: the card flies to its place on the line. */
function glide(change: () => void) {
  if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return change()
  void document.startViewTransition(() => flushSync(change)).finished.catch(() => {})
}

const motion = `
@keyframes route-draw { from { stroke-dashoffset: 1 } to { stroke-dashoffset: 0 } }
@keyframes route-rise { from { opacity: 0; transform: translateY(12px) } to { opacity: 1; transform: none } }
.route-draw { stroke-dasharray: 1; animation: route-draw 400ms ease-out both }
.route-line { transition: d 250ms ease-out }
.route-rise { animation: route-rise 400ms cubic-bezier(.22,1,.36,1) both }
.route-dim { transition: opacity 250ms }
@media (prefers-reduced-motion: reduce) { .route-draw, .route-rise, .route-line { animation: none; transition: none } }
`

/** On which side of the line each stop is: an article that contradicts crosses over. */
function lanes(stops: Stop[]) {
  let right = false
  return stops.map((s) => (s.bond === 'contradicts' ? (right = !right) : right))
}

const plural = (n: number, one: string, many: string) =>
  `${n.toLocaleString('it', { useGrouping: true })} ${n === 1 ? one : many}`

/* ---- the whole ---- */

type Size = 'small' | 'large'

function Routes({ size: start = 'large', open: at, walking }: { size?: Size; open?: number; walking?: boolean }) {
  const [size, setSize] = useState<Size>(start)
  const [memory, setMemory] = useState<Memory>(() => (start === 'large' ? large() : small()))
  const [open, setOpen] = useState<number | undefined>(() => (at === undefined ? undefined : memory.routes[at].id))
  const [walk, setWalk] = useState(!!walking)
  const [undo, setUndo] = useState<{ what: string; back: Memory }>()
  const route = memory.routes.find((r) => r.id === open)

  useEffect(() => {
    if (!undo) return
    const t = setTimeout(() => setUndo(undefined), 6000)
    return () => clearTimeout(t)
  }, [undo])

  const go = (id?: number) =>
    glide(() => {
      setOpen(id)
      window.scrollTo(0, 0)
    })
  // What changed last comes first in the list.
  const change = (id: number, f: (r: Route) => Route) =>
    setMemory((m) => {
      const r = m.routes.find((x) => x.id === id)
      return r ? { ...m, routes: [f(r), ...m.routes.filter((x) => x.id !== id)] } : m
    })

  return (
    <div className="min-h-dvh bg-surface text-default">
      <style>{motion}</style>
      {!route && (
        <List
          memory={memory}
          size={size}
          onSize={(s) => {
            setSize(s)
            setMemory(s === 'large' ? large() : small())
          }}
          onOpen={go}
          onNew={(title) => {
            const id = newId()
            const hue = hues[memory.routes.length % hues.length]
            glide(() => {
              setMemory((m) => ({ ...m, routes: [{ id, hue, title, stops: [] }, ...m.routes] }))
              setOpen(id)
              window.scrollTo(0, 0)
            })
          }}
        />
      )}
      {route && (
        <RouteView
          key={route.id}
          route={route}
          memory={memory}
          onChange={(f) => change(route.id, f)}
          onRemoveStop={(id) => {
            setUndo({ what: 'Tappa tolta', back: memory })
            glide(() => change(route.id, (r) => ({ ...r, stops: r.stops.filter((s) => s.id !== id) })))
          }}
          onRemove={() => {
            setUndo({ what: 'Rotta tolta', back: memory })
            glide(() => {
              setMemory((m) => ({ ...m, routes: m.routes.filter((r) => r.id !== route.id) }))
              setOpen(undefined)
            })
          }}
          onBack={() => go()}
          onCross={go}
          onWalk={() => setWalk(true)}
        />
      )}
      {route && walk && (
        <Walk
          route={route}
          onClose={() => setWalk(false)}
          onThink={(text) => change(route.id, (r) => ({ ...r, stops: [...r.stops, stop(undefined, text)] }))}
        />
      )}
      {undo && (
        <div
          role="status"
          className="route-rise fixed top-4 left-1/2 z-tooltip flex -translate-x-1/2 items-center gap-2 rounded-card border border-default bg-pop py-1.5 pr-1.5 pl-4 text-body text-strong shadow-3"
        >
          {undo.what}
          <Button
            variant="ghost"
            size="sm"
            className="max-lg:min-h-11"
            onClick={() => {
              const back = undo.back
              setUndo(undefined)
              glide(() => setMemory(back))
            }}
          >
            <Icon name="rotate-ccw" size="sm" />
            Annulla
          </Button>
        </div>
      )}
    </div>
  )
}

/* ---- the list: one field, and a line for each route ---- */

const ROW = 64
const LANE = 9

/** The line of a route in the list: where each stop is, closer together the more there are. */
function trace(r: Route, room: number) {
  const step = Math.min(56, (room - 24) / Math.max(1, r.stops.length - 1))
  const side = lanes(r.stops)
  const at = r.stops.map((_, i) => ({ x: 12 + i * step, y: ROW / 2 + (side[i] ? LANE : -LANE) }))
  let d = at.length ? `M${at[0].x} ${at[0].y}` : ''
  for (let i = 1; i < at.length; i++) {
    const [p, q] = [at[i - 1], at[i]]
    d += p.y === q.y ? ` H${q.x}` : ` C${(p.x + q.x) / 2} ${p.y} ${(p.x + q.x) / 2} ${q.y} ${q.x} ${q.y}`
  }
  return { at, d, step }
}

function List({
  memory,
  size,
  onSize,
  onOpen,
  onNew,
}: {
  memory: Memory
  size: Size
  onSize: (s: Size) => void
  onOpen: (id: number) => void
  onNew: (title: string) => void
}) {
  const [text, setText] = useState('')
  const [lit, setLit] = useState<number>()
  const [room, setRoom] = useState(0)
  const box = useRef<HTMLDivElement>(null)
  // Crossings show where the pointer rests, not wherever it passes.
  const resting = useRef<ReturnType<typeof setTimeout>>(undefined)
  const rest = (id?: number) => {
    clearTimeout(resting.current)
    resting.current = setTimeout(() => setLit(id), id === undefined ? 0 : 200)
  }
  useEffect(() => () => clearTimeout(resting.current), [])
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const ro = new ResizeObserver(() => setRoom(el.clientWidth))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])
  const wide = room >= 860
  const from = wide ? 272 : 0
  const height = wide ? ROW : 104
  const top = wide ? 0 : 36

  const said = text.trim().toLowerCase()
  const shown = memory.routes.filter((r) => r.title.toLowerCase().includes(said))
  const exact = memory.routes.some((r) => r.title.toLowerCase() === said)
  const lines = shown.map((r) => trace(r, room - from))
  const here = shown.findIndex((r) => r.id === lit)

  // Where the lit route crosses others: the same article in both.
  const crossings =
    here < 0
      ? []
      : shown.flatMap((r, j) =>
          j === here
            ? []
            : r.stops.flatMap((s, b) => {
                const a = s.kept ? shown[here].stops.findIndex((t) => t.kept?.id === s.kept!.id) : -1
                return a < 0 ? [] : [{ row: j, a, b }]
              }),
        )
  const met = new Set(crossings.map((c) => c.row))

  return (
    <main className="mx-auto max-w-[72rem] px-5 pt-6 pb-24 lg:px-10 lg:pt-10">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-display text-strong">Rotte</h1>
        <SegmentedControl<Size>
          label="Dati di prova"
          value={size}
          onChange={onSize}
          options={[
            { id: 'small', label: '22 articoli' },
            { id: 'large', label: '4.000 articoli' },
          ]}
        />
      </header>
      <form
        className="mt-6 lg:mt-8"
        onSubmit={(e) => {
          e.preventDefault()
          if (!said) return
          if (exact) onOpen(memory.routes.find((r) => r.title.toLowerCase() === said)!.id)
          else onNew(text.trim())
        }}
      >
        <div className="flex items-center gap-3 border-b-2 border-strong pb-2 focus-within:border-focus">
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            aria-label="Cerca o apri una rotta"
            placeholder="Cucina francese, o una domanda"
            maxLength={200}
            className="min-h-11 min-w-0 flex-1 bg-transparent font-serif text-[1.5rem] text-strong outline-none placeholder:text-muted lg:text-[2rem]"
          />
          {said && !exact && (
            <Button variant="primary" type="submit" className="route-rise max-lg:min-h-11">
              Apri
            </Button>
          )}
        </div>
      </form>
      <div ref={box} className="relative mt-4" onPointerLeave={() => rest()}>
        <svg
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 z-raised size-full overflow-visible"
          fill="none"
          stroke="var(--ot-text-strong)"
          strokeWidth={2}
        >
          {crossings.map(({ row, a, b }) => {
            const p = lines[here].at[a]
            const q = lines[row].at[b]
            const [x1, y1, x2, y2] = [from + p.x, here * height + top + p.y, from + q.x, row * height + top + q.y]
            const mid = (y1 + y2) / 2
            return (
              <g key={`${row} ${b}`}>
                <path pathLength={1} className="route-draw" d={`M${x1} ${y1} C${x1} ${mid} ${x2} ${mid} ${x2} ${y2}`} />
                <circle cx={x1} cy={y1} r={6} className="fill-surface" />
                <circle cx={x2} cy={y2} r={6} className="fill-surface" />
              </g>
            )
          })}
        </svg>
        <ul>
          {shown.map((r, i) => {
            const { at, d, step } = lines[i]
            return (
              <li key={r.id} style={{ height }}>
                <button
                  type="button"
                  data-hue={r.hue}
                  onClick={() => onOpen(r.id)}
                  onPointerEnter={(e) => e.pointerType === 'mouse' && rest(r.id)}
                  onFocus={() => setLit(r.id)}
                  onBlur={() => setLit(undefined)}
                  style={{ opacity: here < 0 || i === here || met.size === 0 || met.has(i) ? 1 : 0.3 }}
                  className="route-dim relative flex size-full flex-col items-start rounded-control text-left"
                >
                  <span
                    style={wide ? { width: from - 24 } : undefined}
                    className={`${wide ? 'absolute inset-y-0 flex items-center' : 'w-full pt-3'} font-serif text-[1.125rem] text-strong`}
                  >
                    <span className="block truncate">{r.title}</span>
                  </span>
                  <svg
                    aria-hidden="true"
                    className="absolute overflow-visible"
                    style={{ left: from, top }}
                    width={Math.max(0, room - from)}
                    height={ROW}
                    fill="none"
                    stroke="var(--hue-solid)"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  >
                    <path d={d} strokeWidth={6} />
                    {at.map((p, n) =>
                      !r.stops[n].kept ? (
                        <circle
                          key={n}
                          cx={p.x}
                          cy={p.y}
                          r={Math.min(6, Math.max(4.5, step / 2))}
                          fill="var(--hue-solid)"
                        />
                      ) : step >= 16 || n === 0 ? (
                        <circle key={n} cx={p.x} cy={p.y} r={5.5} strokeWidth={3} className="fill-surface" />
                      ) : null,
                    )}
                  </svg>
                </button>
              </li>
            )
          })}
        </ul>
      </div>
    </main>
  )
}

/* ---- a route ---- */

type Point = { x: number; y: number }
type Item = { key: string; stops: Stop[]; folded: boolean; first: number }

/** What of a route is on the page: all of a short one; of a long one the thoughts, the last stops, and what was
 * unfolded. A fold ends where a thought begins. */
function fold(stops: Stop[], unfolded: Set<string>): Item[] {
  const one = (s: Stop, first: number): Item => ({ key: `s${s.id}`, stops: [s], folded: false, first })
  if (stops.length <= 8) return stops.map(one)
  const items: Item[] = []
  let run: Stop[] = []
  const end = stops.length - 3
  const flush = (next: number) => {
    if (!run.length) return
    const key = `f${run[0].id}`
    const first = next - run.length
    if (run.length < 3 || unfolded.has(key)) items.push(...run.map((s, i) => one(s, first + i)))
    else items.push({ key, stops: run, folded: true, first })
    run = []
  }
  stops.forEach((s, i) => {
    if (s.kept && i < end) return void run.push(s)
    flush(i)
    items.push(one(s, i))
  })
  return items
}

/** The kept articles not in the route, from the closest to the farthest, by the search model alone. */
function ranked(route: Route, kept: Kept[]): Kept[] {
  const inside = route.stops.flatMap((s) => (s.kept ? [s.kept] : []))
  const taken = new Set(inside.map((k) => k.id))
  const last = inside.slice(-3)
  const asked = route.title
    .toLowerCase()
    .split(/[^\p{L}\d]+/u)
    .filter((w) => w.length > 3)
    .map((w) => w.slice(0, 6))
  return kept
    .filter((k) => !taken.has(k.id))
    .map((k) => {
      const title = k.title.toLowerCase()
      const words = asked.filter((w) => title.includes(w)).length
      const near = last.reduce((n, l, i) => n + close(k.v, l.v) * (i + 1), 0) / (last.length || 1)
      return { k, n: near + words * (last.length ? 0.4 : 3) }
    })
    .sort((a, b) => b.n - a.n)
    .map((x) => x.k)
}

function RouteView({
  route,
  memory,
  onChange,
  onRemoveStop,
  onRemove,
  onBack,
  onCross,
  onWalk,
}: {
  route: Route
  memory: Memory
  onChange: (f: (r: Route) => Route) => void
  onRemoveStop: (id: number) => void
  onRemove: () => void
  onBack: () => void
  onCross: (route: number) => void
  onWalk: () => void
}) {
  const [unfolded, setUnfolded] = useState(() => new Set<string>())
  const [open, setOpen] = useState<number>()
  const [held, setHeld] = useState<number>()
  const [points, setPoints] = useState<Record<string, Point>>({})
  const box = useRef<HTMLDivElement>(null)
  const items = useMemo(() => fold(route.stops, unfolded), [route.stops, unfolded])
  const side = useMemo(() => lanes(route.stops), [route.stops])
  const elsewhere = useMemo(() => {
    const all = new Map<string, Route[]>()
    for (const r of memory.routes)
      if (r.id !== route.id) for (const s of r.stops) if (s.kept) all.set(s.kept.id, [...(all.get(s.kept.id) ?? []), r])
    return all
  }, [memory.routes, route.id])

  // The line passes where the stops really are: measured after every change of what is on the page.
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const measure = () => {
      const next: Record<string, Point> = {}
      el.querySelectorAll<HTMLElement>('[data-item]').forEach((s) => {
        next[s.dataset.item!] = { x: s.dataset.right === 'true' ? 36 : 12, y: s.offsetTop + 22 }
      })
      setPoints((was) => (JSON.stringify(was) === JSON.stringify(next) ? was : next))
    }
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [items, side, open])

  const set = (id: number, c: Partial<Stop>) =>
    onChange((r) => ({ ...r, stops: r.stops.map((s) => (s.id === id ? { ...s, ...c } : s)) }))
  const move = (id: number, to: number) =>
    onChange((r) => {
      const from = r.stops.findIndex((s) => s.id === id)
      if (to < 0 || to >= r.stops.length || to === from) return r
      const stops = [...r.stops]
      stops.splice(to, 0, ...stops.splice(from, 1))
      return { ...r, stops }
    })
  const add = (s: Stop) => {
    glide(() => onChange((r) => ({ ...r, stops: [...r.stops, s] })))
    setTimeout(() => window.scrollTo({ top: document.body.scrollHeight, behavior: 'smooth' }), 60)
  }
  /** Puts a stop on a side: across from the one before, it contradicts. */
  const cross = (i: number, right: boolean) => {
    const s = route.stops[i]
    if (i === 0 || !s.kept || right === side[i]) return
    set(s.id, { bond: right !== side[i - 1] ? 'contradicts' : undefined })
  }
  const drag = (id: number, i: number, x: number, y: number) => {
    const el = box.current
    if (!el) return
    setHeld(id)
    cross(i, x - el.getBoundingClientRect().left > 24)
    const over = items.find((it) => {
      const r = el.querySelector(`[data-item="${it.key}"]`)?.getBoundingClientRect()
      if (!r || it.first === i) return false
      // Only past the middle of the other: two of different heights would swap back and forth.
      return it.first > i ? y > r.top + r.height / 2 && y < r.bottom : y < r.top + r.height / 2 && y > r.top
    })
    if (over) move(id, over.first > i ? over.first + over.stops.length - 1 : over.first)
  }

  const down = (p: Point, q: Point) =>
    p.x === q.x
      ? `M${p.x} ${p.y} V${q.y}`
      : `M${p.x} ${p.y} C${p.x} ${(p.y + q.y) / 2} ${q.x} ${(p.y + q.y) / 2} ${q.x} ${q.y}`
  const end = items.length ? points[items[items.length - 1].key] : undefined

  return (
    <main data-hue={route.hue} className="mx-auto flex min-h-dvh max-w-[46rem] flex-col px-5 pt-3 lg:px-8">
      <div className="flex items-center justify-between">
        <Button variant="ghost" size="sm" className="-ml-2.5 max-lg:min-h-11" onClick={onBack}>
          <Icon name="arrow-left" size="sm" />
          Rotte
        </Button>
        <div className="-mr-2 flex">
          {route.stops.length > 1 && (
            <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={onWalk}>
              <Icon name="play" size="sm" />
              Percorri
            </Button>
          )}
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
            aria-label="Togli la rotta"
            data-tip="Togli la rotta"
            onClick={onRemove}
          >
            <Icon name="x" />
          </Button>
        </div>
      </div>
      <textarea
        value={route.title}
        onChange={(e) => {
          const title = e.target.value.replace(/\n/g, ' ')
          onChange((r) => ({ ...r, title }))
        }}
        onKeyDown={(e) => {
          if (e.key !== 'Enter') return
          e.preventDefault()
          e.currentTarget.blur()
        }}
        aria-label="Titolo della rotta"
        rows={1}
        maxLength={200}
        className="mt-4 field-sizing-content w-full shrink-0 resize-none rounded-control bg-transparent font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong outline-none lg:mt-6 lg:text-[2.75rem]"
      />

      <div ref={box} className="relative mt-6 pb-8">
        <svg
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 size-full overflow-visible"
          fill="none"
          stroke="var(--hue-solid)"
          strokeWidth={6}
          strokeLinecap="round"
        >
          {items.slice(1).map((it, i) => {
            const [p, q] = [points[items[i].key], points[it.key]]
            return p && q && <path key={it.key} className="route-line" d={down(p, q)} />
          })}
          {end && <path d={`M${end.x} ${end.y} V${end.y + 400}`} strokeWidth={4} strokeDasharray="1 10" />}
        </svg>
        <ol className="relative">
          {items.map((it) => {
            const s = it.stops[0]
            const i = it.first
            const last = i + it.stops.length - 1
            if (it.folded)
              return (
                <li key={it.key} data-item={it.key} data-right={side[last]} className="pl-16">
                  <button
                    type="button"
                    onClick={() => glide(() => setUnfolded(new Set(unfolded).add(it.key)))}
                    className="flex min-h-11 items-center gap-2 text-meta text-muted hover:text-strong"
                  >
                    <Knot x={side[last] ? 36 : 12} />
                    {plural(it.stops.length, 'tappa', 'tappe')}
                  </button>
                </li>
              )
            return (
              <StopRow
                key={it.key}
                item={it.key}
                stop={s}
                right={side[i]}
                open={open === s.id}
                held={held === s.id}
                crossings={s.kept ? (elsewhere.get(s.kept.id) ?? []) : []}
                onOpen={(on) => setOpen(on ? s.id : undefined)}
                onSet={(c) => set(s.id, c)}
                onRemove={() => onRemoveStop(s.id)}
                onCross={onCross}
                onKey={(key) => {
                  if (key === 'ArrowUp') glide(() => move(s.id, i - 1))
                  if (key === 'ArrowDown') glide(() => move(s.id, i + 1))
                  if (key === 'ArrowLeft') cross(i, false)
                  if (key === 'ArrowRight') cross(i, true)
                }}
                onDrag={(x, y) => drag(s.id, i, x, y)}
                onDrop={() => setHeld(undefined)}
              />
            )
          })}
        </ol>
      </div>
      <Onward
        route={route}
        kept={memory.kept}
        onAdd={(k) => add(stop(k))}
        onThink={(text) => add(stop(undefined, text))}
      />
    </main>
  )
}

/** Stops folded together on the line. */
function Knot({ x }: { x: number }) {
  return (
    <span
      aria-hidden="true"
      style={{ left: x - 7 }}
      className="absolute flex flex-col gap-[3px] rounded-full bg-surface px-1 py-1"
    >
      {[0, 1, 2].map((n) => (
        <span key={n} className="size-1.5 rounded-full bg-hue-solid" />
      ))}
    </span>
  )
}

function StopRow({
  item,
  stop: s,
  right,
  open,
  held,
  crossings,
  onOpen,
  onSet,
  onRemove,
  onCross,
  onKey,
  onDrag,
  onDrop,
}: {
  item: string
  stop: Stop
  right: boolean
  open: boolean
  held: boolean
  crossings: Route[]
  onOpen: (on: boolean) => void
  onSet: (c: Partial<Stop>) => void
  onRemove: () => void
  onCross: (route: number) => void
  onKey: (key: string) => void
  /** The pointer, while the stop is dragged. */
  onDrag: (x: number, y: number) => void
  onDrop: () => void
}) {
  const k = s.kept
  const from = useRef<Point>(undefined)
  const moved = useRef(false)
  const drop = () => {
    from.current = undefined
    onDrop()
  }
  return (
    <li
      data-item={item}
      data-right={right}
      style={{ viewTransitionName: k ? `k-${k.id}` : `t-${s.id}` }}
      className={`relative pl-16 ${held ? 'z-raised' : ''}`}
    >
      {/* The stop itself is the handle: up and down moves it, across the line makes it contradict. */}
      <button
        type="button"
        aria-label={`Sposta «${k?.title ?? s.text}» con le frecce o trascinando`}
        style={{ left: (right ? 36 : 12) - 22, transition: 'left 250ms ease-out' }}
        className="absolute top-0 z-raised flex size-11 cursor-grab touch-none items-center justify-center rounded-full active:cursor-grabbing"
        onPointerDown={(e) => {
          from.current = { x: e.clientX, y: e.clientY }
          moved.current = false
          e.currentTarget.setPointerCapture(e.pointerId)
        }}
        onPointerMove={(e) => {
          if (!from.current) return
          if (Math.hypot(e.clientX - from.current.x, e.clientY - from.current.y) > 6) moved.current = true
          if (moved.current) onDrag(e.clientX, e.clientY)
        }}
        onPointerUp={drop}
        onPointerCancel={drop}
        onClick={() => !moved.current && onOpen(!open)}
        onKeyDown={(e) => {
          if (!e.key.startsWith('Arrow')) return
          e.preventDefault()
          onKey(e.key)
        }}
      >
        <span
          style={{ borderColor: 'var(--hue-solid)' }}
          className={`rounded-full border-4 transition hover:scale-125 ${k ? 'size-5 bg-surface' : 'size-4 bg-hue-solid'} ${held ? 'scale-150' : ''}`}
        />
      </button>
      <div
        className={`rounded-popover transition ${held || open ? '-mx-3 bg-pop px-3 shadow-2' : ''} ${open ? 'mb-3 pb-4' : ''}`}
      >
        <button
          type="button"
          onClick={() => onOpen(!open)}
          aria-expanded={open}
          className="block min-h-11 w-full py-2.5 text-left"
        >
          {k ? (
            <>
              <span className="flex items-baseline gap-2">
                <span className="min-w-0 text-title text-strong">{k.title}</span>
                {crossings.map((r) => (
                  <span
                    key={r.id}
                    data-hue={r.hue}
                    data-tip={r.title}
                    className="size-2 shrink-0 rounded-full bg-hue-solid"
                  />
                ))}
              </span>
              {(s.text || k.quote) && (
                <span
                  className={`mt-0.5 block font-serif text-[1.0625rem] leading-[1.45] ${s.text ? 'text-hue italic' : 'text-default'}`}
                >
                  {s.text || k.quote}
                </span>
              )}
            </>
          ) : (
            <span className="block font-serif text-[1.375rem] leading-[1.35] text-hue italic">{s.text}</span>
          )}
        </button>
        {open && (
          <div className="route-rise flex flex-col gap-3">
            {k && s.text && k.quote && <p className="font-serif text-[1.0625rem] text-default">{k.quote}</p>}
            {k && (
              <div role="group" aria-label="Che cosa porta alla rotta" className="flex flex-wrap gap-2">
                {(Object.keys(bonds) as Bond[]).map((b) => (
                  <button
                    key={b}
                    type="button"
                    aria-pressed={s.bond === b}
                    onClick={() => onSet({ bond: s.bond === b ? undefined : b })}
                    className={`min-h-9 rounded-full border px-3 text-meta font-medium max-lg:min-h-11 ${
                      s.bond === b
                        ? 'border-transparent bg-hue-soft text-hue'
                        : 'border-default text-default hover:bg-hover'
                    }`}
                  >
                    {bonds[b].label}
                  </button>
                ))}
              </div>
            )}
            <input
              value={s.text}
              onChange={(e) => onSet({ text: e.target.value })}
              onKeyDown={(e) => e.key === 'Enter' && onOpen(false)}
              aria-label={k ? 'Perché?' : 'Il pensiero'}
              placeholder={k ? 'Perché?' : ''}
              className="ui-input max-lg:min-h-11"
            />
            {crossings.map((r) => (
              <button
                key={r.id}
                type="button"
                data-hue={r.hue}
                onClick={() => onCross(r.id)}
                className="flex min-h-9 items-center gap-3 text-left text-body text-strong hover:underline max-lg:min-h-11"
              >
                <span className="h-1.5 w-6 shrink-0 rounded-full bg-hue-solid" />
                {r.title}
              </button>
            ))}
            <div className="flex items-center justify-between">
              <span className="text-meta text-muted">{k?.source}</span>
              <Button variant="ghost" size="sm" className="-mr-2 max-lg:min-h-11" onClick={onRemove}>
                Togli
              </Button>
            </div>
          </div>
        )}
      </div>
    </li>
  )
}

/** Going on: one kept article at a time, and how far from here to look for it. */
function Onward({
  route,
  kept,
  onAdd,
  onThink,
}: {
  route: Route
  kept: Kept[]
  onAdd: (k: Kept) => void
  onThink: (text: string) => void
}) {
  const [far, setFar] = useState(0)
  const [thought, setThought] = useState<string>()
  const all = useMemo(() => ranked(route, kept), [route, kept])
  // Finer near the start: the first tenth of the way is a handful of articles, not hundreds.
  const k = all[Math.min(all.length - 1, Math.round((all.length - 1) * (far / 100) ** 3 + Math.min(far, 12) / 2))]
  return (
    <div className="sticky bottom-0 z-sticky mt-auto bg-surface pt-1 pb-[calc(1rem+env(safe-area-inset-bottom))] lg:pb-6">
      <form
        onSubmit={(e) => {
          e.preventDefault()
          if (thought === undefined) return k && onAdd(k)
          if (thought.trim()) onThink(thought.trim())
          setThought(undefined)
        }}
        style={{ borderColor: 'var(--hue-solid)' }}
        className="rounded-popover border-2 bg-surface p-4 shadow-3 lg:p-5"
      >
        {thought !== undefined ? (
          <>
            <textarea
              autoFocus
              value={thought}
              onChange={(e) => setThought(e.target.value)}
              aria-label="Cosa pensi, adesso?"
              placeholder="Cosa pensi, adesso?"
              rows={2}
              className="field-sizing-content min-h-24 w-full resize-none bg-transparent font-serif text-[1.375rem] leading-[1.35] text-strong outline-none placeholder:text-muted"
            />
            <div className="mt-2 flex justify-end gap-2">
              <Button variant="ghost" className="max-lg:min-h-11" onClick={() => setThought(undefined)}>
                Annulla
              </Button>
              <Button variant="primary" type="submit" disabled={!thought.trim()} className="max-lg:min-h-11">
                Aggiungi
              </Button>
            </div>
          </>
        ) : (
          <>
            {k && (
              <div
                aria-live="polite"
                className="flex h-[5.75rem] flex-col justify-start overflow-hidden"
                style={{ viewTransitionName: `k-${k.id}` }}
              >
                <p className="line-clamp-2 font-serif text-[1.25rem] leading-[1.3] text-strong lg:text-[1.375rem]">
                  {k.title}
                </p>
                <p className="mt-1.5 line-clamp-2 text-body text-muted">{k.quote ?? k.source}</p>
              </div>
            )}
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
              <label className="flex min-h-11 min-w-0 flex-1 basis-56 items-center gap-3 text-meta text-muted">
                Vicino
                <input
                  type="range"
                  min={0}
                  max={100}
                  value={far}
                  onChange={(e) => setFar(Number(e.target.value))}
                  aria-label="Quanto lontano andare"
                  style={{ accentColor: 'var(--hue-solid)' }}
                  className="h-11 min-w-0 flex-1 cursor-grab touch-none active:cursor-grabbing"
                />
                Lontano
              </label>
              <span className="ml-auto flex gap-2">
                <Button
                  variant="ghost"
                  className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
                  aria-label="Scrivi un pensiero"
                  data-tip="Scrivi un pensiero"
                  onClick={() => setThought('')}
                >
                  <Icon name="pencil" />
                </Button>
                <Button variant="primary" type="submit" disabled={!k} className="max-lg:min-h-11">
                  <Icon name="plus" size="sm" />
                  Aggiungi
                </Button>
              </span>
            </div>
          </>
        )}
      </form>
    </div>
  )
}

/* ---- walking a route: one stop at a time ---- */

function Walk({ route, onClose, onThink }: { route: Route; onClose: () => void; onThink: (text: string) => void }) {
  // Of a long route, what counts: the thoughts, what turned it, what the person highlighted or explained last.
  const [all, setAll] = useState(false)
  const [walked] = useState(route.stops)
  const short = useMemo(
    () =>
      walked.length <= 12 ? walked : walked.filter((s, i) => !s.kept || s.bond === 'contradicts' || s.text || i === 0),
    [walked],
  )
  const stops = all ? walked : short
  const [i, setI] = useState(0)
  const [text, setText] = useState('')
  const box = useRef<HTMLDivElement>(null)
  const touch = useRef<number>(undefined)
  const s = stops[i]
  const to = (n: number) => setI(Math.max(0, Math.min(stops.length, n)))
  useEffect(() => box.current?.focus(), [])
  const lead = i === 0 ? '' : !s ? '' : !s.kept ? 'Allora ho pensato' : s.bond ? bonds[s.bond].word : 'Poi'

  return (
    <div
      ref={box}
      role="dialog"
      aria-modal="true"
      aria-label={route.title}
      tabIndex={-1}
      data-hue={route.hue}
      onKeyDown={(e) => {
        if (e.key === 'Escape') return onClose()
        if (['TEXTAREA', 'INPUT'].includes((e.target as HTMLElement).tagName)) return
        if (e.key === 'ArrowRight') to(i + 1)
        if (e.key === 'ArrowLeft') to(i - 1)
      }}
      onTouchStart={(e) => {
        touch.current = (e.target as HTMLElement).tagName === 'INPUT' ? undefined : e.touches[0].clientX
      }}
      onTouchEnd={(e) => {
        if (touch.current === undefined) return
        const d = e.changedTouches[0].clientX - touch.current
        if (Math.abs(d) > 50) to(i + (d < 0 ? 1 : -1))
      }}
      className="fixed inset-0 z-overlay flex flex-col bg-hue-soft text-strong outline-none"
    >
      <div className="flex items-center justify-between gap-3 px-5 pt-[calc(1rem+env(safe-area-inset-top))] lg:px-10 lg:pt-8">
        <p className="truncate text-body font-medium text-hue">{route.title}</p>
        <Button
          variant="ghost"
          className="ui-btn--icon min-h-11 min-w-11 shrink-0 text-hue"
          aria-label="Chiudi"
          onClick={onClose}
        >
          <Icon name="x" />
        </Button>
      </div>
      <div
        key={s?.id ?? 'end'}
        aria-live="polite"
        className="route-rise mx-auto flex w-full max-w-[52rem] flex-1 flex-col justify-center overflow-y-auto px-5 py-6 lg:px-10"
      >
        {s ? (
          <>
            {lead && <p className="font-serif text-[1.5rem] text-hue italic lg:text-[2rem]">{lead}</p>}
            <p className="mt-2 font-serif text-[1.875rem] leading-[1.2] tracking-[-0.01em] text-balance lg:text-[3.25rem] lg:leading-[1.12]">
              {s.kept ? (s.kept.quote ?? s.kept.title) : s.text}
            </p>
            {s.kept && <p className="mt-6 text-prose text-default">{s.kept.quote ? s.kept.title : s.kept.source}</p>}
            {s.kept && s.text && (
              <p className="mt-4 max-w-[36rem] font-serif text-[1.25rem] text-hue italic">{s.text}</p>
            )}
          </>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault()
              if (text.trim()) onThink(text.trim())
              onClose()
            }}
          >
            <textarea
              autoFocus
              value={text}
              onChange={(e) => setText(e.target.value)}
              aria-label="E adesso, cosa pensi?"
              placeholder="E adesso, cosa pensi?"
              rows={1}
              className="field-sizing-content w-full resize-none bg-transparent font-serif text-[1.875rem] leading-[1.2] outline-none placeholder:text-muted lg:text-[3.25rem]"
            />
            <Button variant="primary" size="lg" type="submit" className="mt-6">
              {text.trim() ? 'Aggiungi alla rotta' : 'Fine'}
            </Button>
          </form>
        )}
      </div>
      <div className="mx-auto w-full max-w-[52rem] px-5 pb-[calc(1.25rem+env(safe-area-inset-bottom))] lg:px-10 lg:pb-10">
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            className="ui-btn--icon -ml-3 min-h-11 min-w-11 text-hue"
            aria-label="Tappa prima"
            disabled={i === 0}
            onClick={() => to(i - 1)}
          >
            <Icon name="arrow-left" />
          </Button>
          <input
            type="range"
            min={0}
            max={stops.length}
            value={i}
            onChange={(e) => to(Number(e.target.value))}
            aria-label="Tappa"
            style={{ accentColor: 'var(--hue-solid)' }}
            className="h-11 min-w-0 flex-1 cursor-pointer"
          />
          <Button
            variant="ghost"
            className="ui-btn--icon -mr-3 min-h-11 min-w-11 text-hue"
            aria-label="Tappa dopo"
            disabled={i === stops.length}
            onClick={() => to(i + 1)}
          >
            <Icon name="arrow-right" />
          </Button>
        </div>
        {short.length < walked.length && (
          <Button
            variant="link"
            className="min-h-11 text-hue"
            onClick={() => {
              const here = s ? (all ? short : walked).findIndex((x) => x.id === s.id) : 0
              setAll(!all)
              setI(Math.max(0, here))
            }}
          >
            {all ? `Solo le ${short.length} che contano` : `Tutte le ${walked.length} tappe`}
          </Button>
        )}
      </div>
    </div>
  )
}

export const Tante: StoryObj = { name: 'Trenta rotte', render: () => <Routes /> }
export const Poche: StoryObj = { name: 'Tre rotte', render: () => <Routes size="small" /> }
export const Lunga: StoryObj = { name: 'Una rotta di 80 tappe', render: () => <Routes open={0} /> }
export const Corta: StoryObj = { name: 'Una rotta corta', render: () => <Routes size="small" open={0} /> }
export const Percorri: StoryObj = { name: 'Percorri', render: () => <Routes open={0} walking /> }
