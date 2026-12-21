// The drag edge of a column (OpenTodo's sidebar and panel resizers, web/src/app): a focusable separator on the edge of
// the column it sizes, its value the column's width in rem. Drag it, use the arrows, Home and End, or click it to go
// between the widest and the usual width (WCAG 2.2 2.5.7: a drag has a way without dragging).
import { useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'

const rem = () => parseFloat(getComputedStyle(document.documentElement).fontSize) || 16

export function Resizer({
  label,
  edge,
  min,
  usual,
  max,
  onWidth,
}: {
  label: string
  /** The edge of the column the handle is on. The column is the handle's parent, positioned, as wide as `--col-w`. */
  edge: 'left' | 'right'
  min: number
  /** The width before the person chose one, about: the column's own rule decides. */
  usual: number
  /** The widest, given the width of what holds the column. */
  max: (room: number) => number
  /** The width chosen, in rem; nothing goes back to the usual one. */
  onWidth: (width?: number) => void
}) {
  const [seen, setSeen] = useState({ now: usual, max: usual })
  const self = useRef<HTMLDivElement>(null)
  const drag = useRef<{ x: number; width: number; moved?: number } | null>(null)

  /** The column as it is on screen: its rule may hold it narrower than what was chosen. */
  function measure(el: HTMLElement) {
    const column = el.parentElement!
    const now = column.getBoundingClientRect().width / rem()
    return { now, max: Math.max(min, max(column.parentElement!.clientWidth / rem())) }
  }
  // What a screen reader is told is what is on screen, from the start.
  // oxlint-disable-next-line react-hooks/exhaustive-deps
  useLayoutEffect(() => setSeen(measure(self.current!)), [])
  const within = (width: number, widest: number) => Math.round(Math.min(widest, Math.max(min, width)) * 10) / 10

  function choose(width: number, widest: number) {
    const w = within(width, widest)
    setSeen({ now: w, max: widest })
    onWidth(w)
  }
  function toggle(el: HTMLElement) {
    const m = measure(el)
    if (m.now < m.max - 0.2) return choose(m.max, m.max)
    setSeen({ ...m, now: usual })
    onWidth(undefined)
  }

  function onPointerDown(e: PointerEvent<HTMLDivElement>) {
    if (e.button !== 0) return
    e.preventDefault() // no text is selected while dragging
    e.currentTarget.setPointerCapture?.(e.pointerId)
    drag.current = { x: e.clientX, width: measure(e.currentTarget).now }
  }
  // While dragging only the column's own style changes: what it holds is drawn again once, at the end.
  function onPointerMove(e: PointerEvent<HTMLDivElement>) {
    const d = drag.current
    if (!d || (d.moved === undefined && Math.abs(e.clientX - d.x) < 4)) return
    const by = ((e.clientX - d.x) / rem()) * (edge === 'right' ? 1 : -1)
    d.moved = within(d.width + by, measure(e.currentTarget).max)
    e.currentTarget.parentElement!.style.setProperty('--col-w', `${d.moved}rem`)
  }
  function onPointerEnd(e: PointerEvent<HTMLDivElement>) {
    const d = drag.current
    drag.current = null
    if (!d) return
    if (d.moved !== undefined) choose(d.moved, measure(e.currentTarget).max)
    else if (e.type === 'pointerup') toggle(e.currentTarget)
  }

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    const m = measure(e.currentTarget)
    const step = edge === 'right' ? 1 : -1
    if (e.key === 'ArrowRight') choose(m.now + step, m.max)
    else if (e.key === 'ArrowLeft') choose(m.now - step, m.max)
    else if (e.key === 'Home') choose(min, m.max)
    else if (e.key === 'End') choose(m.max, m.max)
    else if (e.key === 'Enter') toggle(e.currentTarget)
    else return
    e.preventDefault()
    e.stopPropagation()
  }

  return (
    <div
      ref={self}
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      aria-valuemin={min}
      aria-valuemax={Math.round(seen.max)}
      aria-valuenow={Math.round(seen.now)}
      tabIndex={0}
      onFocus={(e) => setSeen(measure(e.currentTarget))}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerEnd}
      onPointerCancel={onPointerEnd}
      onKeyDown={onKeyDown}
      className={`group/resizer absolute inset-y-0 z-sticky hidden w-2 cursor-col-resize touch-none outline-none lg:block pointer-coarse:w-6 ${edge === 'right' ? 'right-0 translate-x-1/2' : 'left-0 -translate-x-1/2'}`}
    >
      <span className="absolute inset-y-0 left-1/2 w-0.5 -translate-x-1/2 transition-colors duration-(--duration-ui) group-hover/resizer:bg-accent group-focus-visible/resizer:bg-accent group-active/resizer:bg-accent" />
    </div>
  )
}
