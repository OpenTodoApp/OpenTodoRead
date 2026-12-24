import type { Words } from '../i18n/words'
import { hasFilter, turnFilter } from './filters'

/** What a search can ask besides words, one line for each thing. Pressing one writes it in the field, so that the panel
 * also shows how it is written. */
export function SearchFilters({
  id,
  words,
  typed,
  onTyped,
}: {
  id: string
  words: Words
  typed: string
  onTyped: (s: string) => void
}) {
  return (
    <div id={id} className="flex flex-col gap-2 max-lg:gap-1">
      {words.filterGroups.map((g) => (
        <div key={g.name} role="group" aria-label={g.name} className="flex flex-wrap items-center gap-1.5">
          <span aria-hidden className="w-24 shrink-0 text-meta text-muted max-lg:hidden">
            {g.name}
          </span>
          {g.options.map(([filter, name]) => {
            const on = hasFilter(typed, filter)
            return (
              <button
                key={filter}
                type="button"
                aria-pressed={on}
                onClick={() => onTyped(turnFilter(typed, g, filter))}
                className={`cursor-pointer rounded-full px-3 py-1 text-meta max-lg:min-h-11 ${
                  on ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'
                }`}
              >
                {name}
              </button>
            )
          })}
        </div>
      ))}
    </div>
  )
}
