import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode } from 'react'
import { useId } from 'react'

/** The app's buttons: one main action per screen is `act`; the rest are quiet. */
export function Button({
  kind = 'quiet',
  className = '',
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { kind?: 'act' | 'quiet' | 'plain' }) {
  const look = {
    act: 'bg-act text-on-act hover:brightness-110 px-4 py-2 rounded-lg font-medium',
    quiet: 'bg-well text-ink hover:bg-line px-3 py-1.5 rounded-lg',
    plain: 'text-link hover:underline px-1',
  }[kind]
  return (
    <button
      type="button"
      className={`${look} disabled:opacity-50 disabled:cursor-default cursor-pointer ${className}`}
      {...rest}
    />
  )
}

export function Field({
  label,
  hint,
  ...rest
}: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string }) {
  const id = useId()
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      <input
        id={id}
        className="rounded-lg border border-edge/50 bg-card px-3 py-2 text-ink placeholder:text-soft"
        aria-describedby={hint ? id + '-hint' : undefined}
        {...rest}
      />
      {hint && (
        <p id={id + '-hint'} className="text-sm text-soft">
          {hint}
        </p>
      )}
    </div>
  )
}

/** A sentence that says what went wrong, read out when it appears. */
export function Problem({ children }: { children?: ReactNode }) {
  if (!children) return null
  return (
    <p role="alert" className="rounded-lg bg-red px-3 py-2 text-sm text-on-red">
      {children}
    </p>
  )
}

export function Logo({ size = 28 }: { size?: number }) {
  return <img src="/icon.svg" alt="" width={size} height={size} />
}
