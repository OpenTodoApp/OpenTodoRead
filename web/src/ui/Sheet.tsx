import type { ReactNode } from 'react'

/** The content of a page beside the sidebar, from 1024 px: one sheet laid on the sidebar's column, as OpenTodo's inset
 * surface; whole, nothing is beside it. Its canvas is `--ot-sheet`, a little lighter in the dark. On a phone it is only the room the page fills. What holds the two is `lg:bg-sidebar`. */
export function Sheet({ whole = false, children }: { whole?: boolean; children: ReactNode }) {
  return (
    <div
      data-page
      className={`flex min-w-0 flex-1 lg:my-2 lg:me-2 lg:min-h-0 ${whole ? 'lg:ms-2' : ''} lg:overflow-hidden lg:rounded-surface lg:border lg:border-default lg:bg-surface lg:[--ot-canvas:var(--ot-sheet)] lg:shadow-2`}
    >
      {children}
    </div>
  )
}
