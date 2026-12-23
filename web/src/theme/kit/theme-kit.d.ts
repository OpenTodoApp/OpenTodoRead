// The types of what Read uses of theme-kit.js; the rest of the kit is in OpenTodo's web/src/lib/theme/kit.ts.
export type ThemeDocument = {
  opentodoTheme: number
  id: string
  name: string
  author: string
  licence: string
  source?: string
  kind: 'light' | 'dark'
  seeds: { canvas: string; surface: string; text: string; accent: string; [seed: string]: string }
  tokens?: Record<string, string>
  [key: string]: unknown
}
export type ThemeResult = { ok: true; doc: ThemeDocument } | { ok: false; error: string; path: string }
export type LinkResult =
  | { ok: true; docs: ThemeDocument[] }
  | {
      ok: false
      code: 'version' | 'incomplete' | 'too-large' | 'kinds' | 'browser' | 'document'
      error?: string
      path?: string
    }
export type ResolvedTheme = {
  /** By name without `--ot-`. */
  tokens: Record<string, string>
  /** The browser's bar. */
  bar: string
  radius?: Record<string, number>
  font?: string
  list?: number
}

/** A theme file: comments and trailing commas are allowed. */
export function readTheme(text: string): ThemeResult
/** A document as written. */
export function parseTheme(text: string): ThemeResult
/** Null when the text is not a theme link. */
export function decodeThemeLink(text: string): Promise<LinkResult | null>
export function decodeThemePayload(payload: string): Promise<LinkResult>
export function deriveTheme(doc: ThemeDocument): ResolvedTheme
/** The pairs of colours with less contrast than they need. */
export function checkTheme(theme: ResolvedTheme): unknown[]
