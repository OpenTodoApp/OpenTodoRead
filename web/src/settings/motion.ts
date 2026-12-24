import { flushSync } from 'react-dom'

// The way into the settings and back, as OpenTodo's page transitions (its app/pageTransition.ts): going deeper, the new
// page slides in from the end edge; coming back, it slides out. The sidebar, the player and the bars stay where they
// are. The styles are in index.css (`:root[data-nav]`).

let running: ViewTransition | null = null
// Keys typed right after a shortcut must reach the page they lead to: a change made from the keyboard is at once.
let byKey = false
let still = false

addEventListener('keydown', () => (byKey = true), { capture: true })
addEventListener('pointerdown', () => (byKey = false), { capture: true, passive: true })

/** Runs a change of page with no slide: what follows needs the new page there, such as the focus on its field. */
export function atOnce(change: () => void) {
  still = true
  try {
    change()
  } finally {
    still = false
  }
}

/** Shows a page `by` levels deeper than the last (less than none: back), sliding where the browser can and the person
 * has not asked for less motion. */
export function slide(by: number, show: () => void) {
  running?.skipTransition()
  if (
    !by ||
    still ||
    byKey ||
    !document.startViewTransition ||
    document.visibilityState === 'hidden' ||
    matchMedia('(prefers-reduced-motion: reduce)').matches
  )
    return show()
  const root = document.documentElement
  root.dataset.nav = by > 0 ? 'forward' : 'back'
  const mine = document.startViewTransition(() => flushSync(show))
  running = mine
  // One cut short by the next is refused: its page was shown all the same.
  mine.ready.catch(() => {})
  mine.finished
    .catch(() => {})
    .finally(() => {
      if (running !== mine) return
      running = null
      delete root.dataset.nav
    })
}
