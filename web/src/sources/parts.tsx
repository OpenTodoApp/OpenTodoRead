import type { Source } from '../api'
import { hueOf } from '../ui'

/** A source's first letter on its own colour: with two hundred sources, a face is found faster than a name. */
export function SourceAvatar({ name, size = 'md' }: { name: string; size?: 'md' | 'lg' }) {
  return (
    <span
      aria-hidden="true"
      data-hue={hueOf(name)}
      className={`grid shrink-0 place-items-center rounded-control bg-hue-soft font-semibold text-hue ${size === 'lg' ? 'size-12 text-h3' : 'size-8 text-meta'}`}
    >
      {[...name.trim()][0]?.toUpperCase() ?? '·'}
    </span>
  )
}

/** Eight weeks of articles as small bars, the part opened filled: how much a source writes, and if it went quiet. */
export function Spark({ weeks, opened, label }: { weeks: number[]; opened: number[]; label: string }) {
  const top = Math.max(1, ...weeks)
  return (
    <span role="img" aria-label={label} className="flex h-6 items-end gap-0.5">
      {weeks.map((w, i) => (
        <span
          key={i}
          className={`flex w-1.5 flex-col justify-end overflow-hidden rounded-sm ${w === 0 ? 'bg-stat-track' : 'bg-accent-soft'}`}
          style={{ height: `${Math.max(14, (w / top) * 100)}%` }}
        >
          <span className="block w-full bg-accent" style={{ height: `${w ? ((opened[i] ?? 0) / w) * 100 : 0}%` }} />
        </span>
      ))}
    </span>
  )
}

/** The share of a source the person opened in 30 days: the number most people never know about their sources. */
export function Meter({ opened, articles, label }: { opened: number; articles: number; label: string }) {
  const share = articles ? opened / articles : 0
  return (
    <span role="img" aria-label={label} className="flex items-center gap-2">
      <span className="h-1.5 w-12 overflow-hidden rounded-full bg-stat-track">
        <span
          className="block h-full rounded-full bg-accent"
          style={{ width: `${share ? Math.max(8, share * 100) : 0}%` }}
        />
      </span>
      <span className="w-9 text-end text-meta text-muted tabular-nums">
        {articles ? `${Math.round(share * 100)}%` : '–'}
      </span>
    </span>
  )
}

/** The eight weeks large, for the card of one source. */
export function WeeksChart({ source: s, label }: { source: Source; label: string }) {
  const weeks = s.weeks ?? []
  const opened = s.openedWeeks ?? []
  const top = Math.max(1, ...weeks)
  return (
    <div role="img" aria-label={label} className="flex h-24 items-end gap-1.5">
      {weeks.map((w, i) => (
        <span key={i} className="flex h-full flex-1 flex-col justify-end">
          <span
            className={`flex flex-col justify-end overflow-hidden rounded-t-sm ${w ? 'bg-accent-soft' : 'bg-stat-track'}`}
            style={{ height: `${Math.max(4, (w / top) * 100)}%` }}
          >
            <span className="block w-full bg-accent" style={{ height: `${w ? ((opened[i] ?? 0) / w) * 100 : 0}%` }} />
          </span>
        </span>
      ))}
    </div>
  )
}

/** The host of an address, without www. */
export function siteOf(address: string): string {
  try {
    return new URL(address).hostname.replace(/^www\./, '')
  } catch {
    return address
  }
}
