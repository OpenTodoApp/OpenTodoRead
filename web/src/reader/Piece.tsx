import { useId, useMemo, useState, type PointerEvent, type ReactNode } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { useQueue } from '../player/useQueue'
import { Button, Icon } from '../ui'
import { CardSheet } from './CardSheet'
import { pressing, Tick } from './choosing'
import { EntryBar } from './EntryBar'
import { editedSince } from './Edits'
import { isEpisode, minutesOf } from './episodes'
import type { Decide } from './ItemRow'
import { when } from './place'
import { lead as firstWords } from './plain'
import { whereIs } from '../library/when'
import { reasonsOf } from './reasons'
import { stateOf } from './state'
import { Swipe } from './Swipe'
import { useHold } from './useHold'
import { MoreSources, VersionList } from './VersionList'

/** An article as something to read rather than a row to decide on ("La soglia", chosen by the maintainer): where it is
 * from and how long it takes, its title in the type it will be read in, and its picture when it has one. Large, it
 * also has its first words and the way in. What can be decided is under its title (EntryBar), and all of it by name in its
 * sheet, behind the dots or a held finger; a finger still swipes it, and the keys and the mouse still move it. */
export function Piece({
  item,
  words,
  lang,
  large = false,
  inList = false,
  active = false,
  number,
  decide,
  onOpen,
  onVersion,
  onListen,
  onCorrect,
  action,
}: {
  item: Item
  words: Words
  lang: string
  large?: boolean
  /** One of a list shown as cards: with its date, and with the ground and the marks of a row. */
  inList?: boolean
  /** The article open beside the list. */
  active?: boolean
  /** Its place in a list put in order by hand. */
  number?: number
  decide?: Decide
  onOpen: (item: Item) => void
  /** Opens another article on the same news: from its line in a list, else from its sheet. */
  onVersion?: (id: number) => void
  /** Hears it at once; absent where it cannot be heard. */
  onListen?: (item: Item) => void
  onCorrect?: (item: Item, more: boolean) => void
  /** One thing to press at its end, while small. */
  action?: ReactNode
}) {
  const [sheet, setSheet] = useState<'later' | true | false>(false)
  const [spread, setSpread] = useState(false)
  const versions = useId()
  const told = inList && item.versions ? onVersion : undefined
  // The address of a picture that did not come: the card is then one of words alone.
  const [missing, setMissing] = useState('')
  const picture = item.picture && item.picture !== missing ? item.picture : undefined
  const lead = useMemo(() => firstWords(item.summary), [item.summary])
  const picking = !!decide?.onPick
  const swipes = picking ? undefined : decide
  const hold = useHold(!picking && (decide || onCorrect) ? () => setSheet(true) : undefined)
  const leaving = decide?.leaving
  const grab =
    !picking &&
    decide?.onGrab &&
    ((e: PointerEvent<HTMLElement>) => {
      if (!(e.target as Element).closest('[data-act], dialog')) decide.onGrab!(item, e)
    })

  const image = picture && (
    <img
      src={picture}
      alt=""
      draggable={false}
      decoding="async"
      loading={large ? 'eager' : 'lazy'}
      onError={() => setMissing(picture)}
      className={`bg-sunken object-cover ${
        large
          ? 'aspect-16/9 w-full rounded-phone-card lg:aspect-4/3'
          : inList
            ? `aspect-16/9 w-full rounded-phone-card ${item.read ? 'opacity-60' : ''}`
            : `size-20 shrink-0 rounded-picture lg:size-24 ${item.read ? 'opacity-60' : ''}`
      }`}
    />
  )
  // The title's button covers the whole card; what else can be pressed lies over it (z-raised).
  const title = (
    <button
      type="button"
      {...pressing(item, decide, onOpen)}
      aria-current={active}
      className={`cursor-pointer text-left outline-none after:absolute ${inList ? 'after:inset-0' : 'after:-inset-3'} after:rounded-card focus-visible:after:outline-2 focus-visible:after:outline-focus`}
    >
      {item.title}
      {stateOf(item) !== 'started' && <span className="sr-only">{whereIs(item, words, lang)}</span>}
    </button>
  )
  const from = (
    <From item={item} words={words}>
      {told && (
        <MoreSources item={item} words={words} id={versions} open={spread} onToggle={() => setSpread(!spread)} />
      )}
    </From>
  )
  const bar = (at: string) =>
    decide &&
    !picking && (
      <EntryBar
        item={item}
        words={words}
        lang={lang}
        decide={decide}
        onMore={(menu) => setSheet(menu ?? true)}
        className={at}
      />
    )

  return (
    <li
      data-id={item.id}
      onPointerDown={grab || undefined}
      className={`grid transition-[grid-template-rows,opacity,translate] duration-(--duration-emphasis) ease-calm data-dragging:opacity-50 motion-reduce:transition-none ${
        leaving
          ? `grid-rows-[0fr] opacity-0 ${leaving === 'left' ? '-translate-x-8' : 'translate-x-8'}`
          : 'grid-rows-[1fr]'
      }`}
    >
      <div {...hold} className="relative min-h-0 min-w-0 has-aria-expanded:z-overlay">
        <Swipe
          words={words}
          className={inList ? 'h-full rounded-card' : decide ? 'rounded-card' : ''}
          onLater={swipes && (() => swipes.onLater(item, 'someday'))}
          onSkip={swipes && (() => swipes.onSkip(item))}
        >
          {large ? (
            <article
              className={`relative grid gap-6 rounded-card ${picture ? 'lg:grid-cols-[1.15fr_1fr] lg:items-center lg:gap-10' : ''} ${ring(decide)}`}
            >
              {image}
              <div className={picture ? '' : 'max-w-[44rem]'}>
                {from}
                <h2
                  className={`mt-2 font-serif text-[1.75rem] leading-[1.15] tracking-[-0.01em] text-strong ${picture ? 'lg:text-[2.25rem]' : 'lg:text-[2.75rem]'}`}
                >
                  {title}
                </h2>
                {lead && lead !== item.title && (
                  <p className="mt-3 line-clamp-4 font-serif text-[1.0625rem] leading-[1.6] text-default">{lead}</p>
                )}
                <div
                  data-act
                  className="relative z-raised mt-5 flex flex-wrap items-center gap-x-2 gap-y-3 has-aria-expanded:z-overlay"
                >
                  {!item.read && (
                    <Button
                      variant="primary"
                      className="me-1 rounded-full px-5 max-lg:min-h-11"
                      onClick={() => onOpen(item)}
                    >
                      {words.readThis}
                    </Button>
                  )}
                  {onListen && (
                    <Button variant="ghost" className="max-lg:min-h-11" onClick={() => onListen(item)}>
                      <Icon name="headphones" /> {words.listen}
                    </Button>
                  )}
                  {bar(item.read && !onListen ? 'flush' : '')}
                </div>
              </div>
            </article>
          ) : (
            <article
              className={`relative flex rounded-card ${
                inList
                  ? `h-full flex-col gap-3 p-3 ${picking ? 'select-none ps-11' : ''} ${decide?.picked ? 'bg-accent-soft' : active ? 'bg-selected' : decide?.selected ? 'bg-selected-row' : 'hover:bg-selected-row'}`
                  : `items-start gap-4 ${ring(decide)}`
              }`}
            >
              {inList && image}
              {picking && <Tick on={decide.picked} className="start-3 top-3" />}
              <div className={`min-w-0 ${inList ? '' : 'flex-1'}`}>
                <div className="flex h-5 items-center">
                  {number && <span className="me-2 shrink-0 text-meta text-muted tabular-nums">{number}</span>}
                  {from}
                  {inList && (
                    <time dateTime={item.published} className="ms-auto shrink-0 ps-2 text-meta text-muted tabular-nums">
                      {when(item.published, lang)}
                    </time>
                  )}
                </div>
                <h3
                  className={`mt-1.5 font-serif text-[1.25rem] leading-[1.25] ${item.read ? 'text-muted' : 'text-strong'}`}
                >
                  {title}
                </h3>
                {spread && told && (
                  <div className="mt-1.5">
                    <VersionList item={item} words={words} lang={lang} id={versions} onOpen={told} />
                  </div>
                )}
                {inList && !picture && lead && lead !== item.title && (
                  <p className="mt-2 line-clamp-6 font-serif text-body leading-relaxed text-muted">{lead}</p>
                )}
                {bar('mt-1 flush')}
              </div>
              {!inList && image}
              {action && (
                <span data-act className="relative z-raised self-center">
                  {action}
                </span>
              )}
            </article>
          )}
        </Swipe>
      </div>
      {sheet && (
        <CardSheet
          item={item}
          words={words}
          lang={lang}
          reasons={reasonsOf(item, words, lang)}
          decide={decide}
          onCorrect={onCorrect}
          start={sheet === 'later' ? 'later' : undefined}
          onVersion={onVersion}
          onClose={() => setSheet(false)}
        />
      )}
    </li>
  )
}

/** The card the keys are on. */
const ring = (decide?: Decide) => (decide?.selected ? 'outline-2 outline-offset-8 outline-focus' : '')

/** Where it is from and how long it takes: all a piece says besides its title. */
export function From({ item, words, children }: { item: Item; words: Words; children?: ReactNode }) {
  const minutes = minutesOf(item)
  const queued = useQueue().items.some((i) => i.id === item.id)
  return (
    <p className="flex min-w-0 items-center gap-2 text-meta text-muted">
      {stateOf(item) === 'started' && (
        <Icon name="book-open" size="xs" label={words.library.started} className="shrink-0 text-accent" />
      )}
      {isEpisode(item) && <Icon name="headphones" size="xs" label={words.episode} className="shrink-0" />}
      {queued && <Icon name="list-music" size="xs" label={words.inQueue} className="shrink-0 text-accent" />}
      <span className="truncate">{item.source}</span>
      {minutes ? (
        <>
          <span aria-hidden="true">·</span>
          <span className="shrink-0">{(item.position ? words.minutesLeft : words.minutes)(minutes)}</span>
        </>
      ) : null}
      {item.paid && <Icon name="lock" size="xs" label={words.paid} className="shrink-0" />}
      {editedSince(item) && (
        <>
          <span aria-hidden="true">·</span>
          <span className="shrink-0 font-medium text-default">{words.editedShort}</span>
        </>
      )}
      {children}
    </p>
  )
}
