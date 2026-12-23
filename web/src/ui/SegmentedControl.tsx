// A segmented control, as OpenTodo's (ui/SegmentedControl.tsx): two to five options in one row, one chosen, as a
// radio group with roving focus (arrow keys, Home and End choose).
import { useRef, type KeyboardEvent } from 'react'
import { Icon, type IconName } from './Icon'

export type SegmentOption<T extends string> = { id: T; label: string; icon?: IconName }

export function SegmentedControl<T extends string>({
  options,
  value,
  onChange,
  label,
  className = '',
}: {
  options: readonly SegmentOption<T>[]
  value: T
  onChange: (id: T) => void
  /** The group's name. */
  label: string
  className?: string
}) {
  const refs = useRef<Record<string, HTMLButtonElement | null>>({})
  const none = !options.some((o) => o.id === value)
  const move = (e: KeyboardEvent) => {
    const i = options.findIndex((o) => o.id === value)
    const next =
      e.key === 'ArrowRight' || e.key === 'ArrowDown'
        ? (i + 1) % options.length
        : e.key === 'ArrowLeft' || e.key === 'ArrowUp'
          ? (i - 1 + options.length) % options.length
          : e.key === 'Home'
            ? 0
            : e.key === 'End'
              ? options.length - 1
              : -1
    if (next < 0) return
    e.preventDefault()
    onChange(options[next].id)
    refs.current[options[next].id]?.focus()
  }
  return (
    <div
      role="radiogroup"
      aria-label={label}
      onKeyDown={move}
      className={`inline-grid max-w-full auto-cols-[minmax(0,1fr)] grid-flow-col rounded-control border border-default bg-sunken p-0.5 ${className}`}
    >
      {options.map((o, i) => {
        const on = o.id === value
        return (
          <button
            key={o.id}
            ref={(el) => {
              refs.current[o.id] = el
            }}
            type="button"
            role="radio"
            aria-checked={on}
            tabIndex={on || (none && i === 0) ? 0 : -1}
            onClick={() => !on && onChange(o.id)}
            className={`flex min-h-7 min-w-0 cursor-pointer items-center justify-center gap-1.5 truncate rounded-chip px-2.5 py-0.5 text-meta font-medium outline-none focus-visible:ring-2 focus-visible:ring-focus ${
              on ? 'bg-surface text-strong shadow-1 dark:bg-selected' : 'text-muted hover:text-default'
            }`}
          >
            {o.icon && <Icon name={o.icon} size="xs" />}
            <span className="truncate">{o.label}</span>
          </button>
        )
      })}
    </div>
  )
}
