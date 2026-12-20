import type { ReactNode } from 'react'

/** A sentence that says what went wrong, read out when it appears. */
export function Problem({ children }: { children?: ReactNode }) {
  if (!children) return null
  return (
    <p role="alert" className="rounded-control bg-danger-soft px-3 py-2 text-meta text-on-danger-soft">
      {children}
    </p>
  )
}
