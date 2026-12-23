import { useSyncExternalStore } from 'react'

/** How large and how wide articles are on this device (it is about its screen and who holds it, so it is not on the
 * server). The styles read it from the root: --read-scale, --read-width and --read-pane (index.css, Reader). */
export const TEXT_SIZES = ['default', 'large', 'larger', 'largest'] as const
export type TextSize = (typeof TEXT_SIZES)[number]
export const TEXT_WIDTHS = ['narrow', 'default', 'wide'] as const
export type TextWidth = (typeof TEXT_WIDTHS)[number]
export type TextLook = { size: TextSize; width: TextWidth }

/** OpenTodo's steps (its src/lib/textSize.ts). */
export const textScale: Record<TextSize, number> = { default: 1, large: 1.125, larger: 1.25, largest: 1.5 }
/** The widest an article's column gets, and what the article's side of the window takes when nobody sized it. */
const room: Record<TextWidth, { text: string; pane: string } | null> = {
  narrow: { text: '30rem', pane: '' },
  default: null,
  wide: { text: '54rem', pane: '54rem' },
}

const key = 'otr.text'
const usual: TextLook = { size: 'default', width: 'default' }

function read(): TextLook {
  try {
    const c = JSON.parse(localStorage.getItem(key) ?? '{}') as Partial<TextLook> | null
    return {
      size: TEXT_SIZES.find((s) => s === c?.size) ?? 'default',
      width: TEXT_WIDTHS.find((w) => w === c?.width) ?? 'default',
    }
  } catch {
    return usual
  }
}

function apply(look: TextLook) {
  const props = {
    '--read-scale': look.size === 'default' ? '' : String(textScale[look.size]),
    '--read-width': room[look.width]?.text ?? '',
    '--read-pane': room[look.width]?.pane ?? '',
  }
  for (const [name, value] of Object.entries(props)) document.documentElement.style.setProperty(name, value)
}

let now = read()
apply(now)
const watchers = new Set<() => void>()

function show(next: TextLook) {
  now = next
  apply(now)
  for (const w of watchers) w()
}

export function setTextLook(change: Partial<TextLook>) {
  show({ ...now, ...change })
  try {
    localStorage.setItem(key, JSON.stringify(now))
  } catch {
    /* no room, or not allowed: it still applies until the app is closed */
  }
}

// Another window of Read on the same device.
addEventListener('storage', (e) => {
  if (e.key === key || e.key === null) show(read())
})

export function useTextLook(): TextLook {
  return useSyncExternalStore(
    (w) => {
      watchers.add(w)
      return () => watchers.delete(w)
    },
    () => now,
  )
}
