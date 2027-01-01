import type { TableSeen } from '../api'
import { WIDE } from './cards'

/** How tall a card is in the small drawing, where its words are not known. */
const TALL = { article: 96, quote: 116, note: 84, heading: 40 } as const

/** A table drawn small: where its cards are and their colours. */
export function Mini({ dots, className = '' }: { dots: TableSeen['dots']; className?: string }) {
  const boxes = dots.map((d) => ({ ...d, w: d.kind === 'heading' ? 220 : WIDE[d.kind], h: TALL[d.kind] }))
  const x = Math.min(...boxes.map((b) => b.x))
  const y = Math.min(...boxes.map((b) => b.y))
  const wide = Math.max(...boxes.map((b) => b.x + b.w)) - x
  const high = Math.max(...boxes.map((b) => b.y + b.h)) - y
  // A few cards are drawn as if the table were larger, or one would fill the picture.
  const w = Math.max(wide, 1000)
  const h = Math.max(high, 600)
  return (
    <svg
      aria-hidden="true"
      viewBox={
        boxes.length ? `${x - (w - wide) / 2 - 60} ${y - (h - high) / 2 - 60} ${w + 120} ${h + 120}` : '0 0 10 6'
      }
      className={className}
    >
      {boxes.map((b, i) => (
        <rect
          key={i}
          data-hue={b.hue}
          x={b.x}
          y={b.y}
          width={b.w}
          height={b.h}
          rx={16}
          vectorEffect="non-scaling-stroke"
          className={
            b.kind === 'heading'
              ? 'fill-(--ot-muted)'
              : b.kind === 'note' && b.hue
                ? 'note-hue fill-hue-soft stroke-(--ot-border)'
                : b.kind === 'quote'
                  ? 'fill-(--ot-highlight) stroke-(--ot-border)'
                  : 'fill-(--ot-surface) stroke-(--ot-line-strong)'
          }
        />
      ))}
    </svg>
  )
}
