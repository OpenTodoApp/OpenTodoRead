import { useRef, type PointerEvent } from 'react'
import { feel } from '../appShell'

/** A finger held on a card, without moving, opens its sheet, as the dots do with a pointer (phone-look). Lifting it does
 * not open the article. Gives what the card listens to; nothing without onHold. */
export function useHold(onHold?: () => void) {
  const press = useRef<{ x: number; y: number; timer: number } | null>(null)
  const held = useRef(false)
  if (!onHold) return {}
  const letGo = () => {
    if (press.current) window.clearTimeout(press.current.timer)
    press.current = null
  }
  return {
    onPointerDown: (e: PointerEvent) => {
      if (e.pointerType !== 'touch') return
      held.current = false
      letGo()
      press.current = {
        x: e.clientX,
        y: e.clientY,
        timer: window.setTimeout(() => {
          held.current = true
          press.current = null
          feel('tick')
          onHold()
        }, 450),
      }
    },
    onPointerMove: (e: PointerEvent) => {
      const p = press.current
      if (p && Math.hypot(e.clientX - p.x, e.clientY - p.y) > 8) letGo()
    },
    onPointerUp: letGo,
    onPointerCancel: letGo,
    onContextMenu: (e: { preventDefault: () => void }) => {
      if (press.current || held.current) e.preventDefault()
    },
    onClickCapture: (e: { preventDefault: () => void; stopPropagation: () => void }) => {
      if (!held.current) return
      held.current = false
      e.preventDefault()
      e.stopPropagation()
    },
  }
}
