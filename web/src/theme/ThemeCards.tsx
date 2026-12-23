import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import type { Side, Theme } from '../api'
import type { Words } from '../i18n/words'
import { isDefault } from './appearance'
import catalogue from './catalogue.json'
import type { ThemeDocument } from './kit/theme-kit.js'
import type { Look } from './derive'
import { measure } from './measure'

export type Entry = (typeof catalogue)[number]
/** What the catalogue says of a theme that comes with the app; OpenTodo's own two are not in it. */
export const entryOf = (choice?: string): Entry | undefined => catalogue.find((e) => `builtin:${e.id}` === choice)

type Colours = { canvas: string; surface: string; text: string; accent: string; hues: string[] }
const HUES = ['green', 'blue', 'violet', 'orange']

/** What a theme's document looks like, once worked out. */
export function useLook(doc?: ThemeDocument): Look | undefined {
  const [look, setLook] = useState<Look>()
  useEffect(() => {
    let live = true
    if (doc)
      measure(doc).then(
        (l) => live && setLook(l),
        () => {}, // its seeds are shown
      )
    return () => {
      live = false
    }
  }, [doc])
  return look
}

/** The colours of a theme in a strip: page, surface, text, accent and four labels. A picture, not text. */
export function Swatches({ choice, kind, doc }: { choice?: string; kind: Side; doc?: ThemeDocument }) {
  const look = useLook(doc)
  const token = (name: string) => `var(--ot-${name})`
  const c: Colours = doc
    ? { ...doc.seeds, hues: HUES.map((h) => look?.props[`--ot-hue-${h}-solid`] ?? doc.seeds.accent) }
    : (entryOf(choice)?.swatches ?? {
        canvas: token('canvas'),
        surface: token('surface'),
        text: token('text'),
        accent: token('accent'),
        hues: HUES.map((h) => token(`hue-${h}-solid`)),
      })
  return (
    <span
      aria-hidden="true"
      // OpenTodo's own look is drawn with the stylesheet's colours of that side, whatever theme the page has.
      data-theme={choice && isDefault(choice) ? kind : undefined}
      className="flex h-7 w-full overflow-hidden rounded-chip border border-default"
    >
      {[c.canvas, c.surface, c.text, c.accent, ...c.hues].map((colour, i) => (
        <span key={i} className="h-full flex-1" style={{ background: colour }} />
      ))}
    </span>
  )
}

/** The themes of a side as cards, as OpenTodo's ThemeList: a radio group where the arrows, Home and End choose. */
export function ThemeCards({
  words,
  label,
  themes,
  value,
  onChange,
}: {
  words: Words
  label: string
  themes: readonly Theme[]
  value: string
  onChange: (id: string) => void
}) {
  const refs = useRef<(HTMLButtonElement | null)[]>([])
  const move = (e: KeyboardEvent) => {
    const i = themes.findIndex((t) => t.id === value)
    const n = themes.length
    const next =
      e.key === 'ArrowRight' || e.key === 'ArrowDown'
        ? (i + 1) % n
        : e.key === 'ArrowLeft' || e.key === 'ArrowUp'
          ? (i - 1 + n) % n
          : e.key === 'Home'
            ? 0
            : e.key === 'End'
              ? n - 1
              : -1
    if (next < 0) return
    e.preventDefault()
    if (next !== i) onChange(themes[next].id)
    refs.current[next]?.focus()
  }
  return (
    <div
      role="radiogroup"
      aria-label={label}
      onKeyDown={move}
      className="grid grid-cols-2 gap-2 sm:grid-cols-3 sm:gap-3"
    >
      {themes.map((t, i) => {
        const on = t.id === value
        return (
          <button
            key={t.id}
            ref={(el) => {
              refs.current[i] = el
            }}
            type="button"
            role="radio"
            aria-checked={on}
            tabIndex={on ? 0 : -1}
            onClick={() => !on && onChange(t.id)}
            className={`flex min-w-0 cursor-pointer flex-col gap-2 rounded-card border bg-surface p-2 text-start outline-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus focus-visible:outline-solid ${
              on ? 'border-accent ring-1 ring-accent' : 'border-default hover:border-strong'
            }`}
          >
            <Swatches choice={t.id} kind={t.kind} doc={t.theme} />
            <span className="w-full min-w-0">
              <span className="block truncate text-meta font-medium text-strong">{t.name}</span>
              {t.author && (
                <span className="block truncate text-hint font-normal text-muted">{words.themeBy(t.author)}</span>
              )}
            </span>
          </button>
        )
      })}
    </div>
  )
}
