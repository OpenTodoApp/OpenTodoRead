import { useId, useState, type ReactNode, type RefObject } from 'react'
import { HelpLink } from '../help/HelpLink'
import type { GuidePage } from '../help/pages'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { readFilters } from './filters'
import { SearchFilters } from './SearchFilters'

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
  order,
  onAdd,
  onMarkAll,
  onWatch,
  onMute,
  onEdit,
  columns,
  onKeep,
  onShare,
  pin,
  cards,
  filtersOpen = false,
  help,
  phone = {},
  onDone,
  children,
}: {
  words: Words
  title: string
  count: number
  /** With a pace, how many of count are in view, when not all of them: "5 of 42". */
  of?: number
  searchRef?: RefObject<HTMLInputElement | null>
  typed: string
  canAsk: boolean
  asking: boolean
  onTyped: (s: string) => void
  onAsk: () => void
  onMenu: () => void
  /** Whether the oldest come first, and turning the list around; absent where the order is not the person's to choose. */
  order?: { oldest: boolean; onTurn: () => void }
  /** Adds a page to what is shown; absent where nothing is added by hand. */
  onAdd?: { label: string; run: () => void }
  /** Absent when there is nothing to mark read here. */
  onMarkAll?: () => void
  /** Keeps the words searched as a watcher; absent when there is nothing to keep. */
  onWatch?: () => void
  /** Mutes the words searched for a while; absent when there is nothing to mute. */
  onMute?: () => void
  /** Edits what is shown (a watcher); absent when there is nothing to edit. */
  onEdit?: { label: string; run: () => void }
  /** On a computer: whether the list is alone, without the article's column, and changing it. The button is away while
   * an article is open, which has the same one, and the header keeps its height. */
  columns?: { one: boolean; away: boolean; onToggle: () => void }
  /** Makes the temporary collection shown the person's own; absent for any other place. */
  onKeep?: () => void
  /** Opens the feed of the collection shown, and whether it is shared; absent for any other place. */
  onShare?: { on: boolean; run: () => void }
  /** Whether what is shown is in the sidebar, and changing it; absent for what cannot be. */
  pin?: { on: boolean; run: () => void }
  /** Whether the list shows cards instead of rows, and changing it; absent where only rows fit. */
  cards?: { on: boolean; run: () => void }
  /** Whether the filters of the search are open at first. */
  filtersOpen?: boolean
  /** The page of the guide about what is shown. */
  help: GuidePage
  /** On a phone (below 1024 px) at most two rows come before the first article: the five bring their own title, the
   * search shows once the tab bar's round button asks for it, and the pills stay away from Today. */
  phone?: { title?: boolean; search?: boolean; pills?: boolean }
  /** On a phone, the search opened with the round button: "Cancel" beside it closes it. */
  onDone?: () => void
  children: ReactNode
}) {
  const { title: phoneTitle = true, search: phoneSearch = true, pills: phonePills = true } = phone
  const [filtering, setFiltering] = useState(filtersOpen)
  const filters = useId()
  // A search of filters alone is a view: there is no subject to watch or mute.
  const view = typed.trim() !== '' && !readFilters(words, typed).words
  const none = !phoneTitle && !phoneSearch && !phonePills
  return (
    <header
      className={`flex flex-col gap-3 px-4 pt-4 pb-3 max-lg:px-5 max-lg:pt-[env(safe-area-inset-top)] ${none ? 'max-lg:hidden' : ''}`}
    >
      {/* On a phone, as in OpenTodo's phone app: a bar with the menu, the actions and the help, then the title large
          (phone-look); a bare count says nothing there. On a computer one line, and the sidebar is always there. */}
      <div
        className={`flex items-center gap-2 max-lg:flex-wrap max-lg:gap-x-1 max-lg:gap-y-0 ${columns ? 'lg:min-h-8' : ''} ${phoneTitle ? '' : 'max-lg:hidden'}`}
      >
        <Button
          variant="ghost"
          className="ui-btn--icon -ms-2 size-11 lg:hidden"
          aria-label={words.menu}
          aria-haspopup="dialog"
          onClick={onMenu}
        >
          <Icon name="menu" />
        </Button>
        <h1 className="min-w-0 truncate text-h1 text-strong max-lg:order-10 max-lg:mt-1 max-lg:basis-full max-lg:text-display">
          {title}
        </h1>
        {count > 0 && (
          <span className="mt-1 shrink-0 text-meta text-muted tabular-nums max-lg:hidden">
            {of !== undefined ? words.fiveOf(of, count) : count}
          </span>
        )}
        <HelpLink words={words} page={help} topic={title} className="max-lg:order-2 max-lg:-me-2" />
        <span className="ml-auto flex shrink-0 items-center gap-1 max-lg:order-1">
          {onKeep && (
            <Button variant="ghost" size="sm" className="shrink-0" data-tip={words.temporaryLabel} onClick={onKeep}>
              {words.keepLabel}
            </Button>
          )}
          {onShare && (
            <Button
              variant="ghost"
              size="sm"
              className={`ui-btn--icon ${onShare.on ? 'text-accent' : ''}`}
              aria-label={onShare.on ? words.sharedFeed : words.shareFeed}

              onClick={onShare.run}
            >
              <Icon name="share-2" />
            </Button>
          )}
          {pin && (
            <Button
              variant="ghost"
              size="sm"
              className={`ui-btn--icon ${pin.on ? 'text-accent' : ''}`}
              aria-label={pin.on ? words.unpinIt : words.pinIt}
              onClick={pin.run}
            >
              <Icon name="pin" className={pin.on ? 'fill-current' : ''} />
            </Button>
          )}
          {onAdd && (
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={onAdd.label} onClick={onAdd.run}>
              <Icon name="plus" />
            </Button>
          )}
          {onEdit && (
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon"
              aria-label={onEdit.label}

              onClick={onEdit.run}
            >
              <Icon name="settings" />
            </Button>
          )}
          {order && (
            <Button
              variant="ghost"
              size="sm"
              className={`ui-btn--icon ${order.oldest ? 'text-accent' : ''}`}
              aria-label={words.oldestFirst}
              aria-pressed={order.oldest}

              onClick={order.onTurn}
            >
              <Icon name="arrow-up-down" />
            </Button>
          )}
          {onMarkAll && (
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon"
              aria-label={words.markAllRead}

              onClick={onMarkAll}
            >
              <Icon name="list-checks" />
            </Button>
          )}
          {cards && (
            <Button
              variant="ghost"
              size="sm"
              className={`ui-btn--icon ${cards.on ? 'text-accent' : ''}`}
              aria-label={words.cardsView}
              aria-pressed={cards.on}
              onClick={cards.run}
            >
              <Icon name={cards.on ? 'list' : 'layout-grid'} />
            </Button>
          )}
          {columns && !columns.away && (
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon max-lg:hidden"
              aria-label={columns.one ? words.showArticleColumn : words.hideArticleColumn}
              aria-keyshortcuts="]"
              onClick={columns.onToggle}
            >
              <Icon name={columns.one ? 'panel-right-open' : 'panel-right-close'} />
            </Button>
          )}
        </span>
      </div>
      <form
        role="search"
        className={`flex items-center gap-2 ${phoneSearch ? '' : 'max-lg:hidden'}`}
        onSubmit={(e) => {
          e.preventDefault()
          if (canAsk && !view) onAsk()
        }}
      >
        <label className="flex h-9 min-w-0 flex-1 items-center gap-2 rounded-control bg-sunken px-3 text-faint focus-within:ring-2 focus-within:ring-focus/30 max-lg:h-11 max-lg:rounded-xl max-lg:bg-surface">
          <Icon name="search" />
          <input
            ref={searchRef}
            type="search"
            value={typed}
            onChange={(e) => onTyped(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Escape') return
              onTyped('')
              onDone?.()
            }}
            placeholder={words.searchHint}
            aria-label={words.search}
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
      {/* The pills are for phones only: the sidebar holds the same places on a computer. */}
      {phonePills && children}
    </header>
  )
}
