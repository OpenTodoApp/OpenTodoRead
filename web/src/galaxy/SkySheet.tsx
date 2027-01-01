import { useEffect, useRef, useState, type ReactNode } from 'react'
import { feel } from '../appShell'

/** How high the sheet is: a look at it, half of the sky, or all of it. */
export type Detent = 'low' | 'half' | 'full'
const detents: Detent[] = ['low', 'half', 'full']
const heightOf = (d: Detent, sky: number) =>
  Math.round(d === 'low' ? Math.min(214, sky * 0.4) : d === 'half' ? sky * 0.52 : sky - 8)

/** What is beside the sky on a computer, and over its foot on a phone: a sheet that a finger pulls up and down. Until it
 * is all up, a pull on its rows moves it; then they scroll. */
export function SkySheet({
  label,
  grip,
  at,
  onAt,
  onCovered,
  top,
  className = '',
  children,
}: {
  label: string
  /** What its handle is called. */
  grip: string
  at: Detent
  onAt: (d: Detent) => void
  /** How much of the sky it lies over, in pixels. */
  onCovered: (px: number) => void
  /** What is shown anew from its beginning when this changes. */
  top: string
  className?: string
  children: ReactNode
}) {
  const ref = useRef<HTMLElement>(null)
  const rows = useRef<HTMLDivElement>(null)
  const [sky, setSky] = useState(0)
  const [pulled, setPulled] = useState<number>()
  const press = useRef<{ y: number; from: number; moving: boolean; last: number; at: number; speed: number }>(null)

  useEffect(() => {
    const over = ref.current!.parentElement!
    const wide = matchMedia('(min-width: 1024px)')
    const measure = () => {
      const h = over.clientHeight
      setSky(h)
      // All of the sky cannot be under it: a flight lands where half is.
      onCovered(wide.matches ? 0 : heightOf(at === 'full' ? 'half' : at, h))
    }
    measure()
    const sized = new ResizeObserver(measure)
    sized.observe(over)
    return () => sized.disconnect()
  }, [at, onCovered])

  useEffect(() => {
    if (rows.current) rows.current.scrollTop = 0
  }, [top, at])

  const settle = (px: number, speed: number) => {
    const aim = px - speed * 100
    const next = detents.reduce((a, b) => (Math.abs(heightOf(b, sky) - aim) < Math.abs(heightOf(a, sky) - aim) ? b : a))
    if (next !== at) feel('selection')
    onAt(next)
  }

  return (
    <aside
      ref={ref}
      aria-label={label}
      style={{ '--sheet': sky ? `${pulled ?? heightOf(at, sky)}px` : '52%' } as React.CSSProperties}
      className={`flex min-h-0 shrink-0 flex-col bg-surface max-lg:absolute max-lg:inset-x-0 max-lg:bottom-0 max-lg:z-raised max-lg:h-(--sheet) max-lg:rounded-t-phone-card max-lg:border-t max-lg:border-default max-lg:shadow-3 lg:w-88 lg:border-l lg:border-default ${pulled === undefined ? 'motion-safe:transition-[height] duration-300 ease-calm' : ''} ${className}`}
      onPointerDown={(e) => {
        if (e.pointerType === 'mouse' && !(e.target as Element).closest('[data-grip]')) return
        const from = ref.current!.clientHeight
        press.current = { y: e.clientY, from, moving: false, last: e.clientY, at: e.timeStamp, speed: 0 }
      }}
      onPointerMove={(e) => {
        const p = press.current
        if (!p || matchMedia('(min-width: 1024px)').matches) return
        if (!p.moving) {
          if (Math.abs(e.clientY - p.y) < 7) return
          // All up, its rows scroll; only the handle moves it.
          if (at === 'full' && !(e.target as Element).closest('[data-grip]')) return
          p.moving = true
          ref.current!.setPointerCapture?.(e.pointerId)
        }
        p.speed = (e.clientY - p.last) / Math.max(1, e.timeStamp - p.at)
        p.last = e.clientY
        p.at = e.timeStamp
        setPulled(Math.max(120, Math.min(heightOf('full', sky), p.from + p.y - e.clientY)))
      }}
      onPointerUp={() => {
        const p = press.current
        press.current = null
        if (!p?.moving || pulled === undefined) return
        settle(pulled, p.speed)
        setPulled(undefined)
      }}
      onPointerCancel={() => {
        press.current = null
        setPulled(undefined)
      }}
    >
      <button
        type="button"
        data-grip
        aria-label={grip}
        aria-expanded={at !== 'low'}
        onClick={() => {
          feel('selection')
          onAt(at === 'low' ? 'half' : at === 'half' ? 'full' : 'low')
        }}
        className="relative flex h-6 w-full shrink-0 cursor-grab touch-none items-center justify-center after:absolute after:inset-x-0 after:-top-3 after:-bottom-2 lg:hidden"
      >
        <span aria-hidden="true" className="h-1 w-9 rounded-full bg-(--ot-line-strong)" />
      </button>
      <div
        ref={rows}
        className={`min-h-0 flex-1 overflow-y-auto overscroll-contain max-lg:pb-32 ${at === 'full' ? '' : 'max-lg:touch-pan-x'}`}
      >
        {children}
      </div>
    </aside>
  )
}
