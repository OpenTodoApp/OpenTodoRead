import {
  useCallback,
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type PointerEvent as Press,
  type Ref,
} from 'react'
import type { CardChange, NoteHue, Table, TableCard, TableChange, TableLink } from '../api'
import type { Words } from '../i18n/words'
import { TYPING } from '../keys/press'
import { MOD } from '../keys/shortcuts'
import { Button, Icon } from '../ui'
import { CardFace } from './CardFace'
import {
  around,
  FAR,
  NEAR,
  fitted,
  free,
  heard,
  hits,
  lineOf,
  linkOf,
  nameOf,
  short,
  newID,
  onTable,
  own,
  toward,
  WIDE,
  zoomed,
  type Box,
  type Look,
  type Point,
} from './cards'

/** What the page asks of the space. */
export type SpaceHandle = {
  /** Moves the eye so that these cards are in view, or all of them. */
  see: (ids?: string[], gently?: boolean) => void
  zoom: (times: number) => void
  /** The point of the table in the middle of the window, or under a point of the screen when it is over the table. */
  at: (x?: number, y?: number) => Point | undefined
  /** A new note or heading in the middle, or at a point, to be written at once. */
  write: (kind: 'note' | 'heading', at?: Point) => void
  edit: (id: string) => void
  /** Moves the eye just enough to have a card in view. */
  show: (id: string) => void
  /** Waits for the card that is pressed next, to tie it to this one. */
  tie: (from: string) => void
  /** The cards go to their new places in sight of the person. */
  settle: () => void
  heights: () => Record<string, number>
}

type Gesture =
  | { kind: 'pan'; look: Look; tap?: string }
  | { kind: 'cards'; ids: string[]; tap: string }
  | { kind: 'lasso'; with: string[] }
  | { kind: 'link'; from: string }
  | { kind: 'pinch'; look: Look; apart: number; middle: Point }

type Size = { w: number; h: number }
/** How large a card is drawn, at its own size; nothing while it is hidden. */
const sizeOf = (el: HTMLElement): [string, Size][] =>
  el.offsetWidth ? [[el.dataset.card!, { w: el.offsetWidth, h: el.offsetHeight }]] : []

/** Where each table was last looked at from. */
const looks = new Map<string, Look>()
const still = () => !!globalThis.matchMedia?.('(prefers-reduced-motion: reduce)').matches
/** How long g waits for its letter in the keys of the app, which are not ours then. */
const WAIT = 800

/** The free space: cards where the person put them, and the lines between them. One finger or the mouse moves what it is
 * on, the empty table moves everything, two fingers or the wheel come closer. */
export function Space({
  ref,
  table,
  words,
  hue,
  selected,
  numbers,
  away = false,
  label,
  onSelect,
  onChange,
  onOpen,
  onRemove,
  onDrag,
  onUndo,
  onRedo,
}: {
  ref: Ref<SpaceHandle>
  table: Table
  words: Words
  /** The colour a new note has. */
  hue: NoteHue | undefined
  selected: string[]
  /** The cards that are in the text, while it is beside the table. */
  numbers?: ReadonlyMap<string, number>
  /** Something lies over it: the keys are not for it. */
  away?: boolean
  label: string
  onSelect: (ids: string[]) => void
  onChange: (change: TableChange, of?: string) => void
  onOpen: (card: TableCard) => void
  onRemove: (ids: string[]) => void
  /** Cards are dragged over a point of the screen, or let go there: says whether something else took them. */
  onDrag: (ids: string[], at: Point | null, dropped?: boolean) => boolean
  onUndo?: () => void
  onRedo?: () => void
}) {
  const w = words.tables
  const box = useRef<HTMLDivElement>(null)
  const world = useRef<HTMLDivElement>(null)
  const look = useRef<Look>({ x: 0, y: 0, zoom: 1 })
  const fingers = useRef(new Map<number, Point>())
  const gesture = useRef<{ of: Gesture; from: Point; moved: boolean }>(undefined)
  const tapped = useRef<{ on: string; at: number }>(undefined)
  const flight = useRef(0)
  const [far, setFar] = useState(false)
  const [sizes, setSizes] = useState<ReadonlyMap<string, Size>>(new Map())
  const [shift, setShift] = useState<{ ids: string[] } & Point>()
  const [lasso, setLasso] = useState<Box>()
  /** A line being drawn: from a card to the pointer, or to the card pressed next. */
  const [tying, setTying] = useState<{ from: string; to?: Point }>()
  const [writing, setWriting] = useState<string>()
  const [line, setLine] = useState<TableLink>()
  const [settling, setSettling] = useState(false)

  const cards = useMemo(() => onTable(table).sort((a, b) => a.z - b.z), [table])
  const boxes = new Map(
    cards.map((c) => {
      const s = sizes.get(c.id) ?? { w: WIDE[c.kind], h: 96 }
      const off = shift?.ids.includes(c.id) ? shift : { x: 0, y: 0 }
      return [c.id, { x: c.x + off.x, y: c.y + off.y, ...s }]
    }),
  )
  const now = useRef({ cards, boxes, sizes, selected, tying, writing, line, begins: table.groups[0]?.[0] ?? '' })
  useLayoutEffect(() => {
    now.current = { cards, boxes, sizes, selected, tying, writing, line, begins: table.groups[0]?.[0] ?? '' }
  })

  const id = table.id
  const draw = useCallback(() => {
    const { x, y, zoom } = look.current
    const el = world.current
    if (!el || !box.current) return
    el.style.transform = `scale(${zoom}) translate(${-x}px, ${-y}px)`
    el.style.setProperty('--near', `${1 / zoom}`)
    const step = 28 * zoom * (zoom < FAR ? 4 : 1)
    box.current.style.backgroundSize = `${step}px ${step}px`
    box.current.style.backgroundPosition = `${-x * zoom}px ${-y * zoom}px`
    setFar(zoom < FAR)
    looks.set(id, look.current)
  }, [id])

  const fly = useCallback(
    (to: Look, gently = true) => {
      cancelAnimationFrame(flight.current)
      if (!gently || still()) {
        look.current = to
        return draw()
      }
      const from = look.current
      const start = performance.now()
      const step = (at: number) => {
        const t = Math.min(1, Math.max(0, at - start) / 420)
        const e = 1 - (1 - t) ** 3
        const zoom = from.zoom * (to.zoom / from.zoom) ** e
        look.current = { zoom, x: from.x + (to.x - from.x) * e, y: from.y + (to.y - from.y) * e }
        draw()
        if (t < 1) flight.current = requestAnimationFrame(step)
      }
      flight.current = requestAnimationFrame(step)
    },
    [draw],
  )
  const window_ = () => ({ w: box.current?.clientWidth || 800, h: box.current?.clientHeight || 600 })
  const see = useCallback(
    (ids?: string[], gently = true) => {
      const some = [...now.current.boxes].filter(([id]) => !ids || ids.includes(id)).map(([, b]) => b)
      // The bar over the foot of the table keeps its room.
      const { w, h } = window_()
      fly(fitted(around(some), { w, h: h - 56 }, Math.min(56, w / 12)), gently)
    },
    [fly],
  )
  const inTable = (x: number, y: number): Point => {
    const r = box.current!.getBoundingClientRect()
    return { x: (x - r.left) / look.current.zoom + look.current.x, y: (y - r.top) / look.current.zoom + look.current.y }
  }

  // The sizes of the cards are read as they are drawn, for the lines between them.
  const watch = useRef<ResizeObserver>(undefined)
  useLayoutEffect(() => {
    if (typeof ResizeObserver === 'undefined') return
    const sees = new ResizeObserver((all) => {
      const fresh = all.flatMap(({ target }) => sizeOf(target as HTMLElement))
      // Far away a card has the size it has near, which is known but for one that came meanwhile.
      const distant = world.current?.hasAttribute('data-far')
      if (fresh.length) setSizes((was) => new Map([...was, ...fresh.filter(([id]) => !distant || !was.has(id))]))
    })
    watch.current = sees
    return () => {
      sees.disconnect()
      watch.current = undefined
    }
  }, [])
  const there = cards.map((c) => c.id).join()
  useLayoutEffect(() => {
    for (const el of world.current!.querySelectorAll('[data-card]')) watch.current?.observe(el)
  }, [there])

  // It opens where it was left, or on all there is.
  useLayoutEffect(() => {
    // Everything is drawn near the first time: the sizes are the true ones, also if the table is then seen from afar.
    const near = new Map([...world.current!.querySelectorAll<HTMLElement>('[data-card]')].flatMap(sizeOf))
    // oxlint-disable-next-line react/set-state-in-effect
    setSizes(near)
    now.current.boxes = new Map(
      now.current.cards.map((c) => [c.id, { x: c.x, y: c.y, ...(near.get(c.id) ?? { w: WIDE[c.kind], h: 96 }) }]),
    )
    const was = looks.get(id)
    if (was) {
      look.current = was
      draw()
    } else {
      see(undefined, false)
      // A phone would show a large table too small to read: it begins with what is read first.
      const first = now.current.boxes.get(now.current.begins)
      if (first && look.current.zoom < FAR && window_().w < 640)
        fly({ x: first.x - 24, y: first.y - 32, zoom: NEAR }, false)
    }
    return () => cancelAnimationFrame(flight.current)
  }, [id, draw, fly, see])

  // The wheel moves, and with Ctrl, as a trackpad's pinch is told, comes closer.
  useEffect(() => {
    const el = box.current!
    const wheel = (e: WheelEvent) => {
      e.preventDefault()
      cancelAnimationFrame(flight.current)
      const line = e.deltaMode === 1 ? 16 : 1
      const r = el.getBoundingClientRect()
      const l = look.current
      if (e.ctrlKey || e.metaKey) {
        const by = Math.max(-60, Math.min(60, e.deltaY * line))
        look.current = zoomed(l, Math.exp(-by * 0.01), { x: e.clientX - r.left, y: e.clientY - r.top })
      } else {
        const [dx, dy] = e.shiftKey && !e.deltaX ? [e.deltaY, 0] : [e.deltaX, e.deltaY]
        look.current = { ...l, x: l.x + (dx * line) / l.zoom, y: l.y + (dy * line) / l.zoom }
      }
      draw()
    }
    el.addEventListener('wheel', wheel, { passive: false })
    return () => el.removeEventListener('wheel', wheel)
  }, [draw])

  const top = () => Math.max(0, ...now.current.cards.map((c) => c.z)) + 1

  function write(kind: 'note' | 'heading', at?: Point) {
    const r = box.current!.getBoundingClientRect()
    const middle = inTable(r.left + r.width / 2 - 100, r.top + r.height / 3)
    const p = at ?? free([...now.current.boxes.values()], middle, { w: kind === 'note' ? WIDE.note : 300, h: 76 })
    const c: CardChange = { id: newID(), kind, x: Math.round(p.x), y: Math.round(p.y), z: top(), words: '', off: false }
    if (kind === 'note' && hue) c.hue = hue
    onChange({ cards: [c] }, `words:${c.id}`)
    onSelect([c.id])
    setLine(undefined)
    setWriting(c.id)
    if (look.current.zoom < FAR)
      fly({ ...zoomed(look.current, 0.85 / look.current.zoom, { x: 0, y: 0 }), x: p.x - 200, y: p.y - 160 })
  }
  function written() {
    const id = now.current.writing
    setWriting(undefined)
    const c = now.current.cards.find((x) => x.id === id)
    if (c && !c.words.trim()) {
      onChange({ cards: [{ id: c.id, off: true }] }, `words:${c.id}`)
      onSelect([])
    }
  }
  function open(c: TableCard) {
    if (!own(c)) return onOpen(c)
    onSelect([c.id])
    setWriting(c.id)
    if (look.current.zoom < FAR) see([c.id])
  }
  /** A link's words are written where it passes, wholly in view. */
  function say(l: TableLink) {
    onSelect([])
    setLine(l)
    const [a, b] = [now.current.boxes.get(l.from), now.current.boxes.get(l.to)]
    if (!a || !b) return
    const { middle } = lineOf(a, b)
    const near = 1 / look.current.zoom
    into({ x: middle.x - 125 * near, y: middle.y - 24 * near, w: 250 * near, h: 48 * near })
  }
  function tie(from: string, to: string) {
    setTying(undefined)
    if (from === to) return
    const was = linkOf(now.current.boxes.size ? table.links : [], from, to)
    if (!was) onChange({ links: [{ from, to }] })
    say(was ?? { from, to })
  }
  function focus(id: string | undefined) {
    world.current?.querySelector<HTMLElement>(`[data-card="${id}"]`)?.focus({ preventScroll: true })
  }
  const settle = () => {
    if (still()) return
    setSettling(true)
    setTimeout(() => setSettling(false), 480)
  }

  useImperativeHandle(ref, () => ({
    see,
    show: seen,
    settle,
    write,
    tie: (from) => {
      setTying({ from })
      focus(from)
    },
    edit: (id) => {
      const c = now.current.cards.find((x) => x.id === id)
      if (c) open(c)
    },
    zoom: (times) => {
      const { w, h } = window_()
      fly(zoomed(look.current, times, { x: w / 2, y: h / 2 }))
    },
    at: (x, y) => {
      const r = box.current!.getBoundingClientRect()
      if (x === undefined || y === undefined) return inTable(r.left + r.width / 2, r.top + r.height / 2)
      if (x < r.left || x > r.right || y < r.top || y > r.bottom) return
      return inTable(x, y)
    },
    heights: () => Object.fromEntries([...now.current.sizes].map(([id, s]) => [id, s.h])),
  }))

  function down(e: Press) {
    const on = e.target as HTMLElement
    if (on.closest('[data-tool], textarea, input')) return
    if (e.button > 1) return
    cancelAnimationFrame(flight.current)
    const at = { x: e.clientX, y: e.clientY }
    if (e.pointerType === 'touch') fingers.current.set(e.pointerId, at)
    // The words being written are done; the press goes on.
    if (now.current.writing) (document.activeElement as HTMLElement | null)?.blur()
    const r = box.current!.getBoundingClientRect()
    if (fingers.current.size === 2) {
      const [a, b] = [...fingers.current.values()]
      setShift(undefined)
      setLasso(undefined)
      onDrag([], null)
      gesture.current = {
        from: at,
        moved: true,
        of: {
          kind: 'pinch',
          look: look.current,
          apart: Math.hypot(a.x - b.x, a.y - b.y),
          middle: { x: (a.x + b.x) / 2 - r.left, y: (a.y + b.y) / 2 - r.top },
        },
      }
      return
    }
    box.current!.setPointerCapture?.(e.pointerId)
    const handle = on.closest<HTMLElement>('[data-handle]')?.dataset.handle
    const id = on.closest<HTMLElement>('[data-card]')?.dataset.card
    const start = (of: Gesture) => (gesture.current = { from: at, moved: false, of })
    if (handle) {
      start({ kind: 'link', from: handle })
      setTying({ from: handle, to: inTable(at.x, at.y) })
    } else if (id) {
      focus(id)
      const mine = now.current.selected.includes(id)
      // A finger pans over the cards, which fill a phone, and moves only one chosen before.
      if (e.button === 1 || (e.pointerType === 'touch' && !mine)) start({ kind: 'pan', look: look.current, tap: id })
      else start({ kind: 'cards', ids: mine ? now.current.selected : [id], tap: id })
    } else {
      // The press does not take the focus by itself, with the pointer held here.
      box.current!.focus({ preventScroll: true })
      if (e.shiftKey && e.button === 0) start({ kind: 'lasso', with: now.current.selected })
      else start({ kind: 'pan', look: look.current })
    }
  }

  function move(e: Press) {
    const g = gesture.current
    if (!g) return
    const at = { x: e.clientX, y: e.clientY }
    if (fingers.current.has(e.pointerId)) fingers.current.set(e.pointerId, at)
    const dx = at.x - g.from.x
    const dy = at.y - g.from.y
    if (!g.moved && Math.hypot(dx, dy) < (e.pointerType === 'touch' ? 9 : 4)) return
    const first = !g.moved
    g.moved = true
    const zoom = look.current.zoom
    const of = g.of
    if (of.kind === 'pinch') {
      const [a, b] = [...fingers.current.values()]
      if (!b) return
      const r = box.current!.getBoundingClientRect()
      const middle = { x: (a.x + b.x) / 2 - r.left, y: (a.y + b.y) / 2 - r.top }
      const near = zoomed(of.look, Math.hypot(a.x - b.x, a.y - b.y) / of.apart, of.middle)
      look.current = {
        ...near,
        x: near.x - (middle.x - of.middle.x) / near.zoom,
        y: near.y - (middle.y - of.middle.y) / near.zoom,
      }
      draw()
    } else if (of.kind === 'pan') {
      look.current = { zoom, x: of.look.x - dx / zoom, y: of.look.y - dy / zoom }
      draw()
    } else if (of.kind === 'cards') {
      if (first && !now.current.selected.includes(of.tap)) onSelect(of.ids)
      setShift({ ids: of.ids, x: dx / zoom, y: dy / zoom })
      onDrag(of.ids, at)
    } else if (of.kind === 'lasso') {
      const a = inTable(g.from.x, g.from.y)
      const b = inTable(at.x, at.y)
      const area = { x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) }
      setLasso(area)
      const inside = [...now.current.boxes].filter(([, x]) => hits(x, area)).map(([id]) => id)
      onSelect([...new Set([...of.with, ...inside])])
    } else setTying({ from: of.from, to: inTable(at.x, at.y) })
  }

  function up(e: Press) {
    fingers.current.delete(e.pointerId)
    const g = gesture.current
    if (!g) return
    told.current = true
    gesture.current = undefined
    const at = { x: e.clientX, y: e.clientY }
    const of = g.of
    if (of.kind === 'pinch') {
      // The finger that stays goes on moving the table.
      const [left] = fingers.current.values()
      if (left) gesture.current = { from: left, moved: true, of: { kind: 'pan', look: look.current } }
      return
    }
    if (of.kind === 'link') {
      const under = document.elementsFromPoint(at.x, at.y).map((x) => x.closest<HTMLElement>('[data-card]'))
      const to = under.find((x) => x && box.current!.contains(x))?.dataset.card
      if (to && to !== of.from) return tie(of.from, to)
      // Let go on the empty table, it leads to a new note.
      if (g.moved && !to) {
        const p = inTable(at.x, at.y)
        const id = newID()
        setTying(undefined)
        onChange(
          {
            cards: [
              { id, kind: 'note', x: Math.round(p.x - 116), y: Math.round(p.y), z: top(), words: '', hue, off: false },
            ],
            links: [{ from: of.from, to: id }],
          },
          `words:${id}`,
        )
        onSelect([id])
        return setWriting(id)
      }
      return setTying(g.moved ? undefined : { from: of.from })
    }
    if (g.moved) {
      if (of.kind === 'lasso') setLasso(undefined)
      if (of.kind !== 'cards') return
      const by = { x: (at.x - g.from.x) / look.current.zoom, y: (at.y - g.from.y) / look.current.zoom }
      setShift(undefined)
      if (onDrag(of.ids, at, true)) return
      const z = top()
      onChange({
        cards: now.current.cards
          .filter((c) => of.ids.includes(c.id))
          .map((c, i) => ({ id: c.id, x: Math.round(c.x + by.x), y: Math.round(c.y + by.y), z: z + i })),
      })
      return
    }
    const id = of.kind === 'cards' || of.kind === 'pan' ? of.tap : undefined
    const last = tapped.current
    const twice = last && last.on === (id ?? '') && e.timeStamp - last.at < 350
    tapped.current = twice ? undefined : { on: id ?? '', at: e.timeStamp }
    const from = now.current.tying?.from
    if (from) return id ? tie(from, id) : setTying(undefined)
    setLine(undefined)
    if (twice) {
      const c = now.current.cards.find((x) => x.id === id)
      if (c) open(c)
      else {
        const p = inTable(at.x, at.y)
        write('note', { x: p.x - 20, y: p.y - 20 })
      }
      return
    }
    if (!id) return e.shiftKey || onSelect([])
    const all = now.current.selected
    if (e.shiftKey || e.metaKey || e.ctrlKey) onSelect(all.includes(id) ? all.filter((x) => x !== id) : [...all, id])
    else onSelect([id])
  }
  function cancel(e: Press) {
    fingers.current.delete(e.pointerId)
    gesture.current = undefined
    setShift(undefined)
    setLasso(undefined)
    setTying(undefined)
    onDrag([], null)
  }

  // A browser tells a tap a second time, as a click, on what lies there by then: the tools the tap itself brought.
  const told = useRef(false)
  useEffect(() => {
    const el = box.current!
    const end = (e: TouchEvent) => {
      if (told.current && e.cancelable) e.preventDefault()
      told.current = false
    }
    el.addEventListener('touchend', end, { passive: false })
    return () => el.removeEventListener('touchend', end)
  }, [])

  const keys = useRef<(e: KeyboardEvent) => void>(undefined)
  useLayoutEffect(() => {
    keys.current = (e) => {
      const at = e.target instanceof Element ? e.target : null
      if (away || e.defaultPrevented || e.isComposing || document.querySelector('dialog[open]') || at?.closest(TYPING))
        return
      const used = () => e.preventDefault()
      const mod = e[MOD.held]
      const key = e.key.length === 1 ? e.key.toLowerCase() : e.key
      if (mod && !e.altKey) {
        if (key === 'z' || key === 'y') {
          used()
          ;(e.shiftKey || key === 'y' ? onRedo : onUndo)?.()
        } else if (key === 'a') {
          used()
          onSelect(cards.map((c) => c.id))
        }
        return
      }
      if (e.ctrlKey || e.metaKey || e.altKey) return
      if (key === 'Escape') {
        if (tying) setTying(undefined)
        else if (line) setLine(undefined)
        else if (selected.length) onSelect([])
        else return
        return used()
      }
      const onCard = at?.closest<HTMLElement>('[data-card]')?.dataset.card
      // A button keeps its own keys.
      if (at?.closest('button, a, [role=radiogroup], [role=menu]') && (key === 'Enter' || key === ' ')) return
      if (key === 'n' || key === 'h') {
        used()
        return write(key === 'n' ? 'note' : 'heading')
      }
      if (key === '+' || key === '=' || key === '-') {
        used()
        const { w, h } = window_()
        return fly(zoomed(look.current, key === '-' ? 1 / 1.35 : 1.35, { x: w / 2, y: h / 2 }))
      }
      if (key === '0') {
        used()
        return see()
      }
      const one = onCard ?? (selected.length === 1 ? selected[0] : undefined)
      if (key === 'Delete' || key === 'Backspace') {
        if (!selected.length) return
        used()
        return onRemove(selected)
      }
      if (key === 'l' && one) {
        used()
        return setTying({ from: one })
      }
      if (key === 'Enter' && one) {
        used()
        if (tying) return tie(tying.from, one)
        return open(cards.find((c) => c.id === one)!)
      }
      if (key === ' ' && onCard) {
        used()
        return onSelect(selected.includes(onCard) ? selected.filter((x) => x !== onCard) : [...selected, onCard])
      }
      if (!key.startsWith('Arrow') || at?.closest('[role=radiogroup], [role=menu], [role=slider]')) return
      used()
      const step = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[key] as [
        number,
        number,
      ]
      if (e.shiftKey && selected.length)
        return onChange(
          {
            cards: cards
              .filter((c) => selected.includes(c.id))
              .map((c) => ({ id: c.id, x: c.x + step[0] * 24, y: c.y + step[1] * 24 })),
          },
          `move:${selected.join()}`,
        )
      const next = one && toward(boxes, one, key)
      if (next) {
        focus(next)
        if (!tying) onSelect([next])
      } else if (!one) {
        const l = look.current
        fly({ ...l, x: l.x + (step[0] * 120) / l.zoom, y: l.y + (step[1] * 120) / l.zoom }, false)
      }
    }
  })
  useEffect(() => {
    let g = -Infinity
    const press = (e: KeyboardEvent) => {
      if (e.timeStamp - g < WAIT) {
        g = -Infinity
        return
      }
      if (e.key === 'g' && !(e.target as Element | null)?.closest?.(TYPING)) g = e.timeStamp
      else keys.current?.(e)
    }
    addEventListener('keydown', press)
    return () => removeEventListener('keydown', press)
  }, [])

  /** A card come to with the keyboard is brought into view. */
  function seen(id: string) {
    const b = now.current.boxes.get(id)
    if (b && !gesture.current) into(b)
  }
  function into(b: Box) {
    const { w, h } = window_()
    const l = look.current
    const view = { x: l.x, y: l.y, w: w / l.zoom, h: (h - 72) / l.zoom }
    const dx = Math.min(0, b.x - view.x - 24) || Math.max(0, b.x + b.w + 24 - view.x - view.w)
    const dy = Math.min(0, b.y - view.y - 24) || Math.max(0, b.y + b.h + 24 - view.y - view.h)
    if (dx || dy) fly({ ...l, x: l.x + dx, y: l.y + dy })
  }

  const pointer = tying?.to && { ...tying.to, w: 0, h: 0 }
  const from = tying && boxes.get(tying.from)
  const first = selected[0] ?? cards[0]?.id
  const one = selected.length === 1 && !writing && !shift ? boxes.get(selected[0]) : undefined
  return (
    <div
      ref={box}
      tabIndex={-1}
      data-space
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={cancel}
      // Coming to a card, the browser would move the table under its window by itself.
      onScroll={(e) => e.currentTarget.scrollTo(0, 0)}
      onContextMenu={(e) =>
        e.nativeEvent instanceof PointerEvent && e.nativeEvent.pointerType === 'touch' && e.preventDefault()
      }
      className={`table-ground absolute inset-0 touch-none overflow-hidden outline-none select-none ${tying ? 'cursor-crosshair' : 'cursor-grab active:cursor-grabbing'}`}
    >
      <div
        ref={world}
        data-far={far || undefined}
        data-settling={settling || undefined}
        className="group/world absolute top-0 left-0 origin-top-left"
      >
        <svg
          aria-hidden="true"
          className="absolute top-0 left-0 size-px overflow-visible transition-opacity group-data-settling/world:opacity-0"
        >
          {table.links.map((l) => {
            const a = boxes.get(l.from)
            const b = boxes.get(l.to)
            if (!a || !b) return null
            const { path, tip, turn } = lineOf(a, b)
            const on = line && linkOf([l], line.from, line.to)
            const lit = selected.includes(l.from) || selected.includes(l.to)
            return (
              <g key={`${l.from} ${l.to}`}>
                <path
                  d={path}
                  fill="none"
                  strokeLinecap="round"
                  strokeWidth={on || lit ? 2.5 : 2}
                  vectorEffect="non-scaling-stroke"
                  className={on || lit ? 'stroke-accent' : 'stroke-(--ot-muted) opacity-45'}
                />
                <path
                  d="M-9-6L-1 0L-9 6"
                  transform={`translate(${tip.x} ${tip.y}) rotate(${turn})`}
                  fill="none"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={on || lit ? 2.5 : 2}
                  vectorEffect="non-scaling-stroke"
                  className={on || lit ? 'stroke-accent' : 'stroke-(--ot-muted) opacity-45'}
                />
                <path
                  d={path}
                  data-tool
                  fill="none"
                  stroke="transparent"
                  strokeWidth={18}
                  vectorEffect="non-scaling-stroke"
                  className="pointer-events-[stroke] cursor-pointer"
                  onClick={() => say(l)}
                />
              </g>
            )
          })}
          {from && pointer && (
            <path
              d={lineOf(from, pointer).path}
              fill="none"
              strokeLinecap="round"
              strokeWidth={2.5}
              strokeDasharray="6 6"
              vectorEffect="non-scaling-stroke"
              className="stroke-accent"
            />
          )}
        </svg>
        <div role="listbox" aria-multiselectable="true" aria-label={label}>
          {cards.map((c) => (
            <Laid
              key={c.id}
              card={c}
              words={words}
              x={boxes.get(c.id)!.x}
              y={boxes.get(c.id)!.y}
              tall={far ? sizes.get(c.id)?.h : undefined}
              far={far}
              on={selected.includes(c.id)}
              number={numbers?.get(c.id)}
              tied={tying?.from === c.id}
              up={!!shift?.ids.includes(c.id)}
              stop={c.id === first}
              writing={writing === c.id}
              onSeen={seen}
              onWords={(id, text) => onChange({ cards: [{ id, words: text }] }, `words:${id}`)}
              onWritten={written}
            />
          ))}
        </div>
        {table.links.map((l) => {
          const a = boxes.get(l.from)
          const b = boxes.get(l.to)
          const on = line && linkOf([l], line.from, line.to)
          if (!a || !b || (!l.says && !on)) return null
          const { middle } = lineOf(a, b)
          return (
            <div
              key={`${l.from} ${l.to}`}
              data-tool
              style={{ left: middle.x, top: middle.y, zIndex: 1_000_001 }}
              className={`absolute w-max -translate-1/2 cursor-default transition-opacity group-data-settling/world:opacity-0 ${on ? 'scale-(--near)' : ''}`}
            >
              {on ? (
                <LinkWords
                  key={`${l.from} ${l.to}`}
                  says={l.says ?? ''}
                  words={words}
                  onSay={(says) => {
                    if (says !== (l.says ?? '')) onChange({ links: [{ ...l, says }] })
                    setLine(undefined)
                  }}
                  onCut={() => {
                    onChange({ unlink: [l] })
                    setLine(undefined)
                  }}
                />
              ) : (
                <button
                  type="button"
                  onClick={() => say(l)}
                  className={`max-w-56 cursor-pointer truncate rounded-full border border-default bg-surface px-2.5 py-0.5 text-default hover:border-strong ${far ? 'text-[1.5rem]/9' : 'text-meta'}`}
                >
                  {l.says}
                </button>
              )}
            </div>
          )
        })}
        {one && !tying && (
          <div aria-hidden="true" className="pointer-coarse:hidden">
            {(['left', 'right', 'top', 'bottom'] as const).map((side) => (
              <span
                key={side}
                data-handle={selected[0]}
                style={{
                  left: side === 'left' ? one.x - 14 : side === 'right' ? one.x + one.w + 14 : one.x + one.w / 2,
                  top: side === 'top' ? one.y - 14 : side === 'bottom' ? one.y + one.h + 14 : one.y + one.h / 2,
                  zIndex: 1_000_000,
                }}
                className="absolute flex size-6 -translate-1/2 scale-(--near) cursor-crosshair items-center justify-center before:size-2.5 before:rounded-full before:border-2 before:border-accent before:bg-surface hover:before:bg-accent"
              />
            ))}
          </div>
        )}
        {lasso && (
          <div
            aria-hidden="true"
            style={{ left: lasso.x, top: lasso.y, width: lasso.w, height: lasso.h, zIndex: 1_000_002 }}
            className="absolute rounded-chip border border-accent bg-accent/10"
          />
        )}
      </div>
      <p
        role="status"
        className={
          tying && !tying.to
            ? 'pointer-events-none absolute top-4 left-1/2 w-max max-w-[min(26rem,calc(100%-8.5rem))] -translate-x-1/2 rounded-control border border-default bg-pop px-3 py-1.5 text-center text-meta text-default shadow-2'
            : 'sr-only'
        }
      >
        {tying && !tying.to ? w.tieTo(short(nameOf(table.cards.find((c) => c.id === tying.from)!))) : ''}
      </p>
    </div>
  )
}

/** A card in its place. */
function Laid({
  card: c,
  words,
  x,
  y,
  tall,
  far,
  on,
  number,
  tied,
  up,
  stop,
  writing,
  onSeen,
  onWords,
  onWritten,
}: {
  card: TableCard
  words: Words
  x: number
  y: number
  /** Far away it keeps the height it has near. */
  tall?: number
  far: boolean
  on: boolean
  number?: number
  tied: boolean
  /** It is being moved. */
  up: boolean
  /** The keyboard comes to it. */
  stop: boolean
  writing: boolean
  onSeen: (id: string) => void
  onWords: (id: string, words: string) => void
  onWritten: () => void
}) {
  const w = words.tables
  const ring = on || tied ? 'outline-2 outline-offset-3 outline-accent' : 'not-focus-visible:outline-none'
  return (
    <div
      data-card={c.id}
      style={{
        transform: `translate(${x}px, ${y}px)`,
        zIndex: up || writing ? 999_999 : c.z,
        height: tall,
        ...(c.kind === 'heading' ? { maxWidth: WIDE.heading } : { width: WIDE[c.kind] }),
      }}
      {...(writing
        ? {}
        : {
            role: 'option',
            'aria-selected': on,
            tabIndex: stop ? 0 : -1,
            'aria-label': `${w.kinds[c.kind]}: ${heard(c)}${number ? ` ${number}` : ''}`,
            onFocus: () => onSeen(c.id),
          })}
      className={`absolute top-0 left-0 rounded-card focus-visible:outline-2 focus-visible:outline-offset-3 focus-visible:outline-focus ${c.kind === 'heading' ? 'w-max' : ''} ${writing ? 'cursor-text' : ''} ${ring} group-data-settling/world:transition-transform group-data-settling/world:duration-450 group-data-settling/world:ease-spring`}
    >
      <div className={`rise-in h-full ${up ? 'scale-102 opacity-95 transition-transform' : ''}`}>
        <CardFace
          card={c}
          words={words}
          far={far}
          writing={writing}
          onWords={(text) => onWords(c.id, text)}
          onWritten={onWritten}
        />
      </div>
      {number && ' '}
      {number && (
        <span
          aria-hidden="true"
          className="absolute -top-1.5 -right-1.5 flex size-5 items-center justify-center rounded-full border border-default bg-surface font-serif text-hint text-default shadow-2"
        >
          {number}
        </span>
      )}
    </div>
  )
}

/** What a line says, to be written or left empty, and the way to take the line away. */
function LinkWords({
  says,
  words,
  onSay,
  onCut,
}: {
  says: string
  words: Words
  onSay: (says: string) => void
  onCut: () => void
}) {
  const [text, setText] = useState(says)
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        onSay(text.trim())
      }}
      className="menu-in flex items-center gap-0.5 rounded-control border border-default bg-pop p-1 shadow-2"
    >
      <input
        autoFocus={!globalThis.matchMedia?.('(pointer: coarse)').matches}
        value={text}
        maxLength={80}
        aria-label={words.tables.linkSays}
        placeholder={words.tables.linkSays}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.key !== 'Escape') return
          e.stopPropagation()
          onSay(says)
        }}
        onBlur={(e) => !e.currentTarget.form?.contains(e.relatedTarget) && onSay(text.trim())}
        className="w-44 bg-transparent px-2 py-1 text-meta text-default outline-none select-text placeholder:text-faint"
      />
      <Button
        variant="ghost"
        size="sm"
        className="ui-btn--icon"
        aria-label={words.tables.cut}
        // The words keep the keyboard, or losing it would close this before it is pressed.
        onMouseDown={(e) => e.preventDefault()}
        onClick={onCut}
      >
        <Icon name="trash-2" />
      </Button>
    </form>
  )
}
