// Pulling a page past its edge on a phone: down from its top to refresh, up from the end of an article for the next. Ported from OpenTodo's pull to sync (web/src/app/pullGesture.ts there): a finger that
// pulls the page down from its top asks the sources for what is new. Touch events only, so a mouse, a trackpad or a
// wheel never starts it, and listened to on the window only while one eligible touch is down. It leaves alone what
// another gesture owns: a card's swipe and the edge swipe (a sideways move), a scroller inside the page, a focused text
// field, a selection, a handle with `touch-action: none` and an open dialog.

/** The edge a page is pulled past. */
export type Edge = 'top' | 'end'

/** The gesture's numbers. */
export const PULL = {
  /** Downward finger travel that takes the gesture. */
  lock: 12,
  /** Sideways travel that gives the gesture to a swipe. */
  lockX: 10,
  /** A finger that lands this close to the left edge is the edge swipe's. */
  edge: 24,
  /** The mark moves this much per pixel of finger travel. */
  resistance: 0.5,
  /** The mark's travel from which a release refreshes. */
  threshold: 64,
  /** The mark never travels further. */
  max: 96,
} as const

/** What is known when a finger lands. */
export interface PullStart {
  touches: number
  /** Where the finger landed, from the left edge. */
  x: number
  /** How far the page is from that edge. */
  away: number
  /** A refresh is still running. */
  busy: boolean
  /** A dialog or a sheet is open. */
  modal: boolean
  /** Text is selected. */
  selecting: boolean
  /** Something under the finger has its own vertical gesture (`ownsTouch`). */
  owned: boolean
}

/** Whether a touch may become a pull: one finger, on a page at its edge, that nothing else owns. */
export function pullStarts(s: PullStart): boolean {
  return s.touches === 1 && s.away <= 1 && s.x >= PULL.edge && !s.busy && !s.modal && !s.selecting && !s.owned
}

/** Whether the move so far is a pull, belongs to something else ('leave'), or is undecided. A pull is at least twice
 * as far along as sideways. */
export function pullLockOf(dx: number, dy: number): 'pull' | 'leave' | null {
  if (Math.abs(dx) >= PULL.lockX) return 'leave'
  if (dy < PULL.lock) return null
  return dy >= 2 * Math.abs(dx) ? 'pull' : 'leave'
}

/** The mark's travel for a finger travel: damped, never negative, clamped. */
export function pullOffset(dy: number): number {
  return Math.max(0, Math.min(PULL.max, dy * PULL.resistance))
}

/** Whether a release at this travel refreshes. */
export const pullFires = (offset: number): boolean => offset >= PULL.threshold

/** Whether something between the touched element and the page has its own vertical gesture. */
export function ownsTouch(target: Element | null, page: Element): boolean {
  const active = page.ownerDocument.activeElement
  for (let el = target; el && el !== page; el = el.parentElement) {
    if (el === active && el.matches('input, textarea, select, [contenteditable]')) return true
    if (el.matches('dialog[open], [role="dialog"], [aria-modal="true"]')) return true
    const style = getComputedStyle(el)
    if (style.touchAction === 'none') return true
    if ((style.overflowY === 'auto' || style.overflowY === 'scroll') && el.scrollHeight > el.clientHeight) return true
  }
  return false
}

export interface PullHandlers {
  busy: () => boolean
  /** Every move once the gesture is a pull: the mark's travel. */
  onPull: (offset: number) => void
  /** The pull ended: `fire` when it was released past the threshold. */
  onEnd: (fire: boolean) => void
}

const touchOf = (list: TouchList, id: number): Touch | undefined => Array.from(list).find((t) => t.identifier === id)

/** Watches the page for pulls; returns a function that stops watching. */
export function watchPull(page: HTMLElement, h: PullHandlers, edge: Edge = 'top'): () => void {
  const doc = page.ownerDocument
  const win = doc.defaultView!
  const way = edge === 'top' ? 1 : -1
  const away = () => {
    const el = doc.scrollingElement
    if (!el) return 0
    return edge === 'top' ? el.scrollTop : el.scrollHeight - el.clientHeight - el.scrollTop
  }
  let abort: () => void = () => {}
  const start = (e: TouchEvent) => {
    abort()
    const first = e.touches[0]
    if (!first) return
    const selection = doc.getSelection()
    const eligible = pullStarts({
      touches: e.touches.length,
      x: first.clientX,
      away: away(),
      busy: h.busy(),
      modal: !!doc.querySelector('dialog[open], [aria-modal="true"]'),
      selecting: !!selection && !selection.isCollapsed,
      owned: ownsTouch(e.target instanceof Element ? e.target : null, page),
    })
    if (!eligible) return
    const id = first.identifier
    const x0 = first.clientX
    const y0 = first.clientY
    let taken = false
    let offset = 0
    const end = (fire: boolean) => {
      abort = () => {}
      win.removeEventListener('touchmove', move)
      win.removeEventListener('touchend', up)
      win.removeEventListener('touchcancel', cancel)
      if (taken) h.onEnd(fire)
    }
    const move = (ev: TouchEvent) => {
      const p = touchOf(ev.touches, id)
      if (!p || ev.touches.length > 1 || away() > 1 || ev.defaultPrevented) return end(false)
      const dy = way * (p.clientY - y0)
      if (!taken) {
        const lock = pullLockOf(p.clientX - x0, dy)
        if (lock === 'leave') return end(false)
        if (!lock) return
        taken = true
      }
      if (ev.cancelable) ev.preventDefault()
      offset = pullOffset(dy)
      h.onPull(offset)
    }
    const up = (ev: TouchEvent) => {
      if (!touchOf(ev.touches, id)) end(pullFires(offset))
    }
    const cancel = () => end(false)
    win.addEventListener('touchmove', move, { passive: false })
    win.addEventListener('touchend', up)
    win.addEventListener('touchcancel', cancel)
    abort = cancel
  }
  page.addEventListener('touchstart', start, { passive: true })
  return () => {
    abort()
    page.removeEventListener('touchstart', start)
  }
}
