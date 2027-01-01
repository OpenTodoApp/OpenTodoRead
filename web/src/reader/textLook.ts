import { useSyncExternalStore } from 'react'

/** How large, how wide, how far apart, in which type and whether in pages articles are on this device (it is about its screen and who holds it, so it is not on the
 * server). The styles read it from the root: --read-scale, --read-width, --read-pane, --read-leading and --read-font (index.css, Reader). */
export const TEXT_SIZES = ['default', 'large', 'larger', 'largest'] as const
export type TextSize = (typeof TEXT_SIZES)[number]
export const TEXT_WIDTHS = ['narrow', 'default', 'wide'] as const
export type TextWidth = (typeof TEXT_WIDTHS)[number]
export const TEXT_SPACINGS = ['tight', 'default', 'airy'] as const
export type TextSpacing = (typeof TEXT_SPACINGS)[number]
/** The typefaces to read in: the device's serif, or one that comes with Read, loaded once it is chosen (index.css). */
export const TEXT_FACES = ['default', 'literata', 'inter', 'atkinson'] as const
export type TextFace = (typeof TEXT_FACES)[number]
/** Whether the names that lead to other articles have a line under them is `names` (atlas/quietNames.ts).
 * Whether the text scrolls or is turned a page at a time (Pages.tsx). */
export const TEXT_FLOWS = ['scroll', 'pages'] as const
export type TextFlow = (typeof TEXT_FLOWS)[number]
export type TextLook = {
  size: TextSize
  width: TextWidth
  spacing: TextSpacing
  face: TextFace
  flow: TextFlow
  names: boolean
}

const leading: Record<TextSpacing, string> = { tight: '0.88', default: '', airy: '1.16' }
export const faces: Record<TextFace, string> = {
  default: '',
  literata: "'OpenTodo Literata', ui-serif, Georgia, serif",
  inter: 'var(--font-sans)',
  atkinson: "'OpenTodo Atkinson', var(--font-sans)",
}

/** OpenTodo's steps (its src/lib/textSize.ts). */
export const textScale: Record<TextSize, number> = { default: 1, large: 1.125, larger: 1.25, largest: 1.5 }
/** The widest an article's column gets, and what the article's side of the window takes when nobody sized it. */
const room: Record<TextWidth, { text: string; pane: string } | null> = {
  narrow: { text: '30rem', pane: '' },
  default: null,
  wide: { text: '54rem', pane: '54rem' },
}

const key = 'otr.text'
const usual: TextLook = {
  size: 'default',
  width: 'default',
  spacing: 'default',
  face: 'default',
  flow: 'scroll',
  names: true,
}

function read(): TextLook {
  try {
    const c = JSON.parse(localStorage.getItem(key) ?? '{}') as Partial<TextLook> | null
    return {
      size: TEXT_SIZES.find((s) => s === c?.size) ?? 'default',
      width: TEXT_WIDTHS.find((w) => w === c?.width) ?? 'default',
      spacing: TEXT_SPACINGS.find((s) => s === c?.spacing) ?? 'default',
      face: TEXT_FACES.find((f) => f === c?.face) ?? 'default',
      flow: TEXT_FLOWS.find((f) => f === c?.flow) ?? 'scroll',
      names: c?.names !== false,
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
    '--read-leading': leading[look.spacing],
    '--read-font': faces[look.face],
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
