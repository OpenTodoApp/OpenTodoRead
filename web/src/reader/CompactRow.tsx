import { useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { whereIs } from '../library/when'
import { hueOf, Icon } from '../ui'
import { CardSheet } from './CardSheet'
import { pressing, Tick } from './choosing'
import { EntryBar } from './EntryBar'
import { isEpisode, minutesOf } from './episodes'
import type { Decide } from './ItemRow'
import { shortDay } from './place'
import { reasonsOf } from './reasons'
import { stateOf } from './state'

/** An article on one line, to look through many of them on a computer: its title, where it is from, how long it takes, its
 * day unless that stands over it, and what can be decided about it. Beside an open article it takes two. */
export function CompactRow({
  item,
  words,
  lang,
  now,
  active = false,
  sourced = true,
  dated = true,
  onOpen,
  onVersion,
  onCorrect,
  decide,
}: {
  item: Item
  words: Words
  lang: string
  now?: number
  active?: boolean
  /** Whether it says its source: not in the list of one. */
  sourced?: boolean
  dated?: boolean
  onOpen: (item: Item) => void
  onVersion?: (id: number) => void
  onCorrect?: (item: Item, more: boolean) => void
  decide: Decide
}) {
  const [sheet, setSheet] = useState<'later' | true | false>(false)
  const state = stateOf(item)
  const over = state === 'read' || state === 'skipped'
  const minutes = minutesOf(item)
  const picking = !!decide.onPick
  const { onGrab } = decide
  return (
    <li
      data-id={item.id}
      onPointerDown={
        onGrab && !picking
          ? (e) => !(e.target as Element).closest('[role=toolbar], dialog') && onGrab(item, e)
          : undefined
      }
      className={`compact-row @container relative transition-opacity data-dragging:opacity-50 has-aria-expanded:z-overlay ${decide.leaving ? 'opacity-0' : ''}`}
    >
      <div
        className={`flex min-w-0 flex-col rounded-control px-3 py-1 @2xl:h-10 @2xl:flex-row @2xl:items-center @2xl:gap-4 @2xl:py-0 ${picking ? 'ps-11 select-none' : ''} ${
          decide.picked
            ? 'bg-accent-soft'
            : active
              ? 'bg-selected'
              : decide.selected
                ? 'bg-selected-row'
                : 'hover:bg-selected-row'
        }`}
      >
        {picking && <Tick on={decide.picked} className="start-3 top-2.5" />}
        <button
          type="button"
          {...pressing(item, decide, onOpen)}
          aria-current={active || undefined}
          className="flex min-w-0 flex-1 cursor-pointer items-center gap-2 py-1 text-start outline-none after:absolute after:inset-0 after:rounded-control focus-visible:after:outline-2 focus-visible:after:-outline-offset-2 focus-visible:after:outline-focus"
        >
          {state === 'started' ? (
            <Icon
              name={isEpisode(item) ? 'headphones' : 'book-open'}
              size="xs"
              label={words.library.started}
              className="shrink-0 text-accent"
            />
          ) : (
            <span
              aria-hidden
              data-hue={hueOf(item.source)}
              className={`mx-0.5 size-2 shrink-0 rounded-full bg-hue-solid ${over ? 'opacity-40' : ''}`}
            />
          )}
          <span className={`truncate font-serif text-base ${over ? 'text-muted' : 'text-strong'}`}>{item.title}</span>
          <span className="sr-only">{whereIs(item, words, lang, now)}</span>
        </button>
        <div className="flex min-w-0 shrink-0 items-center gap-3 text-meta text-muted @max-2xl:ps-5">
          {sourced && <span className="w-32 truncate @max-2xl:w-auto @max-2xl:min-w-0">{item.source}</span>}
          <span className="w-3.5 shrink-0 @max-2xl:empty:hidden">
            {item.paid && <Icon name="lock" size="xs" label={words.paid} />}
          </span>
          <span className="w-12 shrink-0 text-end tabular-nums @max-2xl:hidden">
            {!!minutes && words.minutes(minutes)}
          </span>
          {dated && (
            <time dateTime={item.published} className="min-w-14 shrink-0 text-end whitespace-nowrap tabular-nums">
              {shortDay(new Date(item.published), lang, now)}
            </time>
          )}
          {!picking && (
            <EntryBar
              item={item}
              words={words}
              lang={lang}
              decide={decide}
              onMore={(menu) => setSheet(menu ?? true)}
              atEnd
              className="ms-auto"
            />
          )}
        </div>
      </div>
      {sheet && (
        <CardSheet
          item={item}
          words={words}
          lang={lang}
          reasons={reasonsOf(item, words, lang)}
          decide={decide}
          onCorrect={onCorrect}
          onVersion={onVersion}
          start={sheet === 'later' ? 'later' : undefined}
          onClose={() => setSheet(false)}
        />
      )}
    </li>
  )
}
