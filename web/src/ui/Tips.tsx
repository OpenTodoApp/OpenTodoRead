// The tips of the whole app, one layer mounted once. A control that is only an icon shows its accessible name by
// itself, with its key (`aria-keyshortcuts`); anything else says more with `data-tip`. Under a mouse it waits a moment,
// and not between one control and the next; a control reached from the keyboard shows it at once; a finger never sees
// it. The look and the times are OpenTodo's (its ui/Tooltip.tsx). Screens never use the browser's `title`.
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Kbd } from './Kbd'

const WAIT = 400
/** After a tip closes, the next one opens at once for this long. */
const WARM = 300
const GAP = 6
const EDGE = 8

interface Tip {
  anchor: Element
  text: string
  keys?: string
}

/** What to say about what is under the pointer or has the focus, if anything. */
function tipOf(target: EventTarget | null): Tip | null {
  const anchor = target instanceof Element ? target.closest('[data-tip], button, a') : null
  if (!anchor) return null
  const text =
    anchor.getAttribute('data-tip') ?? (anchor.textContent?.trim() ? null : anchor.getAttribute('aria-label'))
  return text ? { anchor, text, keys: anchor.getAttribute('aria-keyshortcuts') ?? undefined } : null
}

export function Tips() {
  const [tip, setTip] = useState<Tip | null>(null)
  const box = useRef<HTMLDivElement>(null)

  useEffect(() => {
    let timer = 0
    let near: Element | null = null
    let shown = false
    let closed = -Infinity
    let byKeyboard = false

    function hide() {
      clearTimeout(timer)
      if (shown) closed = performance.now()
      shown = false
      setTip(null)
    }
    function show(next: Tip) {
      shown = true
      setTip(next)
    }
    function over(e: PointerEvent) {
      if (e.pointerType === 'touch') return
      const next = tipOf(e.target)
      if ((next?.anchor ?? null) === near) return
      near = next?.anchor ?? null
      hide()
      if (next) timer = window.setTimeout(show, performance.now() - closed < WARM ? 0 : WAIT, next)
    }
    function left(e: PointerEvent) {
      if (e.relatedTarget) return
      near = null
      hide()
    }
    function pressed() {
      byKeyboard = false
      hide()
    }
    function key(e: KeyboardEvent) {
      byKeyboard = e.key === 'Tab' || e.key.startsWith('Arrow')
      hide()
    }
    function focused(e: FocusEvent) {
      const next = byKeyboard ? tipOf(e.target) : null
      if (next) show(next)
    }
    document.addEventListener('pointerover', over)
    document.addEventListener('pointerout', left)
    document.addEventListener('pointerdown', pressed, true)
    document.addEventListener('keydown', key, true)
    document.addEventListener('focusin', focused)
    document.addEventListener('scroll', hide, true)
    return () => {
      clearTimeout(timer)
      document.removeEventListener('pointerover', over)
      document.removeEventListener('pointerout', left)
      document.removeEventListener('pointerdown', pressed, true)
      document.removeEventListener('keydown', key, true)
      document.removeEventListener('focusin', focused)
      document.removeEventListener('scroll', hide, true)
    }
  }, [])

  useLayoutEffect(() => {
    const el = box.current
    if (!tip || !el) return
    // As a popover it is above everything, a modal dialog too.
    el.showPopover?.()
    const anchor = tip.anchor
    function place() {
      if (!el) return
      const a = anchor.getBoundingClientRect()
      const b = el.getBoundingClientRect()
      const beside = anchor.getAttribute('data-tip-side') === 'right'
      const below = a.bottom + GAP
      const top = beside
        ? a.top + (a.height - b.height) / 2
        : below + b.height > innerHeight - EDGE
          ? a.top - GAP - b.height
          : below
      const left = beside ? a.right + GAP : a.left + (a.width - b.width) / 2
      el.style.top = `${Math.max(EDGE, top)}px`
      el.style.left = `${Math.max(EDGE, Math.min(left, innerWidth - EDGE - b.width))}px`
    }
    place()
    // A tip open before the web font arrived grows with it.
    const grown = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(place)
    grown?.observe(el)
    // A name is read out already; anything more is the control's description.
    const describes = anchor.getAttribute('aria-label') !== tip.text && !anchor.hasAttribute('aria-describedby')
    if (describes) anchor.setAttribute('aria-describedby', el.id)
    return () => {
      grown?.disconnect()
      if (describes) anchor.removeAttribute('aria-describedby')
    }
  }, [tip])

  if (!tip) return null
  return (
    <div
      ref={box}
      id="tip"
      role="tooltip"
      popover="manual"
      className="pointer-events-none fixed inset-auto z-tooltip m-0 flex max-w-64 items-center gap-1.5 rounded-chip border border-strong bg-pop px-2 py-1 text-meta wrap-anywhere text-default shadow-3"
    >
      {tip.text}
      {tip.keys && <Kbd>{tip.keys}</Kbd>}
    </div>
  )
}
