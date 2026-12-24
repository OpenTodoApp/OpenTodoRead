import type { PointerEvent } from 'react'

// Dragging an article with a mouse or a pen, as OpenTodo's lib/dnd.ts does with its tasks: pointer events, no library.
// A press becomes a drag after a few pixels, a ghost with its title follows the pointer, and what carries `data-drop`
// under it is the target, marked `data-drop-over`. A finger has its own ways (a swipe, a hold), so it never drags.

/** How far a press moves before it is a drag. */
const LIFT = 6
/** Released closer than this to where it began, it was not meant: what appeared under the pointer gets nothing. */
const MEANT = 24
/** How close to the top or bottom of what scrolls the pointer moves it. */
const EDGE = 40

/** Follows a press on something that can be dragged. onLift hears that it became a drag, onDrop where it was let go
 * (the target's `data-drop`), onEnd that it is over, dropped or not. Escape takes it back. */
export function startDrag(
  e: PointerEvent<HTMLElement>,
  label: string,
  on: { onLift?: () => void; onDrop: (target: string) => void; onEnd?: () => void },
) {
  if (e.pointerType === 'touch' || e.button !== 0) return
  const from = { x: e.clientX, y: e.clientY }
  const source = e.currentTarget
  let ghost: HTMLElement | null = null
  let over: HTMLElement | null = null
  let at = from
  let frame = 0

  const aim = () => {
    const el = document.elementFromPoint?.(at.x, at.y)
    const far = Math.hypot(at.x - from.x, at.y - from.y) >= MEANT
    const next = (far && el?.closest<HTMLElement>('[data-drop]')) || null
    if (next === over) return
    over?.removeAttribute('data-drop-over')
    next?.setAttribute('data-drop-over', '')
    over = next
    // Over a target the ghost makes room, so what it falls on can be read.
    if (ghost) ghost.style.maxWidth = next ? '7rem' : ''
  }
  // Near an edge of the list of targets, it scrolls by itself.
  const roll = () => {
    const box = document.elementFromPoint?.(at.x, at.y)?.closest<HTMLElement>('[data-drop-scroll]')
    if (box) {
      const { top, bottom } = box.getBoundingClientRect()
      const by = at.y < top + EDGE ? -8 : at.y > bottom - EDGE ? 8 : 0
      if (by) {
        box.scrollTop += by
        aim()
      }
    }
    frame = requestAnimationFrame(roll)
  }
  const lift = () => {
    ghost = document.createElement('div')
    ghost.textContent = label
    ghost.setAttribute('aria-hidden', 'true')
    ghost.className =
      'pointer-events-none fixed top-0 left-0 z-tooltip max-w-64 truncate rounded-control border border-accent bg-pop px-3 py-1.5 text-meta font-medium text-strong shadow-2'
    document.body.append(ghost)
    document.documentElement.style.cursor = 'grabbing'
    source.setAttribute('data-dragging', '')
    on.onLift?.()
    frame = requestAnimationFrame(roll)
  }
  const move = (ev: globalThis.PointerEvent) => {
    if (ev.pointerId !== e.pointerId) return
    at = { x: ev.clientX, y: ev.clientY }
    if (!ghost) {
      if (Math.hypot(at.x - from.x, at.y - from.y) < LIFT) return
      lift()
    }
    ghost!.style.transform = `translate(${at.x + 14}px, ${at.y + 16}px)`
    aim()
  }
  const end = (drop: boolean) => {
    removeEventListener('pointermove', move)
    removeEventListener('pointerup', up)
    removeEventListener('pointercancel', cancel)
    removeEventListener('blur', cancel)
    removeEventListener('keydown', key, true)
    document.removeEventListener('selectstart', still)
    if (!ghost) return
    cancelAnimationFrame(frame)
    ghost.remove()
    document.documentElement.style.cursor = ''
    source.removeAttribute('data-dragging')
    over?.removeAttribute('data-drop-over')
    const target = over?.dataset.drop
    on.onEnd?.()
    if (drop && target !== undefined) on.onDrop(target)
  }
  const up = (ev: globalThis.PointerEvent) => {
    if (ev.pointerId !== e.pointerId) return
    if (ghost) swallowClick()
    end(true)
  }
  const cancel = () => end(false)
  const key = (ev: KeyboardEvent) => {
    if (!ghost) return
    // Nothing else hears the keys while something is held.
    ev.preventDefault()
    ev.stopImmediatePropagation()
    if (ev.key !== 'Escape') return
    addEventListener('pointerup', swallowClick, { once: true })
    end(false)
  }
  const still = (ev: Event) => ev.preventDefault()
  addEventListener('pointermove', move)
  addEventListener('pointerup', up)
  addEventListener('pointercancel', cancel)
  addEventListener('blur', cancel)
  addEventListener('keydown', key, true)
  document.addEventListener('selectstart', still)
}

/** The click that follows letting go is not one: it would open the article. */
function swallowClick() {
  const stop = (e: Event) => {
    e.stopPropagation()
    e.preventDefault()
  }
  addEventListener('click', stop, { capture: true, once: true })
  setTimeout(() => removeEventListener('click', stop, { capture: true }), 0)
}
