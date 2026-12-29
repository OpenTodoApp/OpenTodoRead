import type { PointerEvent } from 'react'
import type { Category, Kept } from '../api'
import type { Words } from '../i18n/words'
import { hueOf, Icon } from '../ui'
import { KeptAct } from './KeptAct'
import { since } from '../library/when'

/** The categories of the memory as a tree (design A, "Biblioteca", chosen by the maintainer): everything, each path
 * with what it holds and below, and what is not placed yet. category is the one shown: "" for everything, "-" for
 * what is not placed. */
export function CategoryTree({
  words,
  categories,
  unplaced,
  total,
  category,
  onCategory,
}: {
  words: Words
  categories: Category[]
  unplaced: number
  total?: number
  /** Undefined when something else is shown. */
  category?: string
  onCategory: (c: string) => void
}) {
  const item = (key: string, label: string, n: number | undefined, depth: number, icon?: 'folder' | 'sparkles') => (
    <li key={key}>
      <button
        type="button"
        aria-current={category === key ? 'page' : undefined}
        data-drop={key && key !== '-' ? key : undefined}
        onClick={() => onCategory(key)}
        style={{ paddingInlineStart: `${0.5 + depth * 1.25}rem` }}
        className={`flex w-full cursor-pointer items-center gap-1.5 rounded-control py-1.5 pr-2 text-left text-body data-drop-over:bg-accent-soft data-drop-over:text-on-accent-soft data-drop-over:ring-1 data-drop-over:ring-accent data-drop-over:ring-inset ${
          category === key ? 'bg-selected text-strong' : 'text-default hover:bg-hover'
        }`}
      >
        {icon && <Icon name={icon} size="sm" className="shrink-0 text-muted" />}
        <span className="min-w-0 flex-1 truncate">{label}</span>
        {n !== undefined && n > 0 && <span className="text-meta text-muted tabular-nums">{n}</span>}
      </button>
    </li>
  )
  return (
    <nav aria-label={words.category} className="flex flex-col">
      <ul className="flex flex-col gap-0.5">
        {item('', words.memoryAll, total, 0)}
        {categories.map((c) => {
          const parts = c.path.split('/')
          return item(c.path, parts[parts.length - 1], c.n, parts.length - 1, parts.length === 1 ? 'folder' : undefined)
        })}
        {unplaced > 0 && item('-', words.unplaced, unplaced, 0, 'sparkles')}
      </ul>
    </nav>
  )
}

/** One kept thing in the list: as a row of the library: its title, its source, its place and when it was kept, how many
 * highlights and notes it has; then the first highlight with its note. */
export function KeptRow({
  words,
  kept: k,
  lang,
  now,
  active,
  placed = true,
  demo,
  onOpen,
  onChanged,
  onGrab,
}: {
  words: Words
  kept: Kept
  lang: string
  now?: number
  active: boolean
  /** Whether it says its category: not in the list of that one. */
  placed?: boolean
  demo?: boolean
  onOpen: () => void
  /** Its category changed, or it was taken out. */
  onChanged?: () => void
  /** A press on it, which may become a drag to a category. */
  onGrab?: (e: PointerEvent<HTMLElement>) => void
}) {
  const first = k.marks[0]
  return (
    <li
      onPointerDown={onGrab}
      className={`relative flex items-start gap-1 rounded-card pe-2 has-aria-expanded:z-overlay data-dragging:opacity-50 ${active ? 'bg-selected' : 'hover:bg-hover'}`}
    >
      <button
        type="button"
        onClick={onOpen}
        aria-current={active ? 'true' : undefined}
        className="flex min-w-0 flex-1 cursor-pointer flex-col gap-2 rounded-card px-3 py-3 text-left"
      >
        <span className="flex min-w-0 flex-col gap-1">
          <span className="line-clamp-2 font-serif text-[1.0625rem] leading-snug text-strong max-lg:text-[1.1875rem]">
            {k.title}
          </span>
          <span className="flex min-w-0 items-center gap-1.5 text-meta text-muted">
            <span aria-hidden="true" data-hue={hueOf(k.source)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
            <span className="truncate">{k.source}</span>
            {k.category && placed && <span className="min-w-0 truncate">· {k.category.split('/').join(' › ')}</span>}
            {!k.category && <span className="shrink-0">· {words.unplaced}</span>}
            {k.placedBy === 'ai' && (
              <span data-tip={words.placedByAi} aria-label={words.placedByAi} className="shrink-0">
                <Icon name="sparkles" size="xs" />
              </span>
            )}
            <span className="shrink-0">· {since(k.keptAt, words, lang, now)}</span>
            <span className="ms-auto flex shrink-0 items-center gap-3 ps-2 max-lg:hidden tabular-nums">
              {k.markCount > 0 && (
                <span className="flex items-center gap-1" data-tip={words.highlights(k.markCount)}>
                  <Icon name="highlighter" size="xs" />
                  <span aria-label={words.highlights(k.markCount)}>{k.markCount}</span>
                </span>
              )}
              {k.noteCount > 0 && (
                <span className="flex items-center gap-1" data-tip={words.notes(k.noteCount)}>
                  <Icon name="pencil" size="xs" />
                  <span aria-label={words.notes(k.noteCount)}>{k.noteCount}</span>
                </span>
              )}
            </span>
          </span>
        </span>
        {first && (
          <span className="flex flex-col gap-1">
            <span className="line-clamp-3 border-l-2 border-accent pl-3 font-serif text-[0.9375rem] leading-[1.5] text-muted">
              {first.quote}
            </span>
            {first.note && (
              <span className="flex items-start gap-1.5 pl-3 text-meta text-muted">
                <Icon name="pencil" size="xs" className="mt-0.5 shrink-0" />
                <span className="line-clamp-2">{first.note}</span>
              </span>
            )}
          </span>
        )}
      </button>
      {onChanged && (
        <span className="py-3">
          <KeptAct kept={k} words={words} demo={demo} onOpen={onOpen} onChanged={onChanged} />
        </span>
      )}
    </li>
  )
}
