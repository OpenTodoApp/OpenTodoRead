import { useId, useMemo, useRef, useState, type PointerEvent } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Chip, hueOf, Icon, type IconName } from '../ui'
import { CardSheet } from './CardSheet'
import { CollectMenu, LaterMenu, Popover } from './DecideMenus'
import { isEpisode, minutesOf } from './episodes'
import { putOff, when } from './place'
import { Reasons } from './Reasons'
import { reasonsOf } from './reasons'
import { Swipe } from './Swipe'
import { feel } from '../appShell'

/** What a card can decide without opening the article (the triage the maintainer chose: A, in the list). */
export type Decide = {
  /** The card the keys act on: its actions show, as under the pointer. */
  selected: boolean
  /** The card is going away after a decision, to the side it went. */
  leaving?: 'left' | 'right'
  /** The person's collections, to put the article in one. */
  collections: string[]
  /** Put off until an RFC 3339 time, or "someday"; "" brings it back now. */
  onLater: (item: Item, until: string) => void
  onCollect: (item: Item, collection: string) => void
  onSkip: (item: Item) => void
  /** A press on the card, which may become a drag. */
  onGrab?: (item: Item, e: PointerEvent<HTMLElement>) => void
}

/** The one card of an article, in the five, every list and the similar ones ("La scheda", chosen by the maintainer): its
 * source, how long it takes and why it is here in a word or two, then the title, and nothing else. A tap opens it.
 *
 * With a pointer, or on the card the keys are on, the actions take the end of the first line: put it off, collect it,
 * skip it, more or less like this. Resting on the reason tells the whole of it. Without a pointer the dots open a sheet
 * with the reasons and the same actions by name, and a finger swipes it right for later and left to skip. The card
 * keeps its height; a decided one folds away toward its side. */
export function ItemRow({
  item,
  words,
  lang,
  active = false,
  now,
  onOpen,
  decide,
  onCorrect,
}: {
  item: Item
  words: Words
  lang: string
  active?: boolean
  now?: number
  onOpen: (item: Item) => void
  decide?: Decide
  /** The person's thumb on it: more or less like this. */
  onCorrect?: (item: Item, more: boolean) => void
}) {
  const [menu, setMenu] = useState<'later' | 'collect' | null>(null)
  const [sheet, setSheet] = useState(false)
  const minutes = minutesOf(item)
  const reasons = reasonsOf(item, words, lang)
  const why = reasons.length > 0 && !item.read
  const chips = item.labels.filter((l) => l !== item.byRule)
  const temporary = new Set(item.aiLabels?.filter((l) => l.temporary).map((l) => l.label))
  // On a phone a card shows a few words of the article under its title, as a reader's list does.
  const excerpt = useMemo(() => plain(item.summary), [item.summary])
  const lead = excerpt && excerpt !== item.title ? excerpt : ''
  // "New" says nothing on a phone, where an unread title is already bold.
  const fresh = why && reasons[0].icon === 'clock' && !item.later
  const leaving = decide?.leaving
  const acts = !!decide || !!onCorrect
  const open = !!decide?.selected || !!menu
  // The room the actions take at the end of the line, so they never lie over the source or the reason.
  const room = decide
    ? open
      ? 'pointer-fine:pe-42'
      : 'pointer-fine:group-hover/card:pe-42 pointer-fine:group-has-focus-visible/card:pe-42'
    : onCorrect
      ? 'pointer-fine:group-hover/card:pe-18 pointer-fine:group-has-focus-visible/card:pe-18'
      : ''
  // A finger held on a card opens its sheet, as the dots do with a pointer (phone-look).
  const press = useRef<{ x: number; y: number; timer: number } | null>(null)
  const held = useRef(false)
  const letGo = () => {
    if (press.current) window.clearTimeout(press.current.timer)
    press.current = null
  }
  const hold = acts
    ? {
        onPointerDown: (e: PointerEvent) => {
          if (e.pointerType !== 'touch') return
          held.current = false
          letGo()
          press.current = {
            x: e.clientX,
            y: e.clientY,
            timer: window.setTimeout(() => {
              held.current = true
              press.current = null
              feel('tick')
              setSheet(true)
            }, 450),
          }
        },
        onPointerMove: (e: PointerEvent) => {
          const p = press.current
          if (p && Math.hypot(e.clientX - p.x, e.clientY - p.y) > 8) letGo()
        },
        onPointerUp: letGo,
        onPointerCancel: letGo,
        onContextMenu: (e: { preventDefault: () => void }) => {
          if (press.current || held.current) e.preventDefault()
        },
        onClickCapture: (e: { preventDefault: () => void; stopPropagation: () => void }) => {
          if (!held.current) return
          held.current = false
          e.preventDefault()
          e.stopPropagation()
        },
      }
    : {}
  // What is pressed inside the actions is not the card.
  const onGrab = decide?.onGrab
  const grab =
    onGrab &&
    ((e: PointerEvent<HTMLElement>) => {
      if (!(e.target as Element).closest('[role=toolbar], dialog')) onGrab(item, e)
    })
  const atRest = open
    ? 'pointer-fine:hidden'
    : acts
      ? 'pointer-fine:group-hover/card:hidden pointer-fine:group-has-focus-visible/card:hidden'
      : ''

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
      <div className={menu ? '' : 'min-h-0'}>
        <div
          {...hold}
          className={`group/card @container relative isolate rounded-card focus-within:z-raised hover:z-raised max-lg:rounded-none ${menu ? 'z-raised' : ''}`}
        >
          <Swipe
            words={words}
            className={`rounded-card max-lg:rounded-none ${decide ? 'bg-canvas max-lg:bg-surface' : ''}`}
            onLater={decide && (() => decide.onLater(item, 'someday'))}
            onSkip={decide && (() => decide.onSkip(item))}
          >
            <div
              className={`relative flex flex-col gap-1 rounded-card px-3 py-3 max-lg:rounded-none max-lg:px-4 ${
                active ? 'bg-surface shadow-2' : decide?.selected ? 'bg-selected-row' : 'hover:bg-selected-row'
              }`}
            >
              <div
                className={`flex h-5 min-w-0 items-center gap-2 text-meta text-muted ${room} ${acts ? 'pointer-coarse:lg:pe-9' : ''}`}
              >
                {item.read ? (
                  <Icon name="check" size="xs" label={words.alreadyRead} className="shrink-0 text-accent" />
                ) : (
                  <span
                    aria-hidden="true"
                    data-hue={hueOf(item.source)}
                    className="mx-0.5 size-2 shrink-0 rounded-full bg-hue-solid max-lg:hidden"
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
                  !item.url && <Icon name="mail" size="xs" label={words.newsletter} className="shrink-0" />
                )}
                <span className="truncate">{item.source}</span>
                {minutes ? (
                  <>
                    <span aria-hidden="true">·</span>
                    <span className="shrink-0 tabular-nums">
                      {(item.position ? words.minutesLeft : words.minutes)(minutes)}
                    </span>
                  </>
                ) : null}
                {!!item.kept && (
                  <Icon name="bookmark" size="xs" label={words.kept} className="shrink-0 fill-current text-accent" />
                )}
                {why && (
                  <Badge
                    reasons={reasons}
                    onAsk={() => setSheet(true)}
                    phone={fresh ? 'max-lg:hidden' : ''}
                    small={
                      open
                        ? '@max-lg:pointer-fine:sr-only'
                        : '@max-lg:pointer-fine:group-hover/card:sr-only @max-lg:pointer-fine:group-has-focus-visible/card:sr-only'
                    }
                  />
                )}
                {chips.length > 0 && (
                  <span className={`flex shrink-0 items-center gap-1 max-lg:hidden ${atRest}`}>
                    <Chip
                      hue={hueOf(chips[0])}
                      temporary={temporary.has(chips[0])}
                      title={temporary.has(chips[0]) ? words.temporaryLabel : undefined}
                    >
                      <span className="max-w-24 truncate">{chips[0]}</span>
                    </Chip>
                    {chips.length > 1 && <span title={chips.slice(1).join(', ')}>+{chips.length - 1}</span>}
                  </span>
                )}
                <span className={`ms-auto flex shrink-0 items-center gap-2 ${atRest}`}>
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
              {/* The button covers the whole card; what else can be pressed lies over it (z-raised, or later here). */}
              <button
                type="button"
                onClick={() => onOpen(item)}
                aria-current={active}
                className="cursor-pointer text-left outline-none after:absolute after:inset-0 after:rounded-card focus-visible:after:outline-2 focus-visible:after:-outline-offset-2 focus-visible:after:outline-focus"
              >
                <span
                  className={`line-clamp-2 text-body font-semibold max-lg:text-title ${item.read ? 'text-muted' : 'text-strong'}`}
                >
                  {item.title}
                </span>
                {lead && (
                  <span className="mt-1 line-clamp-2 text-meta text-muted lg:hidden" data-excerpt>
                    {lead}
                  </span>
                )}
                {!item.read && <span className="sr-only">{words.unread}</span>}
              </button>
              {acts && (
                <div
                  role="toolbar"
                  aria-label={words.decisions(item.title)}
                  className={`absolute end-1 top-1.5 items-center pointer-coarse:hidden ${
                    open ? 'flex' : 'hidden group-hover/card:flex group-has-focus-visible/card:flex'
                  }`}
                >
                  {decide && (
                    <>
                      <Act
                        label={words.readLater}
                        icon="clock"
                        expanded={menu === 'later'}
                        onClick={() => setMenu(menu === 'later' ? null : 'later')}
                      />
                      <Act
                        label={words.toCollection}
                        icon="layers"
                        expanded={menu === 'collect'}
                        onClick={() => setMenu(menu === 'collect' ? null : 'collect')}
                      />
                      <Act label={words.skip} icon="x" onClick={() => decide.onSkip(item)} />
                    </>
                  )}
                  {onCorrect && (
                    <>
                      <Act
                        label={words.moreLikeThis}
                        icon="thumbs-up"
                        pressed={item.said === true}
                        onClick={() => onCorrect(item, true)}
                      />
                      <Act
                        label={words.lessLikeThis}
                        icon="thumbs-down"
                        pressed={item.said === false}
                        onClick={() => onCorrect(item, false)}
                      />
                    </>
                  )}
                  {decide && menu && (
                    <Popover onClose={() => setMenu(null)}>
                      {menu === 'later' ? (
                        <LaterMenu
                          words={words}
                          lang={lang}
                          off={putOff(item)}
                          onPick={(until) => {
                            setMenu(null)
                            decide.onLater(item, until)
                          }}
                        />
                      ) : (
                        <CollectMenu
                          words={words}
                          collections={decide.collections.filter((c) => !item.labels.includes(c))}
                          onPick={(c) => {
                            setMenu(null)
                            decide.onCollect(item, c)
                          }}
                        />
                      )}
                    </Popover>
                  )}
                </div>
              )}
              {acts && (
                <Button
                  variant="ghost"
                  className="ui-btn--icon absolute end-0 top-0 size-11 pointer-coarse:inline-flex pointer-fine:hidden max-lg:sr-only"
                  aria-label={words.whyAndActions(item.title)}
                  aria-haspopup="dialog"
                  onClick={() => setSheet(true)}
                >
                  <Icon name="ellipsis" size="sm" />
                </Button>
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
  small,
  phone,
  onAsk,
}: {
  reasons: Reasoned
  small: string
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
        <span className={`max-w-32 truncate ${small}`}>{reasons[0].short}</span>
      </button>
      <span
        id={id}
        role="tooltip"
        className={`pointer-events-none absolute start-3 z-tooltip hidden w-[min(22rem,calc(100%-1.5rem))] rounded-card border border-default bg-pop p-3 shadow-2 group-has-focus-visible/why:block pointer-fine:group-hover/why:block ${
          up ? 'bottom-full mb-1' : 'top-full'
        }`}
      >
        <Reasons reasons={reasons} />
      </span>
    </span>
  )
}

type Reasoned = ReturnType<typeof reasonsOf>

/** One action of the bar: a menu says whether it is open, a thumb whether it is given. */
function Act({
  label,
  icon,
  pressed,
  expanded,
  onClick,
}: {
  label: string
  icon: IconName
  pressed?: boolean
  expanded?: boolean
  onClick: () => void
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className={`ui-btn--icon ${expanded ? 'bg-selected' : ''} ${pressed ? (icon === 'thumbs-up' ? 'text-accent' : 'text-strong') : ''}`}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      aria-expanded={expanded}
      onClick={onClick}
    >
      <Icon name={icon} size="sm" className={pressed ? 'fill-current' : ''} />
    </Button>
  )
}

/** The words of a feed's summary, without the markup and entities some feeds leave in it. The parsed document is inert:
 * nothing in it runs or loads. */
function plain(html: string | undefined): string {
  if (!html) return ''
  const text = /[<&]/.test(html) ? (new DOMParser().parseFromString(html, 'text/html').body.textContent ?? '') : html
  return text.replace(/\s+/g, ' ').trim()
}
