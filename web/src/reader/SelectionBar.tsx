import { useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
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
  const chosen = items.filter((i) => ids.has(i.id))
  const n = ids.size
  const off = busy || n === 0
  // Of those not on the screen nothing is known: they are taken as still to read, and in no collection.
  const known = n > 0 && chosen.length === n
  const read = known && chosen.every((i) => stateOf(i) === 'read')
  const within = known ? collections.filter((c) => chosen.every((i) => i.labels.includes(c))) : []
  const acts: { icon: IconName; label: string; short: string; off?: boolean; menu?: boolean; run: () => void }[] = [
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
  ]
  const titles = { all: w.allOf, later: words.readLater, keep: w.keepAsk(n), collect: words.toCollection }
  const close = () => setMenu(undefined)
  return (
    <div
      role="toolbar"
      aria-label={w.bar}
      data-act
      data-holds-notice
      className="@container pointer-events-none z-bar px-4 max-lg:fixed max-lg:inset-x-0 max-lg:bottom-0 max-lg:pb-[calc(1rem+var(--player-room,0px)+env(safe-area-inset-bottom))] lg:sticky lg:bottom-0 lg:mt-auto lg:py-3 lg:in-[.page]:px-0"
    >
      <div aria-hidden="true" className="absolute inset-x-0 -top-8 bottom-0 h-auto! bar-fade" />
      <div
        className={`pointer-events-auto relative flex flex-wrap items-center gap-x-1 rounded-surface border border-default bg-pop p-1.5 shadow-3 ${problem ? '' : ''}`}
      >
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
          aria-haspopup={sources.length ? 'dialog' : undefined}
          onClick={() => (sources.length ? setMenu('all') : onAll())}
        >
          {w.all}
          {sources.length > 0 && <Icon name="chevron-right" size="xs" className="rotate-90" />}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon ms-auto max-lg:size-11 @lg:order-last @lg:ms-1"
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
              className="@max-2xl:size-8 @max-2xl:p-0 max-lg:min-h-11 max-lg:min-w-11"
              aria-label={a.label}
              aria-haspopup={a.menu ? 'dialog' : undefined}
              disabled={off || a.off}
              onClick={a.run}
            >
              <Icon name={a.icon} />
              <span className="@max-2xl:hidden">{a.short}</span>
            </Button>
          ))}
        </div>
      </div>
      {menu && (
        <div className="pointer-events-auto contents">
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
                  onChoose={(label, on) => {
                    close()
                    return onDo({ do: on ? 'label' : 'unlabel', label })
                  }}
                  onClose={close}
                />
              )}
            </div>
          </Dialog>
        </div>
      )}
    </div>
  )
}
