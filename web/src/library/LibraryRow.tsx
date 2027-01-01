import { useState, type ComponentProps, type PointerEvent, type ReactNode } from 'react'
import type { Item, Kept } from '../api'
import type { Words } from '../i18n/words'
import { isEpisode, minutesOf } from '../reader/episodes'
import { shortDay } from '../reader/place'
import { stateOf } from '../reader/state'
import { hueOf, Icon } from '../ui'
import { CardSheet } from '../reader/CardSheet'
import { pressing, Tick } from '../reader/choosing'
import { levels, nameIn } from '../reader/collections'
import { editedSince } from '../reader/Edits'
import { EntryBar } from '../reader/EntryBar'
import type { Decide } from '../reader/ItemRow'
import { narrowThumb, Thumb, wideThumb } from '../reader/Thumb'
import { KeptAct } from '../memory/KeptAct'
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
  searched = false,
  saying,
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
  /** Found by a search, which is under no day: it says when it came out, and the buttons where it is. */
  searched?: boolean
  /** A sentence of it, under the title: why it is listed. */
  saying?: string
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
        press={pressing(item, decide, onOpen)}
        picture={(look) => <Thumb item={item} className={look} />}
        under={
          saying && (
            <span className="line-clamp-3 font-serif text-[0.9375rem] leading-[1.5] text-default">{saying}</span>
          )
        }
        tick={decide.onPick && { on: decide.picked }}
        end={
          !decide.onPick && (
            <EntryBar
              item={item}
              words={words}
              lang={lang}
              decide={decide}
              onMore={(menu) => setSheet(menu ?? true)}
              atEnd
              className="flush @2xl:ms-0"
            />
          )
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
        {item.paid && <Icon name="lock" size="xs" label={words.paid} className="shrink-0" />}
        {editedSince(item) && <span className="shrink-0 font-medium text-default">· {words.editedShort}</span>}
        {item.labels.length > 0 && (
          <span className="min-w-0 truncate max-lg:hidden">· {item.labels.map(levels).join(', ')}</span>
        )}
        {searched && <span className="shrink-0">· {shortDay(new Date(item.published), lang, now)}</span>}
        {/* The clock that is lit says that it is put off, and a day over the row when it was read. */}
        <span
          className={`shrink-0 ${state === 'later' || (over && !dated) || (searched && state !== 'started') ? 'sr-only' : ''}`}
        >
          · {whereIs(item, words, lang, now, dated)}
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

/** Something kept, as a row like an article's, wherever it is listed: it says when it was kept, and in the list of a
 * collection what the person marked in it. */
export function KeptLine({
  kept: k,
  words,
  lang,
  now,
  demo,
  active = false,
  within,
  marked = false,
  onOpen,
  onChanged,
  onGrab,
  tick,
  onPick,
}: {
  kept: Kept
  words: Words
  lang: string
  now?: number
  demo?: boolean
  /** It is open beside the list. */
  active?: boolean
  /** The collection it is listed in, which it does not say; of one below, it says the rest of the name. */
  within?: string
  /** With its first highlight and the note on it. */
  marked?: boolean
  onOpen: (id: number) => void
  /** Its collections changed, or it was taken out. */
  onChanged: () => void
  /** A press on it, which may become a drag to a collection. */
  onGrab?: (e: PointerEvent<HTMLElement>) => void
  /** The person is choosing: whether this one is chosen, and how it is pressed. */
  tick?: { on: boolean }
  /** Chooses it or lets it go, with range all those up to it; held with a key, a press begins choosing. */
  onPick?: (id: number, range: boolean) => void
}) {
  const mark = marked ? k.marks[0] : undefined
  const places = k.collections.filter((c) => c !== within).map((c) => nameIn(c, within))
  return (
    <Row
      title={k.title}
      source={k.source}
      open={active}
      press={
        tick
          ? { role: 'checkbox', 'aria-checked': tick.on, onClick: (e) => onPick?.(k.id, e.shiftKey) }
          : { onClick: (e) => (onPick && (e.metaKey || e.ctrlKey || e.shiftKey) ? onPick(k.id, false) : onOpen(k.id)) }
      }
      tick={tick}
      onGrab={tick ? undefined : onGrab}
      beside
      under={
        mark && (
          <span className="mt-1 flex flex-col gap-1 border-s-2 border-accent ps-3">
            <span className="line-clamp-3 font-serif text-[0.9375rem] leading-[1.5] text-default">{mark.quote}</span>
            {mark.note && (
              <span className="flex items-start gap-1.5 text-meta text-default">
                <Icon name="pencil" size="xs" className="mt-0.5 shrink-0" />
                <span className="line-clamp-2">{mark.note}</span>
              </span>
            )}
          </span>
        )
      }
      end={!tick && <KeptAct kept={k} words={words} demo={demo} onOpen={() => onOpen(k.id)} onChanged={onChanged} />}
    >
      {places.length > 0 && (
        <>
          <span className="min-w-0 truncate max-lg:hidden">· {places.map(levels).join(', ')}</span>
          {/* A phone has room for the last level. */}
          <span className="min-w-0 truncate lg:hidden">· {places.map((c) => c.split('/').at(-1)).join(', ')}</span>
        </>
      )}
      {k.placedBy === 'ai' && places.length > 0 && (
        <span data-tip={words.placedByAi} className="shrink-0">
          <Icon name="sparkles" size="xs" label={words.placedByAi} />
        </span>
      )}
      <span className="shrink-0">· {since(k.keptAt, words, lang, now)}</span>
    </Row>
  )
}

function Row({
  id,
  title,
  source,
  quiet = false,
  selected = false,
  open = false,
  press,
  onGrab,
  tick,
  picture,
  end,
  beside = false,
  under,
  children,
}: {
  id?: number
  title: string
  source: string
  quiet?: boolean
  selected?: boolean
  /** It is the one open beside the list. */
  open?: boolean
  press: ComponentProps<'button'>
  onGrab?: (e: PointerEvent<HTMLElement>) => void
  /** The person is choosing: whether this one is chosen. */
  tick?: { on?: boolean }
  /** Its picture, with the look it has in a narrow row or in a wide one. */
  picture?: (look: string) => ReactNode
  end?: ReactNode
  /** The end is one button: beside the text on a phone too. */
  beside?: boolean
  /** What stands under the title. */
  under?: ReactNode
  children?: ReactNode
}) {
  return (
    <li
      data-id={id}
      onPointerDown={onGrab}
      className={`group/row @container relative min-w-0 data-dragging:opacity-50 border-b has-aria-expanded:z-overlay border-soft py-1 last:border-b-0 ${tick?.on ? 'rounded-card bg-accent-soft' : selected ? 'rounded-card bg-selected-row' : open ? '-mx-3 rounded-card bg-selected px-3' : ''} ${tick ? '-mx-3 ps-11 pe-3 select-none' : ''}`}
    >
      {tick && <Tick on={tick.on} className="start-3 top-3.5" />}
      <div
        className={
          beside
            ? `flex gap-3 ${under ? 'items-start' : 'items-center'}`
            : 'flex flex-col @2xl:flex-row @2xl:items-center @2xl:gap-6'
        }
      >
        <div className="flex min-w-0 flex-1 items-start gap-4">
          <button
            type="button"
            {...press}
            aria-current={open || undefined}
            className={`flex min-w-0 flex-1 cursor-pointer flex-col gap-1 rounded-control py-2.5 text-start ${tick ? 'after:absolute after:inset-0' : ''}`}
          >
            <span className="flex min-w-0 flex-col-reverse gap-1">
              {/* Said first, though it stands under where it is from. */}
              <span
                className={`line-clamp-2 font-serif text-[1.0625rem] leading-snug max-lg:text-[1.1875rem] ${tick ? '' : 'group-hover/row:underline'} ${quiet ? 'text-muted' : 'text-strong'}`}
              >
                {title}
              </span>
              <span className="flex h-5 min-w-0 items-center gap-1 text-meta text-muted">
                <span
                  aria-hidden="true"
                  data-hue={hueOf(source)}
                  className="mx-0.5 size-2 shrink-0 rounded-full bg-hue-solid max-lg:hidden"
                />
                <span className="truncate">{source}</span>
                {children}
              </span>
            </span>
            {under}
          </button>
          {picture?.(`mt-3 ${narrowThumb}`)}
        </div>
        {picture?.(wideThumb)}
        {end && (
          <div className={`shrink-0 max-lg:pb-1 ${beside ? 'pointer-coarse:-me-1.5' : ''} ${under ? 'pt-2.5' : ''}`}>
            {end}
          </div>
        )}
      </div>
    </li>
  )
}
