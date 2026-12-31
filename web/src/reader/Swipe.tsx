import { useRef, useState, type PointerEvent, type ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { feel } from '../appShell'

/** How far a finger moves a row before letting go decides. */
export const swipeAt = 88

/** A row a finger swipes: right puts it off for later, left skips it. Under the finger the word of what will happen,
 * which fills once it is far enough, with a tick on a phone that can. A scroll stays a scroll; a mouse never swipes.
 * Shared by the list's rows and the five, so both answer a finger the same way. */
export function Swipe({
  words,
  onLater,
  onSkip,
  className = '',
  children,
}: {
  words: Words
  /** Absent: the row does not swipe. */
  onLater?: () => void
  onSkip?: () => void
  /** The shape of the row (its radius), given to both layers. */
  className?: string
  children: ReactNode
}) {
  const [offset, setOffset] = useState(0)
  const [dragging, setDragging] = useState(false)
  const start = useRef<{ x: number; y: number; id: number } | null>(null)
  const on = !!onLater && !!onSkip

  function down(e: PointerEvent) {
    if (!on || e.pointerType !== 'touch') return
    start.current = { x: e.clientX, y: e.clientY, id: e.pointerId }
  }
  function move(e: PointerEvent) {
    const s = start.current
    if (!s || s.id !== e.pointerId) return
    const dx = e.clientX - s.x
    if (!dragging) {
      if (Math.abs(e.clientY - s.y) > Math.abs(dx)) {
        start.current = null // a scroll, not a swipe
        return
      }
      if (Math.abs(dx) < 8) return
      setDragging(true)
    }
    // Past the line it pulls harder, and a phone that can says so once.
    const past = Math.abs(dx) > swipeAt
    if (past && Math.abs(offset) <= swipeAt) feel('tick')
    setOffset(past ? Math.sign(dx) * (swipeAt + (Math.abs(dx) - swipeAt) * 0.35) : dx)
  }
  function up() {
    if (!start.current) return
    start.current = null
    setDragging(false)
    if (offset > swipeAt) onLater?.()
    else if (offset < -swipeAt) onSkip?.()
    setOffset(0)
  }
  function cancel() {
    start.current = null
    setDragging(false)
    setOffset(0)
  }

  const swipe = offset > 0 ? 'later' : offset < 0 ? 'skip' : null
  const armed = Math.abs(offset) > swipeAt
  return (
    <div className={`relative ${className}`}>
      {swipe && (
        <div
          aria-hidden="true"
          className={`absolute inset-0 flex items-center px-5 text-meta font-medium transition-colors duration-(--duration-ui) ${className} ${
            swipe === 'later'
              ? `justify-start ${armed ? 'bg-accent text-on-accent' : 'bg-accent-soft text-on-accent-soft'}`
              : `justify-end ${armed ? 'bg-danger text-on-accent' : 'bg-sunken text-default'}`
          }`}
        >
          <span
            className={`flex items-center gap-2 transition-transform duration-(--duration-ui) ease-spring ${armed ? 'scale-110' : 'scale-90'}`}
          >
            <Icon name={swipe === 'later' ? 'clock' : 'chevrons-right'} />
            {swipe === 'later' ? words.readLater : words.skip}
          </span>
        </div>
      )}
      <div
        className={`relative touch-pan-y ${className} ${offset ? 'bg-surface' : ''} ${dragging ? '' : 'transition-transform duration-(--duration-emphasis) ease-spring'}`}
        style={offset ? { transform: `translateX(${offset}px)` } : undefined}
        onPointerDown={down}
        onPointerMove={move}
        onPointerUp={up}
        onPointerCancel={cancel}
      >
        {children}
      </div>
    </div>
  )
}
