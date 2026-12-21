import { useState, type ReactNode } from 'react'
import type { Bucket } from './buckets'

// The marks of the stats page, drawn by hand in SVG and CSS: no chart library (AGENTS.md: keep it small). One hue, the
// accent, carries what the person did; what only arrived is neutral. Every chart has a text alternative (label), and
// a tooltip that repeats what its table or its labels already say.

function useTip() {
  const [tip, setTip] = useState<{ x: number; text: ReactNode } | null>(null)
  const box = tip && (
    <span
      aria-hidden="true"
      style={{ left: `${tip.x}%`, transform: `translateX(${tip.x > 75 ? '-100%' : tip.x < 25 ? '0' : '-50%'})` }}
      className="pointer-events-none absolute -top-2 z-raised -translate-y-full rounded-control bg-pop px-2.5 py-1.5 text-meta whitespace-nowrap text-default shadow-2"
    >
      {tip.text}
    </span>
  )
  return { setTip, box }
}

/** How the field is drawn: dots side by side in a column, the space after it, and how many articles a dot is worth. */
export type FieldShape = { across: number; gap: number; per: number; tall: number }

const step = 5

/** What became of the articles of a column: kept, opened and no more, only arrived. What was opened or kept may have
 * arrived before it: it is still a dot of the column it was read in. */
function partsOf(c: Bucket) {
  const opened = Math.max(0, c.opened - c.kept)
  return { kept: c.kept, opened, arrived: Math.max(0, c.arrived - opened - c.kept) }
}

/** Fits the columns in the width there is (wide, or a phone's) and no taller than a third of a screen: when there are
 * too many articles for a dot each, a dot is worth more of them. */
export function fieldShape(cols: Bucket[], wide: boolean): FieldShape {
  const across = Math.max(wide ? 2 : 1, Math.min(10, Math.round((wide ? 120 : 52) / cols.length)))
  const gap = across > 3 ? 5 : 2
  const rows = wide ? 34 : 44
  const totals = cols.map((c) => {
    const p = partsOf(c)
    return p.kept + p.opened + p.arrived
  })
  const most = Math.max(1, ...totals)
  const per = Math.max(1, Math.ceil(most / (rows * across)))
  // Each part is rounded up to a dot, so a column may be two dots more than its articles.
  return { across, gap, per, tall: Math.ceil((Math.ceil(most / per) + 2) / across) }
}

/** The field: a dot is an article (or as many as shape says), a column is a step of time. Kept ones are at the foot in
 * the accent, then those opened, so the strip that matters is seen inside everything that came. */
export function Field({
  cols,
  shape,
  label,
  tip,
}: {
  cols: Bucket[]
  shape: FieldShape
  label: string
  tip: (c: Bucket) => ReactNode
}) {
  const { setTip, box } = useTip()
  const { across, gap, per, tall } = shape
  const pitch = across * step + gap
  const w = cols.length * pitch - gap
  const h = tall * step
  const paths = { arrived: '', opened: '', kept: '' }
  cols.forEach((c, x) => {
    let n = 0
    const parts = partsOf(c)
    for (const kind of ['kept', 'opened', 'arrived'] as const)
      for (let i = 0; i < Math.ceil(parts[kind] / per); i++, n++) {
        const cx = x * pitch + (n % across) * step
        const cy = h - (Math.floor(n / across) + 1) * step
        paths[kind] += `M${cx + 0.5} ${cy + 2.5}a2 2 0 1 0 4 0a2 2 0 1 0 -4 0`
      }
  })
  return (
    <div className="relative" onMouseLeave={() => setTip(null)}>
      {box}
      <svg viewBox={`0 0 ${w} ${h}`} role="img" aria-label={label} className="block w-full overflow-visible">
        <path d={paths.arrived} className="fill-stat-rest" />
        <path d={paths.opened} className="fill-stat-mid" />
        <path d={paths.kept} className="fill-stat-top" />
        {cols.map((c, x) => (
          <rect
            key={c.date}
            x={x * pitch - gap / 2}
            y={0}
            width={pitch}
            height={h}
            fill="transparent"
            onMouseEnter={() => setTip({ x: ((x + 0.5) / cols.length) * 100, text: tip(c) })}
          />
        ))}
      </svg>
    </div>
  )
}

/** A column per step of time, from one baseline. */
export function Columns({
  data,
  label,
  height = 96,
  tip,
}: {
  data: { label: string; value: number; soft?: boolean }[]
  label: string
  height?: number
  tip: (label: string, value: number) => ReactNode
}) {
  const { setTip, box } = useTip()
  const most = Math.max(1, ...data.map((d) => d.value))
  return (
    <div className="relative" onMouseLeave={() => setTip(null)}>
      {box}
      <div role="img" aria-label={label} className="flex items-end gap-0.5 border-b border-default" style={{ height }}>
        {data.map((d, i) => (
          <span
            key={d.label}
            onMouseEnter={() => setTip({ x: ((i + 0.5) / data.length) * 100, text: tip(d.label, d.value) })}
            className="flex h-full min-w-0 flex-1 items-end justify-center"
          >
            <span
              className={`block w-full max-w-6 rounded-t-[4px] ${d.soft ? 'bg-stat-rest' : 'bg-stat-top'}`}
              style={{ height: d.value ? `max(2px, ${(d.value / most) * 100}%)` : 0 }}
            />
          </span>
        ))}
      </div>
    </div>
  )
}

/** A line that grows, with its wash and its last value marked. */
export function Growth({
  values,
  labels,
  label,
  height = 120,
  tip,
}: {
  values: number[]
  labels: string[]
  label: string
  height?: number
  tip: (label: string, value: number) => ReactNode
}) {
  const { setTip, box } = useTip()
  const top = Math.max(1, ...values) * 1.08
  const x = (i: number) => (values.length < 2 ? 100 : (i / (values.length - 1)) * 100)
  const y = (v: number) => 100 - (v / top) * 100
  const line = values.map((v, i) => `${i ? 'L' : 'M'}${x(i)} ${y(v)}`).join('')
  const last = values.length - 1
  return (
    <div className="relative" style={{ height }} onMouseLeave={() => setTip(null)}>
      {box}
      <svg
        viewBox="0 0 100 100"
        preserveAspectRatio="none"
        role="img"
        aria-label={label}
        className="block size-full overflow-visible"
        onMouseMove={(e) => {
          const r = e.currentTarget.getBoundingClientRect()
          const i = Math.max(0, Math.min(last, Math.round(((e.clientX - r.left) / r.width) * last)))
          setTip({ x: x(i), text: tip(labels[i], values[i]) })
        }}
      >
        <path d={`${line}L100 100L0 100Z`} className="fill-stat-top opacity-10" />
        <path d="M0 100H100" className="stroke-default" vectorEffect="non-scaling-stroke" />
        <path
          d={line}
          className="fill-none stroke-stat-top"
          strokeWidth={2}
          strokeLinejoin="round"
          strokeLinecap="round"
          vectorEffect="non-scaling-stroke"
        />
      </svg>
      <span
        aria-hidden="true"
        className="absolute size-2.5 translate-x-1/2 -translate-y-1/2 rounded-full bg-stat-top ring-2 ring-surface"
        style={{ right: 0, top: `${y(values[last] ?? 0)}%` }}
      />
    </div>
  )
}

/** The week by hours: seven rows of twenty-four cells, darker where more was read. */
export function Week({
  cells,
  days,
  label,
  tip,
}: {
  /** cells[day][hour], Monday first. */
  cells: number[][]
  days: string[]
  label: string
  tip: (day: string, hour: number, n: number) => ReactNode
}) {
  const { setTip, box } = useTip()
  const most = Math.max(1, ...cells.flat())
  return (
    <div className="relative" onMouseLeave={() => setTip(null)}>
      {box}
      <div
        role="img"
        aria-label={label}
        className="grid grid-cols-[1.75rem_repeat(24,minmax(0,1fr))] gap-0.5 text-hint text-muted"
      >
        {cells.map((row, d) => (
          <div key={days[d]} className="contents">
            <span className="self-center">{days[d]}</span>
            {row.map((n, h) => (
              <span
                key={h}
                onMouseEnter={() => setTip({ x: ((h + 2) / 25.5) * 100, text: tip(days[d], h, n) })}
                className="relative aspect-square overflow-hidden rounded-[3px] bg-stat-track"
              >
                <span className="absolute inset-0 bg-stat-top" style={{ opacity: n ? 0.18 + 0.82 * (n / most) : 0 }} />
              </span>
            ))}
          </div>
        ))}
        <span />
        {Array.from({ length: 24 }, (_, h) => (
          <span key={h} className="overflow-visible whitespace-nowrap tabular-nums">
            {h % 6 === 0 ? h : ''}
          </span>
        ))}
      </div>
    </div>
  )
}

/** Things in order of size, a bar each, its number at the end. */
export function Ranks({ rows }: { rows: { name: ReactNode; value: number; text: string; soft?: boolean }[] }) {
  const most = Math.max(1, ...rows.map((r) => r.value))
  return (
    <ul className="flex flex-col gap-2.5">
      {rows.map((r, i) => (
        <li key={i} className="flex flex-col gap-1">
          <span className="flex items-baseline gap-3 text-body text-default">
            <span className="min-w-0 flex-1 truncate">{r.name}</span>
            <span className="shrink-0 text-meta text-muted tabular-nums">{r.text}</span>
          </span>
          <span className="h-1.5 overflow-hidden rounded-full bg-stat-track">
            <span
              className={`block h-full rounded-full ${r.soft ? 'bg-stat-rest' : 'bg-stat-top'}`}
              style={{ width: `${(r.value / most) * 100}%` }}
            />
          </span>
        </li>
      ))}
    </ul>
  )
}
