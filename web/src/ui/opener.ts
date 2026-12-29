/** The button pressed last, and when: a menu opens beside it, whichever component draws the menu. */
let pressed: { at: number; button: Element } | undefined

if (typeof document !== 'undefined')
  document.addEventListener(
    'click',
    (e) => {
      const button = (e.target as Element | null)?.closest?.('button')
      pressed = button ? { at: performance.now(), button } : undefined
    },
    true,
  )

/** The least a menu needs below its button; with less it opens upward, if there is more there. */
const ROOM = 340

/** Where a menu opens on a computer: under the button just pressed, or over it near the foot of the window, and against
 * its end or its start, whichever keeps it in the window. Undefined on a phone, or when no button opened it. */
export function besideOpener():
  { left?: number; right?: number; top?: number; bottom?: number; max: number } | undefined {
  if (!globalThis.matchMedia?.('(min-width: 1024px)').matches) return
  if (!pressed || performance.now() - pressed.at > 400 || !pressed.button.isConnected) return
  const b = pressed.button.getBoundingClientRect()
  if (!b.width) return
  const across = b.left > innerWidth / 2 ? { right: innerWidth - b.right } : { left: b.left }
  const below = innerHeight - b.bottom - 16
  return below < ROOM && b.top > below
    ? { ...across, bottom: innerHeight - b.top + 6, max: b.top - 16 }
    : { ...across, top: b.bottom + 6, max: below }
}
