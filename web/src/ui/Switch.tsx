// OpenTodo's switch (its web/src/ui/Switch.tsx): a setting that applies at once is a switch (role="switch"); a choice
// submitted with a form is a checkbox. A 32 × 18 px track inside the button, so a touch screen's 44 px minimum grows
// the hit area around it, never the track itself.
import type { ReactNode } from 'react'

export function Switch({
  checked,
  onChange,
  label,
  description,
  disabled,
  hideLabel,
  id,
}: {
  checked: boolean
  onChange: (checked: boolean) => void
  label: ReactNode
  description?: ReactNode
  disabled?: boolean
  /** Hide the visible label (it stays the accessible name). */
  hideLabel?: boolean
  id?: string
}) {
  return (
    <label className={`inline-flex items-start gap-3 ${disabled ? '' : 'cursor-pointer'}`}>
      <button
        id={id}
        type="button"
        role="switch"
        aria-checked={checked}
        disabled={disabled}
        onClick={() => onChange(!checked)}
        className="mt-px inline-flex shrink-0 items-center justify-center rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus disabled:cursor-not-allowed disabled:opacity-50"
      >
        <span
          aria-hidden="true"
          className={`relative inline-flex h-[1.125rem] w-8 items-center rounded-full border transition ${
            checked ? 'border-accent bg-accent' : 'border-strong bg-selected'
          }`}
        >
          <span
            className={`inline-block size-3.5 rounded-full shadow-1 transition-transform ${
              checked ? 'translate-x-[0.9375rem] bg-on-accent' : 'translate-x-px bg-muted'
            }`}
          />
        </span>
      </button>
      <span className={hideLabel ? 'sr-only' : 'min-w-0'}>
        <span className={`block text-body ${disabled ? 'text-muted' : 'text-default'}`}>{label}</span>
        {description && <span className="block text-meta text-muted">{description}</span>}
      </span>
    </label>
  )
}
