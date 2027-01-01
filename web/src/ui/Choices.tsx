import { useRef, type KeyboardEvent, type ReactNode } from 'react'

/** One choice among drawings, as a radio group: the arrows choose, and Tab leaves it. */
export function Choices<T extends string>({
  label,
  options,
  value,
  onChange,
  className,
  children,
}: {
  label: string
  options: { id: T; name: string }[]
  value: T
  onChange: (v: T) => void
  className: string
  children: (id: T, on: boolean) => ReactNode
}) {
  const row = useRef<HTMLDivElement>(null)
  const at = options.findIndex((o) => o.id === value)
  const move = (e: KeyboardEvent) => {
    const by = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key]
    if (!by) return
    e.preventDefault()
    const next = (at + by + options.length) % options.length
    onChange(options[next].id)
    row.current?.querySelectorAll('button')[next].focus()
  }
  return (
    <div ref={row} role="radiogroup" aria-label={label} onKeyDown={move} className={className}>
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          role="radio"
          aria-checked={o.id === value}
          aria-label={o.name}
          data-tip={o.name}
          tabIndex={o.id === value ? 0 : -1}
          onClick={() => onChange(o.id)}
          className="grid min-h-9 min-w-9 cursor-pointer place-items-center rounded-full outline-none focus-visible:ring-2 focus-visible:ring-focus max-lg:min-h-11 max-lg:min-w-11"
        >
          {children(o.id, o.id === value)}
        </button>
      ))}
    </div>
  )
}
