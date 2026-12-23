import { checkTheme, deriveTheme, type ThemeDocument } from './kit/theme-kit.js'

/** What a theme looks like: the properties of the page's root, the browser's bar, and how many pairs of colours have
 * low contrast. */
export type Look = { props: Record<string, string>; bar: string; low: number }

/** The kit's answer for a theme. Heavy (the kit, and up to a second for some themes), so it runs in measure's worker. */
export function derive(doc: ThemeDocument): Look {
  const r = deriveTheme(doc)
  const props: Record<string, string> = {}
  for (const [name, value] of Object.entries(r.tokens)) props[`--ot-${name}`] = value
  for (const [step, px] of Object.entries(r.radius ?? {})) props[`--ot-radius-${step}`] = `${px}px`
  if (r.font) props['--ot-font'] = r.font
  if (r.list) props['--ot-text-list'] = `${r.list / 16}rem`
  return { props, bar: r.bar, low: checkTheme(r).length }
}
