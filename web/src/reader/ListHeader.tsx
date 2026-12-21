import type { ReactNode, RefObject } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon, Logo } from '../ui'

/** The top of the list: the logo that opens the sidebar on a phone, what is shown and how much is unread, the search that also asks the AI, and the
 * pills (children). */
export function ListHeader({
  words,
  title,
  count,
  of,
  searchRef,
  typed,
  canAsk,
  asking,
  onTyped,
  onAsk,
  onMenu,
  onMarkAll,
  onWatch,
  onEdit,
  children,
}: {
  words: Words
  title: string
  count: number
  /** With a pace, how many of count are in view: "5 of 42". */
  of?: number
  searchRef?: RefObject<HTMLInputElement | null>
  typed: string
  canAsk: boolean
  asking: boolean
  onTyped: (s: string) => void
  onAsk: () => void
  onMenu: () => void
  /** Absent when there is nothing to mark read here. */
  onMarkAll?: () => void
  /** Keeps the words searched as a watcher; absent when there is nothing to keep. */
  onWatch?: () => void
  /** Edits what is shown (a watcher); absent when there is nothing to edit. */
  onEdit?: { label: string; run: () => void }
  children: ReactNode
}) {
  return (
    <header className="flex flex-col gap-3 px-4 pt-4 pb-3">
      <div className="flex items-center gap-2">
        {/* On a phone the logo opens the sidebar; on a computer the sidebar is always there. */}
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon -ml-2 lg:hidden"
          aria-label={words.menu}
          aria-haspopup="dialog"
          onClick={onMenu}
        >
          <Logo size={22} />
        </Button>
        <h1 className="min-w-0 truncate text-h1 text-strong">{title}</h1>
        {count > 0 && (
          <span className="mt-1 shrink-0 text-meta text-muted tabular-nums">
            {of !== undefined ? words.fiveOf(of, count) : count}
          </span>
        )}
        {onEdit && (
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon ml-auto"
            aria-label={onEdit.label}
            title={onEdit.label}
            onClick={onEdit.run}
          >
            <Icon name="settings" />
          </Button>
        )}
        {onMarkAll && (
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon ml-auto"
            aria-label={words.markAllRead}
            title={words.markAllRead}
            onClick={onMarkAll}
          >
            <Icon name="list-checks" />
          </Button>
        )}
      </div>
      <form
        role="search"
        className="flex items-center gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (canAsk) onAsk()
        }}
      >
        <label className="flex h-9 min-w-0 flex-1 items-center gap-2 rounded-control bg-sunken px-3 text-faint focus-within:ring-2 focus-within:ring-focus/30">
          <Icon name="search" />
          <input
            ref={searchRef}
            type="search"
            value={typed}
            onChange={(e) => onTyped(e.target.value)}
            onKeyDown={(e) => e.key === 'Escape' && onTyped('')}
            placeholder={words.searchHint}
            aria-label={words.search}
            maxLength={200}
            className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-faint"
          />
        </label>
        {onWatch && typed.trim() && (
          <Button size="sm" title={words.watchHint} onClick={onWatch}>
            <Icon name="eye" /> {words.watch}
          </Button>
        )}
        {canAsk && typed.trim() && (
          <Button variant="primary" size="sm" type="submit" title={words.askHint} disabled={asking}>
            <Icon name="sparkles" /> {words.ask}
          </Button>
        )}
      </form>
      {children}
    </header>
  )
}
