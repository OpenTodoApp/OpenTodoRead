import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { Route } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { hueOfRoute, LINE, trace } from './line'
import { RouteExample } from './RouteExample'

/** The routes: one field that finds a route or opens it, and a line for each, whose shape is the shape of the
 * thinking. Resting on one shows where it crosses the others: the same article in both. */
export function RouteList({
  words,
  routes,
  problem,
  onMenu,
  onOpen,
  onNew,
}: {
  words: Words
  routes: Route[]
  problem?: string
  onMenu: () => void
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
    if (!el || !globalThis.ResizeObserver) return
    const ro = new ResizeObserver(() => setRoom(el.clientWidth))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])
  // With room, the title is beside its line; else above it.
  const wide = room >= 860
  const from = wide ? 272 : 0
  const height = wide ? LINE : 124
  const top = wide ? 0 : 56

  const said = text.trim().toLowerCase()
  const shown = routes.filter((r) => r.title.toLowerCase().includes(said))
  const exact = routes.find((r) => r.title.toLowerCase() === said)
  const lines = shown.map((r) => trace(r.line ?? [], room - from))
  const here = shown.findIndex((r) => r.id === lit)
  const crossings =
    here < 0
      ? []
      : shown.flatMap((r, row) =>
          row === here
            ? []
            : (r.line ?? []).flatMap((s, b) => {
                const a = s.kept ? (shown[here].line ?? []).findIndex((t) => t.kept === s.kept) : -1
                return a < 0 ? [] : [{ row, a, b }]
              }),
        )
  const met = new Set(crossings.map((c) => c.row))

  return (
    <div className="mx-auto w-full max-w-[84rem] px-4 pt-4 pb-16 lg:px-8 lg:pt-6">
      <header className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon -ml-2 lg:hidden"
          aria-label={words.menu}
          onClick={onMenu}
        >
          <Icon name="menu" />
        </Button>
        <h1 className="text-h1 text-strong">{words.routes}</h1>
        <HelpLink words={words} page="routes" topic={words.routes} />
      </header>
      <form
        className="mt-6"
        onSubmit={(e) => {
          e.preventDefault()
          if (exact) onOpen(exact.id)
          else if (said) onNew(text.trim())
        }}
      >
        <div className="flex items-center gap-3 border-b-2 border-strong pb-2 focus-within:border-focus">
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            aria-label={words.findOrOpenRoute}
            placeholder={routes.length ? words.findOrOpenRoute : words.routeHint}
            maxLength={200}
            className="min-h-11 min-w-0 flex-1 bg-transparent font-serif text-[1.5rem] text-strong outline-none placeholder:text-muted lg:text-[2rem]"
          />
          {((said && !exact) || routes.length === 0) && (
            <Button variant="primary" type="submit" disabled={!said} className="route-rise max-lg:min-h-11">
              {words.openRoute}
            </Button>
          )}
        </div>
      </form>
      <Problem>{problem}</Problem>
      {routes.length === 0 && !problem && <RouteExample words={words} />}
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
                  data-hue={hueOfRoute(r.id)}
                  data-tip={r.title}
                  onClick={() => onOpen(r.id)}
                  onPointerEnter={(e) => e.pointerType === 'mouse' && rest(r.id)}
                  onFocus={() => setLit(r.id)}
                  onBlur={() => setLit(undefined)}
                  style={{ opacity: here < 0 || i === here || met.size === 0 || met.has(i) ? 1 : 0.3 }}
                  className="route-dim relative flex size-full cursor-pointer flex-col items-start rounded-control text-left"
                >
                  <span
                    style={wide ? { width: from - 24 } : undefined}
                    className={`${wide ? 'absolute inset-y-0 flex items-center' : 'w-full pt-3'} font-serif text-[1.125rem] text-strong`}
                  >
                    <span className="min-w-0 max-w-full">
                      <span className="block truncate">{r.title}</span>
                      {/* What the person thinks now: what the route is for. */}
                      {r.answer && <span className="block truncate text-body text-hue italic">{r.answer}</span>}
                    </span>
                  </span>
                  <svg
                    aria-hidden="true"
                    className="absolute overflow-visible"
                    style={{ left: from, top }}
                    width={Math.max(0, room - from)}
                    height={LINE}
                    fill="none"
                    stroke="var(--hue-solid)"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  >
                    <path d={d} strokeWidth={6} />
                    {at.map((p, n) =>
                      !r.line![n].kept ? (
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
    </div>
  )
}
