import { useState, type ReactNode } from 'react'
import type { Item, Kept } from '../api'
import type { Words } from '../i18n/words'
import { isEpisode, minutesOf } from '../reader/episodes'
import { stateOf } from '../reader/state'
import { hueOf, Icon } from '../ui'
import { CardSheet } from '../reader/CardSheet'
import { EntryBar } from '../reader/EntryBar'
import type { Decide } from '../reader/ItemRow'
import { since, whereIs } from './when'

/** An article in the library: its title in the type it is read in, where it is from, how long there is to its end, where
 * it is kept and where it is, in words, and what can be decided about it. Moving it changes the words: the row stays. */
export function LibraryRow({
  item,
  words,
  lang,
  now,
  selected = false,
  dated = true,
  decide,
  onOpen,
}: {
  item: Item
  words: Words
  lang: string
  now?: number
  /** The keys are on it. */
  selected?: boolean
  /** Whether it says the day it was read: not under that day. */
  dated?: boolean
  decide: Decide
  onOpen: (item: Item) => void
}) {
  const [sheet, setSheet] = useState<'later' | true | false>(false)
  const state = stateOf(item)
  const over = state === 'read' || state === 'skipped'
  const minutes = minutesOf(item)
  const left = state === 'started' && !isEpisode(item) ? item.left : undefined
  return (
    <>
      <Row
        id={item.id}
        title={item.title}
        source={item.source}
        quiet={over}
        selected={selected}
        onOpen={() => onOpen(item)}
        end={
          <EntryBar
            item={item}
            words={words}
            lang={lang}
            decide={decide}
            onMore={(menu) => setSheet(menu ?? true)}
            atEnd
            className="-ms-2 @2xl:ms-0"
          />
        }
      >
        {isEpisode(item) && <Icon name="headphones" size="xs" label={words.episode} className="shrink-0" />}
        {!!minutes && (
          <span className="shrink-0">
            ·{' '}
            {left
              ? words.library.minutesToEnd(left)
              : (item.position && !over ? words.minutesLeft : words.minutes)(minutes)}
          </span>
        )}
        {!!item.kept && (
          <span className="flex min-w-0 items-center gap-1 text-accent">
            <Icon name="bookmark" size="xs" label={words.kept} className="shrink-0 fill-current" />
            {item.keptIn && <span className="truncate max-lg:sr-only">{item.keptIn.split('/').join(' › ')}</span>}
          </span>
        )}
        <span className={`flex shrink-0 items-center gap-1 ${over ? '' : 'text-accent'}`}>
          <span aria-hidden="true" className="text-muted">
            ·
          </span>
          {whereIs(item, words, lang, now, dated)}
        </span>
      </Row>
      {sheet && (
        <CardSheet
          item={item}
          words={words}
          lang={lang}
          reasons={[]}
          decide={decide}
          start={sheet === 'later' ? sheet : undefined}
          onClose={() => setSheet(false)}
        />
      )}
    </>
  )
}

/** Something kept, as a row like an article's: it says when it was kept. */
export function KeptLine({
  kept: k,
  words,
  lang,
  now,
  onOpen,
}: {
  kept: Kept
  words: Words
  lang: string
  now?: number
  onOpen: (id: number) => void
}) {
  return (
    <Row
      title={k.title}
      source={k.source}
      onOpen={() => onOpen(k.id)}
      end={
        <span className="flex min-h-8 shrink-0 items-center px-2 text-meta whitespace-nowrap text-muted pointer-coarse:min-h-11">
          {since(k.keptAt, words, lang, now)}
        </span>
      }
    >
      {k.category && (
        <span className="flex min-w-0 items-center gap-1 text-accent">
          <Icon name="bookmark" size="xs" className="shrink-0 fill-current" />
          <span className="truncate">{k.category.split('/').join(' › ')}</span>
        </span>
      )}
    </Row>
  )
}

function Row({
  id,
  title,
  source,
  quiet = false,
  selected = false,
  onOpen,
  end,
  children,
}: {
  id?: number
  title: string
  source: string
  quiet?: boolean
  selected?: boolean
  onOpen: () => void
  end: ReactNode
  children?: ReactNode
}) {
  return (
    <li
      data-id={id}
      className={`group/row @container relative min-w-0 border-b has-aria-expanded:z-overlay border-soft py-1 last:border-b-0 ${selected ? 'rounded-card bg-selected-row' : ''}`}
    >
      <div className="flex flex-col @2xl:flex-row @2xl:items-center @2xl:gap-6">
        <button
          type="button"
          onClick={onOpen}
          className="min-w-0 flex-1 cursor-pointer rounded-control py-2.5 text-start"
        >
          <span
            className={`line-clamp-2 font-serif text-[1.0625rem] leading-snug max-lg:text-[1.1875rem] group-hover/row:underline ${quiet ? 'text-muted' : 'text-strong'}`}
          >
            {title}
          </span>
          <span className="mt-1 flex min-w-0 items-center gap-1.5 text-meta text-muted">
            <span aria-hidden="true" data-hue={hueOf(source)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
            <span className="truncate">{source}</span>
            {children}
          </span>
        </button>
        <div className="shrink-0 max-lg:pb-1">{end}</div>
      </div>
    </li>
  )
}
