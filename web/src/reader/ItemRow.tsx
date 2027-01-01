import { useId, useMemo, useState, type PointerEvent } from 'react'
import type { Item } from '../api'
import { useCollectionHue } from '../collections/hues'
import type { Words } from '../i18n/words'
import { Chip, hueOf, Icon } from '../ui'
import { levels, nameIn } from './collections'
import { CardSheet } from './CardSheet'
import { pressing, Tick } from './choosing'
import { editedSince } from './Edits'
import { EntryBar } from './EntryBar'
import { isEpisode, minutesOf } from './episodes'
import { when } from './place'
import { lead as firstWords } from './plain'
import { ReasonList } from './ReasonList'
import { whereIs } from '../library/when'
import { reasonsOf } from './reasons'
import { stateOf } from './state'
import { Swipe } from './Swipe'
import { narrowThumb, Thumb, wideThumb } from './Thumb'
import { useHold } from './useHold'
import { MoreSources, VersionList } from './VersionList'

/** What a card can decide without opening the article (the triage the maintainer chose: A, in the list). */
export type Decide = {
  /** The card the keys act on. */
  selected: boolean
  /** The card is going away after a decision, to the side it went. */
  leaving?: 'left' | 'right'
  /** The person's collections, to put the article in one. */
  collections: string[]
  /** Put off until an RFC 3339 time, or "someday"; "" brings it back now. */
  onLater: (item: Item, until: string) => void
  /** Puts it in a collection or takes it out, and says whether that was saved. */
  onCollect: (item: Item, collection: string, on: boolean) => Promise<boolean>
  /** Lets it pass without opening it; one skipped comes back. */
  onSkip: (item: Item) => void
  /** Says that it was read, or heard, or, of one that was, that it was not. */
  onRead: (item: Item) => void
  /** Keeps it, or goes where it is kept. */
  onKeep: (item: Item) => void
  /** Of one that is kept, the menu of what is kept opens where it was pressed, instead of leaving the page. */
  memory?: {
    demo: boolean
    onForgotten: (item: Item) => void
    onPlaced: (item: Item, collections: string[]) => void
    onProblem: (problem: string) => void
    /** Opens it, to see a highlight. */
    onOpen: (item: Item) => void
  }
  /** A press on the card, which may become a drag. */
  onGrab?: (item: Item, e: PointerEvent<HTMLElement>) => void
  /** Begins choosing many, with this one; absent where many cannot be decided on at once. */
  onSelect?: (item: Item) => void
  /** While the person chooses, a press on the card is this and nothing else is on it: it ticks it, or lets it go; with
   * range, all those between it and the last. */
  onPick?: (item: Item, range: boolean) => void
  /** It is among those chosen. */
  picked?: boolean
}

/** The one card of an article, in the five, every list and the similar ones ("La scheda", chosen by the maintainer): its
 * source, how long it takes and why it is here in a word or two, then the title, and nothing else. A tap opens it.
 *
 * What can be decided is always in sight (EntryBar): at the end of a wide row, under the title of a narrow one. Resting on
 * the reason tells the whole of it. The dots, or a held finger, open a sheet with the reasons and every action by name; a
 * finger swipes it right for later and left to skip. A decided one folds away toward its side. */
export function ItemRow({
  item,
  number,
  within,
  sourced = true,
  words,
  lang,
  active = false,
  now,
  onOpen,
  onVersion,
  decide,
  onCorrect,
}: {
  item: Item
  /** Its place in a collection that has an order of its own. */
  number?: number
  /** The collection whose list it is in: its name is over the list. */
  within?: string
  /** Whether it says its source: not in the list of one. */
  sourced?: boolean
  words: Words
  lang: string
  active?: boolean
  now?: number
  onOpen: (item: Item) => void
  /** Opens another article on the same news; without it the row does not tell them. */
  onVersion?: (id: number) => void
  decide?: Decide
  /** The person's thumb on it: more or less like this. */
  onCorrect?: (item: Item, more: boolean) => void
}) {
  const collectionHue = useCollectionHue()
  const [sheet, setSheet] = useState<'later' | true | false>(false)
  const [spread, setSpread] = useState(false)
  const versions = useId()
  const minutes = minutesOf(item)
  const started = stateOf(item) === 'started'
  const reasons = reasonsOf(item, words, lang)
  const why = reasons.length > 0 && !item.read
  const chips = item.labels.filter((l) => l !== item.byRule && l !== within)
  // In a collection, one below it by the rest of its name.
  const named = (l: string) => levels(nameIn(l, within))
  const temporary = new Set(item.aiLabels?.filter((l) => l.temporary).map((l) => l.label))
  // On a phone a card shows a few words of the article under its title, as a reader's list does.
  const excerpt = useMemo(() => firstWords(item.summary), [item.summary])
  const lead = excerpt && excerpt !== item.title ? excerpt : ''
  // "New" says nothing on a phone, where an unread title is already bold.
  const fresh = why && reasons[0].icon === 'clock' && !item.later
  const leaving = decide?.leaving
  const picking = !!decide?.onPick
  const acts = !picking && (!!decide || !!onCorrect)
  const swipes = picking ? undefined : decide
  const hold = useHold(acts ? () => setSheet(true) : undefined)
  // What is pressed inside the actions is not the card.
  const onGrab = picking ? undefined : decide?.onGrab
  const grab =
    onGrab &&
    ((e: PointerEvent<HTMLElement>) => {
      if (!(e.target as Element).closest('[role=toolbar], [data-act], dialog')) onGrab(item, e)
    })

  return (
    <li
      data-id={item.id}
      onPointerDown={grab}
      className={`grid data-dragging:opacity-50 transition-[grid-template-rows,opacity,translate] duration-(--duration-emphasis) ease-calm motion-reduce:transition-none ${
        leaving
          ? `grid-rows-[0fr] opacity-0 ${leaving === 'left' ? '-translate-x-8' : 'translate-x-8'}`
          : 'grid-rows-[1fr]'
      }`}
    >
      <div className="min-h-0 has-aria-expanded:min-h-auto">
        <div
          {...hold}
          className="@container relative isolate rounded-card focus-within:z-raised hover:z-raised has-aria-expanded:z-overlay max-lg:rounded-none"
        >
          <Swipe
            words={words}
            className="rounded-card max-lg:rounded-none"
            onLater={swipes && (() => swipes.onLater(item, 'someday'))}
            onSkip={swipes && (() => swipes.onSkip(item))}
          >
            <div
              className={`relative flex flex-col rounded-card px-3 pt-3 pb-1.5 @2xl:flex-row @2xl:items-center @2xl:gap-6 @2xl:pb-3 max-lg:rounded-none ${
                picking ? 'select-none ps-11' : ''
              } ${
                decide?.picked
                  ? 'bg-accent-soft'
                  : active
                    ? 'bg-selected'
                    : decide?.selected
                      ? 'bg-selected-row'
                      : 'hover:bg-selected-row'
              }`}
            >
              {picking && <Tick on={decide.picked} className="start-3 top-3" />}
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <div className="flex h-5 min-w-0 items-center gap-2 text-meta text-muted">
                  {number && <span className="min-w-4 shrink-0 tabular-nums">{number}</span>}
                  {started ? (
                    <Icon name="book-open" size="xs" label={words.library.started} className="shrink-0 text-accent" />
                  ) : (
                    <span
                      aria-hidden="true"
                      data-hue={hueOf(item.source)}
                      className={`mx-0.5 size-2 shrink-0 rounded-full bg-hue-solid max-lg:hidden ${item.read ? 'opacity-40' : ''}`}
                    />
                  )}
                  {isEpisode(item) ? (
                    <Icon
                      name="headphones"
                      size="xs"
                      label={words.episode}
                      className={`shrink-0 ${item.position ? 'text-accent' : ''}`}
                    />
                  ) : (
                    !item.url && (
                      <Icon
                        name={item.file ? 'file-text' : 'mail'}
                        size="xs"
                        label={item.file ? words.document : words.newsletter}
                        className="shrink-0"
                      />
                    )
                  )}
                  {sourced && <span className="truncate">{item.source}</span>}
                  {minutes ? (
                    <>
                      {sourced && <span aria-hidden="true">·</span>}
                      <span className="shrink-0 tabular-nums">
                        {(item.position ? words.minutesLeft : words.minutes)(minutes)}
                      </span>
                    </>
                  ) : null}
                  {item.paid && <Icon name="lock" size="xs" label={words.paid} className="shrink-0" />}
                  {editedSince(item) && (
                    <>
                      <span aria-hidden="true">·</span>
                      <span className="shrink-0 font-medium text-default">{words.editedShort}</span>
                    </>
                  )}
                  {item.versions && onVersion && (
                    <MoreSources
                      item={item}
                      words={words}
                      id={versions}
                      open={spread}
                      onToggle={() => setSpread(!spread)}
                    />
                  )}
                  {why && (
                    <Badge
                      reasons={reasons}
                      onAsk={() => setSheet(true)}
                      phone={`@2xl:order-1 ${fresh ? 'max-lg:hidden' : ''}`}
                    />
                  )}
                  {chips.length > 0 && (
                    <span className="flex shrink-0 items-center gap-1 max-lg:hidden @2xl:order-1">
                      <Chip
                        hue={collectionHue(chips[0])}
                        temporary={temporary.has(chips[0])}
                        title={temporary.has(chips[0]) ? words.temporaryLabel : undefined}
                      >
                        <span className="max-w-24 truncate">{named(chips[0])}</span>
                      </Chip>
                      {chips.length > 1 && (
                        <span data-tip={chips.slice(1).map(named).join(', ')}>+{chips.length - 1}</span>
                      )}
                    </span>
                  )}
                  <span className="ms-auto flex shrink-0 items-center gap-2 @2xl:ms-0">
                    {(sourced || !!minutes) && (
                      <span aria-hidden="true" className="@max-2xl:hidden">
                        ·
                      </span>
                    )}
                    {item.said !== undefined && (
                      <Icon
                        name={item.said ? 'thumbs-up' : 'thumbs-down'}
                        size="xs"
                        label={item.said ? words.moreLikeThis : words.lessLikeThis}
                        className={`fill-current ${item.said ? 'text-accent' : ''}`}
                      />
                    )}
                    <time dateTime={item.published} className="tabular-nums">
                      {when(item.published, lang, now)}
                    </time>
                  </span>
                </div>
                <div className="flex items-start gap-4">
                  {/* The button covers the whole card; what else can be pressed lies over it (z-raised, or later here). */}
                  <button
                    type="button"
                    {...pressing(item, decide, onOpen)}
                    aria-current={active}
                    className="min-w-0 flex-1 cursor-pointer text-left outline-none after:absolute after:inset-0 after:rounded-card focus-visible:after:outline-2 focus-visible:after:-outline-offset-2 focus-visible:after:outline-focus"
                  >
                    <span
                      className={`line-clamp-2 font-serif text-[1.0625rem] leading-snug max-lg:text-[1.1875rem] ${item.read ? 'text-muted' : 'text-strong'}`}
                    >
                      {item.title}
                    </span>
                    {lead && (
                      <span className="mt-1 line-clamp-2 text-meta text-muted lg:hidden" data-excerpt>
                        {lead}
                      </span>
                    )}
                    {!started && <span className="sr-only">{whereIs(item, words, lang)}</span>}
                  </button>
                  <Thumb item={item} className={narrowThumb} />
                </div>
                {spread && item.versions && onVersion && (
                  <VersionList item={item} words={words} lang={lang} id={versions} now={now} onOpen={onVersion} />
                )}
              </div>
              <Thumb item={item} className={wideThumb} />
              {decide && !picking && (
                <EntryBar
                  item={item}
                  words={words}
                  lang={lang}
                  decide={decide}
                  onMore={(menu) => setSheet(menu ?? true)}
                  atEnd
                  className="flush mt-0.5 @2xl:ms-0 @2xl:mt-0"
                />
              )}
            </div>
          </Swipe>
        </div>
      </div>
      {sheet && (
        <CardSheet
          item={item}
          words={words}
          lang={lang}
          reasons={reasons}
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

/** The strongest reason in a word or two. Resting on it, or the focus, tells every reason whole, over the cards around;
 * pressing it opens the same in the card's sheet. */
function Badge({
  reasons,
  phone,
  onAsk,
}: {
  reasons: Reasoned
  /** How it shows on a phone: a quiet word, or nothing. */
  phone: string
  onAsk: () => void
}) {
  const id = useId()
  // Near the foot of the window the whole reason opens upward, so it is never cut.
  const [up, setUp] = useState(false)
  const place = (e: { currentTarget: HTMLElement }) =>
    setUp(e.currentTarget.getBoundingClientRect().bottom + 200 > innerHeight)
  return (
    <span className={`group/why flex shrink-0 ${phone}`} onPointerEnter={place} onFocus={place}>
      <button
        type="button"
        aria-describedby={id}
        aria-haspopup="dialog"
        onClick={onAsk}
        className="relative z-raised inline-flex cursor-pointer items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-hint text-accent max-lg:bg-transparent max-lg:px-0"
      >
        <Icon name={reasons[0].icon} size="xs" />
        <span className="max-w-32 truncate">{reasons[0].short}</span>
      </button>
      <span
        id={id}
        role="tooltip"
        className={`pointer-events-none absolute start-3 z-tooltip hidden w-[min(22rem,calc(100%-1.5rem))] rounded-card border border-default bg-pop p-3 shadow-2 group-has-focus-visible/why:block pointer-fine:group-hover/why:block ${
          up ? 'bottom-full mb-1' : 'top-full'
        }`}
      >
        <ReasonList reasons={reasons} />
      </span>
    </span>
  )
}

type Reasoned = ReturnType<typeof reasonsOf>
