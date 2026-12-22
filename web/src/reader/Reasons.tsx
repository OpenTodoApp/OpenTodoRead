import { Icon } from '../ui'
import type { Reason } from './reasons'

/** The weight that fills a bar: a strong signal at its usual weight, so a middling one never looks like all of it. */
const full = 6

/** Every reason of an article in whole sentences; those the signals weighed have a bar as long
 * as their weight, red when it pushed the article down. */
export function Reasons({ reasons }: { reasons: Reason[] }) {
  const top = Math.max(full, ...reasons.map((r) => Math.abs(r.weight ?? 0)))
  return (
    <ul className="flex flex-col gap-2">
      {reasons.map((r) => (
        <li key={r.text} className="flex items-center gap-2 text-meta text-default">
          <Icon name={r.icon} size="xs" className="shrink-0 text-muted" />
          <span className="min-w-0 flex-1">{r.text}</span>
          {r.weight !== undefined && <Bar share={Math.abs(r.weight) / top} against={r.weight < 0} />}
        </li>
      ))}
    </ul>
  )
}

/** A thin bar for a share from 0 to 1. */
export function Bar({ share, against, wide }: { share: number; against?: boolean; wide?: boolean }) {
  return (
    <span
      aria-hidden="true"
      className={`h-1.5 shrink-0 overflow-hidden rounded-full bg-sunken ${wide ? 'w-28 lg:w-44' : 'w-14'}`}
    >
      <span
        className={`block h-full rounded-full ${against ? 'bg-danger' : 'bg-accent'}`}
        style={{ width: `${share * 100}%` }}
      />
    </span>
  )
}
