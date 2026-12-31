import type { Category } from '../api'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'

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
