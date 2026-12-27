import { useId, useState, type RefObject } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { readFilters } from './filters'
import { SearchFilters } from './SearchFilters'

/** The search over a list or in the library, with its filters and what can be done with the words: watch them, mute them
 * for a while, or ask the AI. */
export function SearchField({
  words,
  name = words.search,
  hint = words.searchHint,
  fieldRef,
  typed,
  canAsk,
  asking,
  onTyped,
  onAsk,
  onWatch,
  onMute,
  onDone,
  filtersOpen = false,
  onSurface = false,
  className = '',
}: {
  words: Words
  name?: string
  hint?: string
  fieldRef?: RefObject<HTMLInputElement | null>
  typed: string
  canAsk: boolean
  asking: boolean
  onTyped: (s: string) => void
  onAsk: () => void
  /** Keeps the words searched as a watcher; absent when there is nothing to keep. */
  onWatch?: () => void
  /** Mutes the words searched for a while; absent when there is nothing to mute. */
  onMute?: () => void
  /** On a phone, "Cancel" beside the field ends the search. */
  onDone?: () => void
  filtersOpen?: boolean
  /** On a page to read, where it is the first thing: larger, and sunken also on a phone. */
  onSurface?: boolean
  className?: string
}) {
  const [filtering, setFiltering] = useState(filtersOpen)
  const filters = useId()
  // A search of filters alone is a view: there is no subject to watch or mute.
  const view = typed.trim() !== '' && !readFilters(words, typed).words
  return (
    <>
      <form
        role="search"
        className={`flex items-center gap-2 ${className}`}
        onSubmit={(e) => {
          e.preventDefault()
          if (canAsk && !view) onAsk()
        }}
      >
        <label
          className={`flex h-9 min-w-0 flex-1 items-center gap-2 rounded-control bg-sunken px-3 text-faint focus-within:ring-2 focus-within:ring-focus/30 max-lg:h-11 max-lg:rounded-xl ${onSurface ? 'lg:h-11' : 'max-lg:bg-surface'}`}
        >
          <Icon name="search" />
          <input
            ref={fieldRef}
            type="search"
            value={typed}
            onChange={(e) => onTyped(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Escape') return
              onTyped('')
              onDone?.()
            }}
            placeholder={hint}
            aria-label={name}
            maxLength={200}
            className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-faint"
          />
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon -me-2 max-lg:-me-3 max-lg:size-11 ${filtering ? 'text-accent' : ''}`}
            aria-label={words.filters}
            aria-expanded={filtering}
            aria-controls={filters}
            onClick={() => setFiltering(!filtering)}
          >
            <Icon name="sliders-horizontal" />
          </Button>
        </label>
        {onWatch && typed.trim() && (
          <Button
            size="sm"
            className="max-lg:size-11 max-lg:px-0"
            aria-label={view ? words.saveView : words.watch}
            data-tip={view ? words.saveViewHint : words.watchHint}
            onClick={onWatch}
          >
            <Icon name="eye" /> <span className="max-lg:hidden">{view ? words.saveView : words.watch}</span>
          </Button>
        )}
        {onMute && typed.trim() && !view && (
          <Button
            size="sm"
            className="ui-btn--icon max-lg:size-11"
            aria-label={words.mute}
            data-tip={words.muteSubject}
            onClick={onMute}
          >
            <Icon name="volume-x" />
          </Button>
        )}
        {canAsk && typed.trim() && !view && (
          <Button variant="primary" size="sm" type="submit" data-tip={words.askHint} disabled={asking}>
            <Icon name="sparkles" /> {words.ask}
          </Button>
        )}
        {onDone && (
          <Button variant="ghost" size="sm" className="-me-2 min-h-11 text-body text-accent lg:hidden" onClick={onDone}>
            {words.cancel}
          </Button>
        )}
      </form>
      {filtering && <SearchFilters id={filters} words={words} typed={typed} onTyped={onTyped} />}
    </>
  )
}
