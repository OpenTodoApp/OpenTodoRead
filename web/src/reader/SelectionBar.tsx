import { useState, type ReactNode } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { useLayOn } from '../tables/laying'
import { Button, Icon, Problem, type IconName } from '../ui'
import { CollectMenu, LaterMenu, MenuItem } from './DecideMenus'
import { Dialog } from './Dialog'
import { stateOf } from './state'

/** What is done to many articles at once. */
export type Bulk =
  { do: 'read' | 'new' | 'skip' | 'keep' } | { do: 'later'; until: string } | { do: 'label' | 'unlabel'; label: string }

/** How many are kept at once at most, as the server says: each is a whole copy. */
const keepMost = 500
/** More than these are kept only after a yes: each is copied, and goes where kept things are sent. */
const keepAsks = 50

/** The room it keeps under the content on a phone, as the tabs do. */
export const selectionBarRoom = 'max-lg:pb-[calc(9.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))]'

export type BarAct = {
  icon: IconName
  label: string
  short: string
  off?: boolean
  /** It opens a menu. */
  menu?: boolean
  run: () => void
}

/** The bar under a list while the person chooses in it: how many, all of them, and what can be done. On a phone it takes
 * the place of the tabs. */
export function ChoosingBar({
  words,
  n,
  acts,
  busy = false,
  problem,
  allMenu = false,
  onAll,
  onDone,
  children,
}: {
  words: Words
  n: number
  acts: BarAct[]
  busy?: boolean
  /** Why the last thing asked was not done. */
  problem?: string
  /** Choosing all opens a menu. */
  allMenu?: boolean
  onAll: () => void
  onDone: () => void
  /** The dialog one of them opened. */
  children?: ReactNode
}) {
  const w = words.many
  // A few have room for their names everywhere.
  const named = acts.length < 4
  return (
    <div
      role="toolbar"
      aria-label={w.bar}
      data-act
      data-holds-notice
      className="@container pointer-events-none z-bar px-4 max-lg:fixed max-lg:inset-x-0 max-lg:bottom-0 max-lg:pb-[calc(1rem+var(--player-room,0px)+env(safe-area-inset-bottom))] lg:sticky lg:bottom-0 lg:mt-auto lg:py-3 lg:in-[.page]:px-0"
    >
      <div aria-hidden="true" className="absolute inset-x-0 -top-8 bottom-0 h-auto! bar-fade" />
      <div className="pointer-events-auto relative flex flex-wrap items-center gap-x-1 rounded-surface border border-default bg-pop p-1.5 shadow-3 @lg:pe-11">
        {problem && (
          <div className="mb-1 w-full @lg:order-first">
            <Problem>{problem}</Problem>
          </div>
        )}
        <p role="status" className="px-2 text-body font-medium text-strong tabular-nums">
          {w.chosen(n)}
        </p>
        <Button
          variant="ghost"
          size="sm"
          className="max-lg:min-h-11"
          disabled={busy}
          aria-haspopup={allMenu ? 'dialog' : undefined}
          onClick={onAll}
        >
          {w.all}
          {allMenu && <Icon name="chevron-right" size="xs" className="rotate-90" />}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon absolute! end-1.5 top-1.5 max-lg:size-11"
          aria-label={w.end}
          onClick={onDone}
        >
          <Icon name="x" />
        </Button>
        <div className="flex justify-between @max-lg:mt-1 @max-lg:w-full @max-lg:border-t @max-lg:border-soft @max-lg:pt-1 @lg:ms-auto">
          {acts.map((a) => (
            <Button
              key={a.icon}
              variant="ghost"
              size="sm"
              className={`max-lg:min-h-11 max-lg:min-w-11 ${named ? '' : '@max-2xl:size-8 @max-2xl:p-0'}`}
              aria-label={a.label}
              aria-haspopup={a.menu ? 'dialog' : undefined}
              disabled={busy || n === 0 || a.off}
              onClick={a.run}
            >
              <Icon name={a.icon} />
              <span className={named ? undefined : '@max-2xl:hidden'}>{a.short}</span>
            </Button>
          ))}
        </div>
      </div>
      {children && <div className="pointer-events-auto contents">{children}</div>}
    </div>
  )
}

/** What is under the list while the person chooses articles: how many, the ways to choose many at once, and the same
 * decisions a card has, for all of them. On a phone it takes the place of the tabs. */
export function SelectionBar({
  words,
  lang,
  ids,
  items,
  collections,
  sources,
  busy = false,
  problem,
  onAll,
  onDo,
  onDone,
}: {
  words: Words
  lang: string
  ids: ReadonlySet<number>
  /** The articles on the screen, chosen or not. */
  items: Item[]
  collections: string[]
  /** The sources of those chosen, to choose all there is from one; none in the list of one. */
  sources: { id: string; name: string }[]
  busy?: boolean
  /** Why the last thing asked was not done. */
  problem?: string
  /** Chooses the whole list, or all there is in it from a source. */
  onAll: (source?: string) => void
  /** Says whether it was done. */
  onDo: (bulk: Bulk) => Promise<boolean>
  onDone: () => void
}) {
  const [menu, setMenu] = useState<'all' | 'later' | 'keep' | 'collect'>()
  const w = words.many
  const layOn = useLayOn()
  const chosen = items.filter((i) => ids.has(i.id))
  const n = ids.size
  // Of those not on the screen nothing is known: they are taken as still to read, and in no collection.
  const known = n > 0 && chosen.length === n
  const read = known && chosen.every((i) => stateOf(i) === 'read')
  const within = known ? collections.filter((c) => chosen.every((i) => i.labels.includes(c))) : []
  const acts: BarAct[] = [
    {
      icon: 'check',
      label: read ? words.markUnread : words.markRead,
      short: words.isRead,
      run: () => void onDo({ do: read ? 'new' : 'read' }),
    },
    { icon: 'clock', label: words.readLater, short: words.readLater, menu: true, run: () => setMenu('later') },
    {
      icon: 'bookmark',
      label: n > keepMost ? w.keepMost(keepMost) : words.keep,
      short: words.keep,
      off: n > keepMost,
      run: () => (n > keepAsks ? setMenu('keep') : void onDo({ do: 'keep' })),
    },
    { icon: 'chevrons-right', label: words.skip, short: words.skip, run: () => void onDo({ do: 'skip' }) },
    { icon: 'layers', label: words.toCollection, short: w.collection, menu: true, run: () => setMenu('collect') },
    ...(layOn
      ? [
          {
            icon: 'lamp-desk' as const,
            label: words.tables.lay,
            short: words.tables.one,
            menu: true,
            // As many as a table takes at once.
            off: n > 200,
            run: () => layOn({ what: { items: [...ids] } }),
          },
        ]
      : []),
  ]
  const titles = { all: w.allOf, later: words.readLater, keep: w.keepAsk(n), collect: words.toCollection }
  const close = () => setMenu(undefined)
  return (
    <ChoosingBar
      words={words}
      n={n}
      acts={acts}
      busy={busy}
      problem={problem}
      allMenu={sources.length > 0}
      onAll={() => (sources.length ? setMenu('all') : onAll())}
      onDone={onDone}
    >
      {menu && (
        <Dialog title={titles[menu]} words={words} onClose={close} menu={menu !== 'keep'}>
          <div className="-mx-2">
            {menu === 'all' && (
              <div role="menu" aria-label={w.allOf}>
                {[undefined, ...sources].map((s) => (
                  <MenuItem
                    key={s?.id ?? ''}
                    onClick={() => {
                      close()
                      onAll(s?.id)
                    }}
                  >
                    {s?.name ?? w.list}
                  </MenuItem>
                ))}
              </div>
            )}
            {menu === 'keep' && (
              <div className="flex flex-wrap justify-end gap-2 px-2">
                <Button onClick={close}>{words.cancel}</Button>
                <Button
                  variant="primary"
                  onClick={() => {
                    close()
                    void onDo({ do: 'keep' })
                  }}
                >
                  {words.keep}
                </Button>
              </div>
            )}
            {menu === 'later' && (
              <LaterMenu
                words={words}
                lang={lang}
                off={false}
                onPick={(until) => {
                  close()
                  void onDo({ do: 'later', until })
                }}
              />
            )}
            {menu === 'collect' && (
              <CollectMenu
                words={words}
                collections={collections}
                chosen={within}
                about={{ ids: [...ids] }}
                onChoose={(label, on) => {
                  close()
                  return onDo({ do: on ? 'label' : 'unlabel', label })
                }}
                onClose={close}
              />
            )}
          </div>
        </Dialog>
      )}
    </ChoosingBar>
  )
}
