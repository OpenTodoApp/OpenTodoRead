import { MenuButton } from './MenuButton'
import type { ReactNode, RefObject } from 'react'
import { HelpLink } from '../help/HelpLink'
import type { GuidePage } from '../help/pages'
import type { Words } from '../i18n/words'
import { useKeyOf } from '../keys/useKeys'
import { Button, Icon } from '../ui'
import { SearchField } from './SearchField'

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
  onQueue,
  onMarkAll,
  onSelect,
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
  /** Lines up what is shown to be heard; absent where nothing can be, or it is not a list somebody made. */
  onQueue?: () => void
  /** Absent when there is nothing to mark read here. */
  onMarkAll?: () => void
  /** Choosing many articles, to decide on them at once; absent when there are none. */
  onSelect?: { on: boolean; run: () => void }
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
  /** On a phone, "Cancel" beside the search ends it. */
  onDone?: () => void
  children: ReactNode
}) {
  const { title: phoneTitle = true, search: phoneSearch = true, pills: phonePills = true } = phone
  const columnsKey = useKeyOf('columns')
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
        <h1 className="min-w-0 truncate page-title max-lg:order-10 max-lg:mt-1 max-lg:basis-full">{title}</h1>
        {count > 0 && (
          <span className="mt-1 shrink-0 text-meta text-muted tabular-nums max-lg:hidden">
            {of !== undefined ? words.fiveOf(of, count) : count}
          </span>
        )}
        <HelpLink words={words} page={help} topic={title} className="max-lg:order-2" />
        <MenuButton words={words} onMenu={onMenu} className="order-3" />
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
          {onQueue && (
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.allToQueue} onClick={onQueue}>
              <Icon name="list-end" />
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
          {onSelect && <SelectButton words={words} {...onSelect} />}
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
              aria-keyshortcuts={columnsKey}
              onClick={columns.onToggle}
            >
              <Icon name={columns.one ? 'panel-right-open' : 'panel-right-close'} />
            </Button>
          )}
        </span>
      </div>
      <SearchField
        words={words}
        fieldRef={searchRef}
        typed={typed}
        canAsk={canAsk}
        asking={asking}
        onTyped={onTyped}
        onAsk={onAsk}
        onWatch={onWatch}
        onMute={onMute}
        onDone={onDone}
        filtersOpen={filtersOpen}
        className={phoneSearch ? '' : 'max-lg:hidden'}
      />
      {/* The pills are for phones only: the sidebar holds the same places on a computer. */}
      {phonePills && children}
    </header>
  )
}

/** Begins choosing many articles, or ends it. */
export function SelectButton({
  words,
  on,
  run,
  className = '',
}: {
  words: Words
  on: boolean
  run: () => void
  className?: string
}) {
  const key = useKeyOf('select')
  return (
    <Button
      variant="ghost"
      size="sm"
      className={`ui-btn--icon ${on ? 'text-accent' : ''} ${className}`}
      aria-label={words.many.select}
      aria-keyshortcuts={key}
      aria-pressed={on}
      onClick={run}
    >
      <Icon name="square-check" />
    </Button>
  )
}
