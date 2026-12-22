import { useLayoutEffect, useMemo, useRef, useState } from 'react'
import type { Bond, Route, RoutePage, Step } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { glide } from './glide'
import { fold, hueOfRoute, lanes } from './line'
import { Next } from './Next'
import { laneX, StopRow } from './StopRow'
import { useWords } from './useWords'

type Point = { x: number; y: number }
export type StepPatch = { bond?: Bond | ''; text?: string; place?: number }

/** A route: its title, its stops on one line in the person's order, and at its end a few kept articles to go on with. Everything is changed where it is. */
export function RouteView({
  words,
  page: { route, steps, next },
  routes,
  busy,
  problem,
  onTitle,
  onSteps,
  onChange,
  onRemoveStep,
  onRemove,
  onAdd,
  onThink,
  onFind,
  onBack,
  onCross,
  onRead,
  onWalk,
}: {
  words: Words
  page: RoutePage
  /** Every route, for those an article is also in. */
  routes: Route[]
  busy: boolean
  problem?: string
  onTitle: (title: string) => void
  /** The stops as they are while one is dragged: shown, not saved. */
  onSteps: (f: (steps: Step[]) => Step[]) => void
  onChange: (id: number, c: StepPatch) => void
  onRemoveStep: (id: number) => void
  onRemove: () => void
  onAdd: (keptId: number) => void
  onThink: (text: string) => void
  /** Kept articles about some words. */
  onFind: (q: string) => Promise<NonNullable<Step['kept']>[]>
  onBack: () => void
  onCross: (route: number) => void
  onRead: (keptId: number) => void
  onWalk: () => void
}) {
  const [unfolded, setUnfolded] = useState(() => new Set<string>())
  const [open, setOpen] = useState<number>()
  // The stop being dragged, as it was.
  const [held, setHeld] = useState<{ id: number; place: number; bond: Bond | '' }>()
  const [points, setPoints] = useState<Record<string, Point>>({})
  const box = useRef<HTMLDivElement>(null)
  const title = useWords(route.title, onTitle, true)
  const items = useMemo(() => fold(steps, unfolded), [steps, unfolded])
  const side = useMemo(() => lanes(steps.map((s) => s.bond === 'contradicts')), [steps])
  const elsewhere = useMemo(() => {
    const all = new Map<number, Route[]>()
    for (const r of routes)
      if (r.id !== route.id) for (const s of r.line ?? []) if (s.kept) all.set(s.kept, [...(all.get(s.kept) ?? []), r])
    return all
  }, [routes, route.id])

  // The line passes where the stops really are: measured after every change of what is on the page.
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const measure = () => {
      const now: Record<string, Point> = {}
      const { top } = el.getBoundingClientRect()
      el.querySelectorAll<HTMLElement>('[data-item]').forEach((s) => {
        now[s.dataset.item!] = { x: laneX(s.dataset.right === 'true'), y: s.getBoundingClientRect().top - top + 22 }
      })
      setPoints((was) => (JSON.stringify(was) === JSON.stringify(now) ? was : now))
    }
    measure()
    if (!globalThis.ResizeObserver) return
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [items, side, open])

  /** What a stop bears once it is put on a side: across from the one before, it contradicts. */
  const across = (i: number, right: boolean, was: Bond | ''): Bond | '' | undefined => {
    if (i === 0 || !steps[i].kept || right === side[i]) return
    return right !== side[i - 1] ? 'contradicts' : was === 'contradicts' ? '' : was
  }
  const cross = (i: number, right: boolean) => {
    const bond = across(i, right, '')
    if (bond !== undefined) onChange(steps[i].id, { bond })
  }
  /** A stop that was moved stays on the page, not in a fold. */
  const keep = (s: Step) => setUnfolded((was) => new Set(was).add(`s${s.id}`))
  const move = (i: number, to: number) => {
    if (to < 0 || to >= steps.length) return
    glide(() => {
      keep(steps[i])
      onChange(steps[i].id, { place: to })
    })
  }
  const drag = (s: Step, i: number, x: number, y: number) => {
    const el = box.current
    if (!el) return
    const was = held ?? { id: s.id, place: i, bond: s.bond ?? '' }
    if (!held) {
      setHeld(was)
      keep(s)
    }
    const bond = across(i, x - el.getBoundingClientRect().left > 24, was.bond)
    if (bond !== undefined) onSteps((all) => all.map((o) => (o.id === s.id ? { ...o, bond: bond || undefined } : o)))
    const over = items.find((it) => {
      const r = el.querySelector(`[data-item="${it.key}"]`)?.getBoundingClientRect()
      if (!r || it.first === i) return false
      // Only past the middle of the other: two of different heights would swap back and forth.
      return it.first > i ? y > r.top + r.height / 2 && y < r.bottom : y < r.top + r.height / 2 && y > r.top
    })
    if (over) onSteps(moved(s.id, over.first > i ? over.first + over.steps.length - 1 : over.first))
  }
  const drop = (s: Step, i: number) => {
    setHeld(undefined)
    if (!held) return
    const c: StepPatch = {}
    if (i !== held.place) c.place = i
    if ((s.bond ?? '') !== held.bond) c.bond = s.bond ?? ''
    if (Object.keys(c).length) onChange(s.id, c)
  }

  const down = (p: Point, q: Point) =>
    p.x === q.x
      ? `M${p.x} ${p.y} V${q.y}`
      : `M${p.x} ${p.y} C${p.x} ${(p.y + q.y) / 2} ${q.x} ${(p.y + q.y) / 2} ${q.x} ${q.y}`
  const ahead = points.ways ?? points.thought
  const end = items.length ? points[items[items.length - 1].key] : undefined

  return (
    <div
      data-hue={hueOfRoute(route.id)}
      className="mx-auto flex w-full max-w-[46rem] flex-[1_0_auto] flex-col px-4 pt-3 lg:px-8"
    >
      <div className="flex items-center justify-between">
        <Button variant="ghost" size="sm" className="-ml-2.5 max-lg:min-h-11" onClick={onBack}>
          <Icon name="arrow-left" size="sm" />
          {words.routes}
        </Button>
        <div className="-mr-2 flex">
          {steps.length > 1 && (
            <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={onWalk}>
              <Icon name="play" size="sm" />
              {words.walkRoute}
            </Button>
          )}
          <HelpLink words={words} page="routes" topic={words.routes} />
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
            aria-label={words.removeRoute}
            title={words.removeRoute}
            onClick={onRemove}
          >
            <Icon name="trash-2" />
          </Button>
        </div>
      </div>
      <h1 className="mt-4 lg:mt-6">
        <textarea
          value={title.text}
          onChange={(e) => title.setText(e.target.value.replace(/\n/g, ' '))}
          onBlur={title.save}
          onKeyDown={(e) => {
            if (e.key !== 'Enter') return
            e.preventDefault()
            e.currentTarget.blur()
          }}
          aria-label={words.routeTitle}
          rows={1}
          maxLength={200}
          className="field-sizing-content block w-full resize-none rounded-control bg-transparent font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong outline-none lg:text-[2.75rem]"
        />
      </h1>
      <Problem>{problem}</Problem>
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
          {/* The way on, through the stops not taken yet. */}
          {end && ahead && <path d={`M${end.x} ${end.y} V${ahead.y}`} strokeWidth={4} strokeDasharray="1 10" />}
        </svg>
        <ol className="relative">
          {items.map((it) => {
            const s = it.steps[0]
            const i = it.first
            const last = i + it.steps.length - 1
            if (it.folded)
              return (
                <li key={it.key} data-item={it.key} data-right={side[last]} className="relative pl-16">
                  <button
                    type="button"
                    onClick={() => glide(() => setUnfolded(new Set(unfolded).add(it.key)))}
                    className="flex min-h-11 cursor-pointer items-center gap-2 text-meta text-muted hover:text-strong"
                  >
                    <Knot x={laneX(side[last])} />
                    {words.stops(it.steps.length)}
                  </button>
                </li>
              )
            return (
              <StopRow
                key={it.key}
                words={words}
                item={it.key}
                step={s}
                place={i}
                right={side[i]}
                open={open === s.id}
                held={held?.id === s.id}
                crossings={s.kept ? (elsewhere.get(s.kept.id) ?? []) : []}
                onOpen={(on) => setOpen(on ? s.id : undefined)}
                onChange={(c) => onChange(s.id, c)}
                onRemove={() => onRemoveStep(s.id)}
                onCross={onCross}
                onRead={() => s.kept && onRead(s.kept.id)}
                onKey={(key) => {
                  if (key === 'ArrowUp') move(i, i - 1)
                  if (key === 'ArrowDown') move(i, i + 1)
                  if (key === 'ArrowLeft') cross(i, false)
                  if (key === 'ArrowRight') cross(i, true)
                }}
                onDrag={(x, y) => drag(s, i, x, y)}
                onDrop={() => drop(s, i)}
              />
            )
          })}
        </ol>
        <Next
          // What was typed goes with the stop it was typed after.
          key={steps.at(-1)?.id ?? 0}
          words={words}
          steps={steps}
          next={next}
          right={side.at(-1) ?? false}
          busy={busy}
          onAdd={onAdd}
          onThink={onThink}
          onFind={onFind}
        />
      </div>
    </div>
  )
}

/** The stops with one of them at another place. */
export const moved = (id: number, to: number) => (steps: Step[]) => {
  const all = [...steps]
  const from = all.findIndex((s) => s.id === id)
  if (from < 0 || from === to) return steps
  all.splice(to, 0, ...all.splice(from, 1))
  return all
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
