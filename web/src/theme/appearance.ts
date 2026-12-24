import { useSyncExternalStore } from 'react'
import { api, type Appearance, type Mode, type Side } from '../api'
import type { Look } from './derive'
import type { ThemeDocument } from './kit/theme-kit.js'
import { measure } from './measure'

/** What public/appearance.js applies and finds here at the next start, before the first paint. */
type Kept = { mode: Mode } & Partial<Record<Side, { key: string; props: Look['props']; bar: string }>>

declare global {
  interface Window {
    otrAppearance?: (look: Kept | null) => void
  }
}

const KEY = 'otr.appearance'
export const SIDES: readonly Side[] = ['light', 'dark']
/** OpenTodo's own look, which is the stylesheet: nothing to apply. */
export const isDefault = (choice: string) => choice.startsWith('builtin:opentodo-')

const documents = import.meta.glob<ThemeDocument>('./builtin/*.json', { import: 'default' })

/** A theme with the person's accent in place of its own: the kit works out the whole family from it, readable on the
 * theme's surfaces. */
export function withAccent(doc: ThemeDocument, accent: string): ThemeDocument {
  const tokens = Object.fromEntries(
    Object.entries(doc.tokens ?? {}).filter(([name]) => !/^(accent|on-accent$|focus$|chart-)/.test(name)),
  )
  return { ...doc, seeds: { ...doc.seeds, accent }, tokens }
}

/** The document of a theme: the person's own come with the appearance, the others with the app. */
export async function documentOf(choice: string, themes: Appearance['themes']): Promise<ThemeDocument | undefined> {
  if (choice.startsWith('user:')) return themes.find((t) => t.id === choice)?.theme
  return documents[`./builtin/${choice.slice('builtin:'.length)}.json`]?.()
}

// The appearance as the server last said it, or as the person just chose it.
let now: Appearance | null = null
const watchers = new Set<() => void>()
let kept: Kept | null = read()
// Each reading and each change takes a turn: only the last one's answer counts.
let turn = 0

function read(): Kept | null {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? 'null') as Kept | null
  } catch {
    return null
  }
}

function keep(next: Kept | null) {
  kept = next
  try {
    if (next) localStorage.setItem(KEY, JSON.stringify(next))
    else localStorage.removeItem(KEY)
  } catch {
    /* no room, or not allowed: it still applies until the app is closed */
  }
  window.otrAppearance?.(next)
}

function tell(next: Appearance | null) {
  now = next
  for (const w of watchers) w()
}

/** Shows an appearance: at once what is already worked out, and a new theme as soon as it is. */
async function show(a: Appearance, mine: number) {
  tell(a)
  const next: Kept = { mode: a.mode }
  for (const side of SIDES) {
    if (isDefault(a[side]) && !a.accent) continue
    // A theme never changes under its id, but another version of the app may derive it otherwise.
    const key = `${a[side]}${a.accent}@${__APP_VERSION__}`
    if (kept?.[side]?.key === key) next[side] = kept[side]
    else {
      const doc = await documentOf(a[side], a.themes)
      if (!doc) continue
      const { props, bar } = await measure(a.accent ? withAccent(doc, a.accent) : doc)
      next[side] = { key, props, bar }
    }
  }
  if (mine === turn) keep(next)
}

/** Reads the appearance again: at sign-in, and when the person comes back to the app. */
export async function refreshAppearance(): Promise<void> {
  const mine = ++turn
  const a = await api.appearance()
  if (mine === turn) await show(a, mine)
}

/** Changes the appearance on the screen first and then on the server; a refusal puts back what the server has. */
export async function changeAppearance(change: Partial<Pick<Appearance, 'mode' | 'accent' | Side>>): Promise<void> {
  if (!now) return
  const mine = ++turn
  const shown = show({ ...now, ...change }, mine)
  try {
    await Promise.all([shown, api.setAppearance(change)])
  } catch (e) {
    if (mine === turn) await refreshAppearance().catch(() => {})
    throw e
  }
}

/** Runs a call that answers with the appearance, and shows it. */
export async function andShow(call: Promise<Appearance>): Promise<void> {
  const mine = ++turn
  const a = await call
  if (mine === turn) await show(a, mine)
}

/** Back to OpenTodo's look: the sign-in screen says nothing of who was here. */
export function forgetAppearance(): void {
  turn++
  tell(null)
  keep(null)
}

export function useAppearance(): Appearance | null {
  return useSyncExternalStore(
    (w) => {
      watchers.add(w)
      return () => watchers.delete(w)
    },
    () => now,
  )
}
