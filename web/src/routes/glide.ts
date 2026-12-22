import { flushSync } from 'react-dom'

/** A change that glides: what has a view-transition-name in both flies to its new place. At once where the browser
 * cannot, or the person asked for less motion. */
export function glide(change: () => void) {
  if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return change()
  // A transition cut short by the next one is refused; the change was made all the same.
  document.startViewTransition(() => flushSync(change)).finished.catch(() => {})
}
