import { useLayoutEffect, useMemo, useRef, useState } from 'react'
import type { EntityCount, EntityKind, Tie } from '../api'
import type { Hue } from '../ui'
import { arrange, drawn } from './arrange'

/** The colour of a kind of name, wherever a name has its dot. One of which nothing says what it is has no colour. */
export const hueOfKind: Record<EntityKind, Hue> = {
  person: 'orange',
  org: 'blue',
  place: 'green',
  topic: 'violet',
  '': 'slate',
}

export function KindDot({ kind, className = '' }: { kind: EntityKind; className?: string }) {
  return (
    <span
      aria-hidden="true"
      data-hue={hueOfKind[kind]}
      className={`size-1.5 shrink-0 rounded-full ${kind ? 'bg-hue-solid' : ''} ${className}`}
    />
  )
}

/** How large the names are written, in pixels: the first ones more. */
const sizes = { centre: 30, steps: [24, 19, 16, 14] }
/** What a name takes besides its letters: the dot, and room for a finger. */
const beside = 22

/** Names where they belong, each near those it appears with, and lines between them. One under the pointer shows its own ties;
 * pressed, it opens. When the names change, those that stay glide to their new places. */
export function NameMap({
  names,
  ties,
  centre,
  label,
  onOpen,
}: {
  names: EntityCount[]
  ties: Tie[]
  /** The name the others are around; it is among names and is not pressed. */
  centre?: number
  label: string
  onOpen: (e: EntityCount) => void
}) {
  const ref = useRef<HTMLUListElement>(null)
  const [size, setSize] = useState({ w: 800, h: 440 })
  const [over, setOver] = useState<number>()
  useLayoutEffect(() => {
    const el = ref.current!
    const measure = () => el.clientWidth && setSize({ w: el.clientWidth, h: el.clientHeight })
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const watch = new ResizeObserver(measure)
    watch.observe(el)
    return () => watch.disconnect()
  }, [])
  const map = useMemo(() => {
    const small = size.w < 560
    const most = Math.max(6, Math.floor((size.w * size.h) / (centre === undefined ? 8600 : 14000)))
    const first = once(names.filter((n) => n.id !== centre))
    const shown = [...names.filter((n) => n.id === centre), ...first.slice(0, most)]
    const px = (n: EntityCount) => {
      if (n.id === centre) return small ? 24 : sizes.centre
      const at = first.indexOf(n)
      // On a phone the first ones are a step smaller, so that more of them have room.
      const step = Math.min(
        3,
        Math.floor(at / (centre === undefined ? 5 : 4)) + (small || centre !== undefined ? 1 : 0),
      )
      return Math.max(small ? 16 : 0, sizes.steps[step])
    }
    const boxes = shown.map((n) => ({
      id: n.id,
      w: Math.min(widthOf(n.name, px(n)) + beside, size.w * (n.id === centre ? 0.8 : 0.55)),
      h: Math.max(px(n) * 1.25 + 4, small ? 36 : 0),
    }))
    const spots = new Map(arrange(boxes, ties, size, centre).map((s) => [s.id, s]))
    const lines = drawn(ties, new Set(spots.keys()), centre, 1)
    const most1 = Math.max(1, ...lines.map((l) => l.count))
    return {
      names: shown
        .filter((n) => spots.has(n.id))
        .map((n) => ({ ...n, ...spots.get(n.id)!, px: px(n), w: boxes.find((b) => b.id === n.id)!.w })),
      lines: lines.map((l) => ({
        ...l,
        from: spots.get(l.a)!,
        to: spots.get(l.b)!,
        by: Math.sqrt(l.count / most1),
      })),
    }
  }, [names, ties, size, centre])
  const near = over === undefined ? undefined : new Set([over, ...tiedTo(ties, over)])
  return (
    <ul
      ref={ref}
      aria-label={label}
      onPointerLeave={() => setOver(undefined)}
      className={`relative w-full select-none ${centre === undefined ? 'h-[28rem]' : 'h-72'}`}
    >
      <svg
        // Drawn again with the names, once those that stay are in their places.
        key={`${centre ?? ''} ${map.names.map((n) => n.id).join(' ')}`}
        aria-hidden="true"
        className="atlas-lines pointer-events-none absolute inset-0 size-full"
      >
        {map.lines.map((l) => {
          const lit = over !== undefined && (l.a === over || l.b === over)
          return (
            <line
              key={`${l.a} ${l.b}`}
              x1={l.from.x}
              y1={l.from.y}
              x2={l.to.x}
              y2={l.to.y}
              strokeWidth={lit ? 1.75 : 0.75 + l.by}
              opacity={lit ? 0.9 : over === undefined ? 0.45 + l.by * 0.4 : 0.15}
              className={`transition-opacity duration-(--duration-ui) ${lit ? 'stroke-(--ot-accent-text)' : 'stroke-(--ot-line-strong)'}`}
            />
          )
        })}
      </svg>
      {map.names.map((n) => {
        const faded = near && !near.has(n.id)
        const look = `flex max-w-full min-w-0 items-center gap-1.5 rounded-control bg-surface px-1 font-serif leading-tight whitespace-nowrap text-strong`
        return (
          <li
            key={n.id}
            style={{ translate: `calc(${n.x}px - 50%) calc(${n.y}px - 50%)`, fontSize: n.px, maxWidth: n.w + 8 }}
            className={`atlas-name absolute top-0 left-0 flex ${faded ? 'opacity-35' : ''}`}
          >
            {n.id === centre ? (
              <span className={look}>
                <span className="truncate">{n.name}</span>
              </span>
            ) : (
              <button
                type="button"
                onPointerEnter={(e) => e.pointerType === 'mouse' && setOver(n.id)}
                onFocus={(e) => e.target.matches(':focus-visible') && setOver(n.id)}
                onBlur={() => setOver(undefined)}
                onClick={() => {
                  setOver(undefined)
                  onOpen(n)
                }}
                className={`${look} relative cursor-pointer outline-none before:absolute before:-inset-y-1.5 before:inset-x-0 pointer-coarse:min-h-9 pointer-coarse:before:-inset-y-1 hover:text-accent focus-visible:ring-2 focus-visible:ring-focus`}
              >
                <KindDot kind={n.kind} />
                <span className="truncate">{n.name}</span>
              </button>
            )}
          </li>
        )
      })}
    </ul>
  )
}

/** Without the short form of a name that is there whole, or the whole one after its short form: "Trump" and "Donald Trump" side by
 * side look like a mistake. Whether they are one is for the person to say; both are in the list. */
export function once(names: EntityCount[]): EntityCount[] {
  const shown: EntityCount[] = []
  const ends = (long: EntityCount, short: EntityCount) => long.kind === 'person' && long.name.endsWith(` ${short.name}`)
  for (const n of names) if (!shown.some((s) => ends(s, n) || ends(n, s))) shown.push(n)
  return shown
}

const tiedTo = (ties: Tie[], id: number) => ties.flatMap((t) => (t.a === id ? [t.b] : t.b === id ? [t.a] : []))

let pen: CanvasRenderingContext2D | null | undefined
/** How wide a name is written; about right where nothing can measure it. */
function widthOf(name: string, px: number): number {
  if (pen === undefined)
    pen = typeof ResizeObserver === 'undefined' ? null : document.createElement('canvas').getContext('2d')
  if (!pen) return name.length * px * 0.5
  pen.font = `${px}px ${getComputedStyle(document.documentElement).getPropertyValue('--read-usual') || 'serif'}`
  return pen.measureText(name).width * 1.03
}
