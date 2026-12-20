import type { InputHTMLAttributes } from 'react'
import { useId } from 'react'

/** A labelled text field, with an optional hint under it. */
export function Field({
  label,
  hint,
  className = '',
  ...rest
}: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string }) {
  const id = useId()
  return (
    <div className={`flex flex-col gap-1.5 ${className}`}>
      <label htmlFor={id} className="text-meta font-medium text-default">
        {label}
      </label>
      <input id={id} className="ui-input" aria-describedby={hint ? id + '-hint' : undefined} {...rest} />
      {hint && (
        <p id={id + '-hint'} className="text-meta text-muted">
          {hint}
        </p>
      )}
    </div>
  )
}
