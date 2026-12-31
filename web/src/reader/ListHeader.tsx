import { ListMenu, type ListAct } from './ListMenu'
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
  onNotify,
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
  /** Whether the source shown notifies every new article, and changing it; absent for any other place. */
  onNotify?: { on: boolean; run: () => void }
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
  const acts: ListAct[] = [
    ...(onSelect
      ? [{ icon: 'square-check' as const, label: words.many.select, on: onSelect.on, narrow: true, run: onSelect.run }]
      : []),
    ...(onEdit ? [{ icon: 'settings' as const, label: onEdit.label, run: onEdit.run }] : []),
    ...(pin ? [{ icon: 'pin' as const, label: pin.on ? words.unpinIt : words.pinIt, run: pin.run }] : []),
    ...(onNotify ? [{ icon: 'bell' as const, label: words.notifyArticles, on: onNotify.on, run: onNotify.run }] : []),
    ...(onShare
      ? [
          {
            icon: 'share-2' as const,
            label: onShare.on ? words.sharedFeed : words.shareFeed,
            on: onShare.on || undefined,
            run: onShare.run,
          },
        ]
      : []),
    ...(onMarkAll ? [{ icon: 'list-checks' as const, label: words.markAllRead, run: onMarkAll }] : []),
    ...(onQueue ? [{ icon: 'list-end' as const, label: words.allToQueue, run: onQueue }] : []),
    ...(order
      ? [{ icon: 'arrow-up-down' as const, label: words.oldestFirst, on: order.oldest, run: order.onTurn }]
      : []),
    ...(cards ? [{ icon: 'layout-grid' as const, label: words.cardsView, on: cards.on, run: cards.run }] : []),
    ...(columns && !columns.away
      ? [
          {
            icon: columns.one ? ('panel-right-open' as const) : ('panel-right-close' as const),
            label: columns.one ? words.showArticleColumn : words.hideArticleColumn,
            wide: true,
            keys: columnsKey,
            run: columns.onToggle,
          },
        ]
      : []),
  ]
  return (
    <header
      className={`flex flex-col gap-3 px-4 pt-4 pb-3 max-lg:px-5 max-lg:pt-[env(safe-area-inset-top)] ${none ? 'max-lg:hidden' : ''}`}
    >
      {/* One line, as at the top of every page: the title, its help, what can be done with the list, and on a phone the
          menu. A bare count says nothing on a phone. */}
      <div
        className={`flex items-center gap-2 max-lg:items-start max-lg:gap-1 max-lg:pt-7 lg:min-h-8 ${phoneTitle ? '' : 'max-lg:hidden'}`}
      >
        <h1 className="min-w-0 page-title max-lg:line-clamp-2 max-lg:break-words lg:truncate">{title}</h1>
        {count > 0 && (
          <span className="mt-1 shrink-0 text-meta text-muted tabular-nums max-lg:hidden">
            {of !== undefined ? words.fiveOf(of, count) : count}
          </span>
        )}
        <HelpLink words={words} page={help} topic={title} className="max-lg:-mt-1" />
        <span className="ml-auto flex shrink-0 items-center gap-1 max-lg:-mt-1 max-lg:gap-0">
          {onKeep && (
            <Button variant="ghost" size="sm" className="shrink-0" data-tip={words.temporaryLabel} onClick={onKeep}>
              {words.keepLabel}
            </Button>
          )}
          {onAdd && (
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={onAdd.label} onClick={onAdd.run}>
              <Icon name="plus" />
            </Button>
          )}
          {onSelect && <SelectButton words={words} {...onSelect} className="max-lg:hidden" />}
          <ListMenu words={words} title={title} acts={acts} />
          <MenuButton words={words} onMenu={onMenu} />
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
