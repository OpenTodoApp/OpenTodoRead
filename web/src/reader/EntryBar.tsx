import { useState, type ReactNode } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, type IconName } from '../ui'
import { LaterMenu, Popover } from './DecideMenus'
import { isEpisode } from './episodes'
import type { Decide } from './ItemRow'
import { KeptMenu } from './KeptMenu'
import { putOff } from './place'
import { stateOf } from './state'

/** What a person does with an entry, one after the other: it is read, it waits, it is kept, it is let pass. */
type Act = {
  id: 'read' | 'later' | 'keep' | 'skip'
  icon: IconName
  /** What pressing it does. */
  label: string
  /** The entry is there now. */
  on: boolean
  /** It says nothing of an entry already read. */
  off?: boolean
  run: () => void
}

/** The decisions about an entry, the same ones, in the same order and with the same words wherever one is shown: on its
 * row or card, in its sheet, and on its own page. */
export function actsOn(item: Item, words: Words, decide: Decide): Act[] {
  const state = stateOf(item)
  const read = state === 'read'
  const episode = isEpisode(item)
  return [
    {
      id: 'read',
      icon: 'check',
      label: episode ? (read ? words.markUnheard : words.markHeard) : read ? words.markUnread : words.markRead,
      on: read,
      run: () => decide.onRead(item),
    },
    {
      id: 'later',
      icon: 'clock',
      label: words.readLater,
      on: putOff(item),
      run: () => decide.onLater(item, 'someday'),
    },
    {
      id: 'keep',
      icon: 'bookmark',
      label: item.kept ? words.kept : words.keep,
      on: !!item.kept,
      run: () => decide.onKeep(item),
    },
    {
      id: 'skip',
      icon: 'chevrons-right',
      label: state === 'skipped' ? words.skipped : words.skip,
      on: state === 'skipped',
      // An episode begun is heard, or goes on.
      off: read || (episode && !!item.position),
      run: () => decide.onSkip(item),
    },
  ]
}

/** What the menu of what is kept needs from a list. */
export const keptMenuOf = (item: Item, memory: NonNullable<Decide['memory']>) => ({
  keptId: item.kept!,
  demo: memory.demo,
  onForgotten: () => memory.onForgotten(item),
  onPlaced: (category: string) => memory.onPlaced(item, category),
  onProblem: memory.onProblem,
  onMark: () => memory.onOpen(item),
})

/** Those decisions as a line of buttons, always in sight, and the dots for the rest. */
export function EntryBar({
  item,
  words,
  lang,
  decide,
  onMore,
  named = false,
  atEnd = false,
  kept,
  className = '',
}: {
  item: Item
  words: Words
  lang: string
  decide: Decide
  /** Opens the sheet with the rest; on a phone, at the times to put it off to. */
  onMore?: (menu?: 'later') => void
  /** With their words, on a computer, where there is room. */
  named?: boolean
  /** At the end of a line, once it is wide: the menu hangs from there. */
  atEnd?: boolean
  /** What opens under Keep. */
  kept?: ReactNode
  className?: string
}) {
  const [later, setLater] = useState(false)
  const [keptMenu, setKeptMenu] = useState<{ wide: boolean }>()
  const memory = item.kept && !kept ? decide.memory : undefined
  const size = named ? 'max-lg:size-11 max-lg:p-0' : 'ui-btn--icon pointer-coarse:size-11'
  return (
    <div
      role="toolbar"
      data-act
      aria-label={words.decisions(item.title)}
      className={`relative z-raised flex shrink-0 items-center gap-0.5 has-aria-expanded:z-overlay ${className}`}
    >
      {actsOn(item, words, decide).map((a) => (
        <span key={a.id} className={a.id === 'later' || a.id === 'keep' ? 'relative' : 'contents'}>
          <Button
            variant="ghost"
            size="sm"
            className={`${size} ${a.on ? 'bg-accent-soft text-accent hover:bg-accent-soft hover:text-accent' : 'text-default'} ${a.id === 'later' && later ? 'bg-selected' : ''}`}
            aria-label={named ? undefined : a.label}
            data-on={a.on || undefined}
            aria-haspopup={a.id === 'later' ? 'menu' : undefined}
            aria-expanded={
              a.id === 'later' ? later : a.id === 'keep' && (kept || (memory && keptMenu)) ? true : undefined
            }
            disabled={a.off}
            onClick={() => {
              if (a.id === 'keep' && memory)
                return setKeptMenu(
                  keptMenu ? undefined : { wide: globalThis.matchMedia?.('(min-width: 1024px)').matches ?? true },
                )
              if (a.id !== 'later') return a.run()
              if (onMore && globalThis.matchMedia?.('(pointer: coarse)').matches) return onMore('later')
              setLater(!later)
            }}
          >
            <Icon name={a.icon} size="sm" className={a.on && a.id === 'keep' ? 'fill-current' : ''} />
            {named && (
              <span className="max-lg:sr-only">
                {a.on && a.id === 'read' ? (isEpisode(item) ? words.heard : words.isRead) : a.label}
              </span>
            )}
          </Button>
          {a.id === 'later' && later && (
            <Popover
              className={`w-56 ${atEnd ? 'start-0 end-auto @2xl:start-auto @2xl:end-0' : 'start-0 end-auto'}`}
              onClose={() => setLater(false)}
            >
              <LaterMenu
                words={words}
                lang={lang}
                off={putOff(item)}
                onPick={(until) => {
                  setLater(false)
                  decide.onLater(item, until)
                }}
              />
            </Popover>
          )}
          {a.id === 'keep' && kept}
          {a.id === 'keep' && memory && keptMenu && (
            <KeptMenu
              {...keptMenuOf(item, memory)}
              words={words}
              wide={keptMenu.wide}
              atEnd={atEnd}
              onClose={() => setKeptMenu(undefined)}
            />
          )}
        </span>
      ))}
      {onMore && (
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon text-default pointer-coarse:size-11"
          aria-label={words.whyAndActions(item.title)}
          aria-haspopup="dialog"
          onClick={() => onMore()}
        >
          <Icon name="ellipsis" size="sm" />
        </Button>
      )}
    </div>
  )
}
