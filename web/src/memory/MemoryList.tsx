import type { Words } from '../i18n/words'
import { below, levels } from '../reader/collections'
import { hueOf, Icon } from '../ui'

/** Beside what is kept: all of it, what is in no collection, and the collections, each under the one it is in. A
 * collection is a page of its own; what is dragged onto it goes there. */
export function Places({
  words,
  collections,
  unplaced,
  at,
  onAll,
  onCollection,
}: {
  words: Words
  collections: string[]
  /** Something is in no collection. */
  unplaced: boolean
  /** What is listed: all with '', what is in none with '-'; undefined when something else is shown. */
  at?: string
  onAll: (which: '' | '-') => void
  onCollection: (name: string) => void
}) {
  const row = (key: string, label: string, depth: number, run: () => void) => (
    <button
      type="button"
      aria-current={at === key ? 'page' : undefined}
      data-drop={key && key !== '-' ? key : undefined}
      onClick={run}
      style={{ paddingInlineStart: `${0.5 + depth * 1.25}rem` }}
      className={`flex w-full cursor-pointer items-center gap-2 rounded-control py-1.5 pe-2 text-start text-body data-drop-over:bg-accent-soft data-drop-over:text-on-accent-soft data-drop-over:ring-1 data-drop-over:ring-accent data-drop-over:ring-inset ${
        at === key ? 'bg-selected text-strong' : 'text-default hover:bg-hover'
      }`}
    >
      {key === '' ? (
        <Icon name="library" size="sm" className="shrink-0 text-muted" />
      ) : key === '-' ? (
        <Icon name="inbox" size="sm" className="shrink-0 text-muted" />
      ) : (
        <span aria-hidden data-hue={hueOf(key)} className="mx-1 size-2 shrink-0 rounded-full bg-hue-solid" />
      )}
      <span className="min-w-0 flex-1 truncate">{label}</span>
    </button>
  )
  const branch = (of?: string, depth = 0) =>
    below(collections, of).map((c) => (
      <li key={c}>
        {row(c, of ? levels(c.slice(of.length + 1)) : levels(c), depth, () => onCollection(c))}
        {below(collections, c).length > 0 && <ul>{branch(c, depth + 1)}</ul>}
      </li>
    ))
  return (
    <ul className="flex flex-col gap-0.5">
      <li>{row('', words.memoryAll, 0, () => onAll(''))}</li>
      {unplaced && <li>{row('-', words.unplaced, 0, () => onAll('-'))}</li>}
      {branch()}
    </ul>
  )
}
