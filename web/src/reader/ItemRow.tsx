import { useEffect, useRef, useState, type FormEvent, type PointerEvent, type ReactNode } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Chip, hueOf, Icon, type IconName } from '../ui'
import { laterChoices, when } from './place'

/** What a row can decide without opening the article (the triage the maintainer chose: A, in the list). */
export type Decide = {
  /** The row the keys act on: its actions show, as under the pointer. */
  selected: boolean
  /** The row is going away after a decision, to the side it went. */
  leaving?: 'left' | 'right'
  /** The person's collections, to put the article in one. */
  collections: string[]
  /** Put off until an RFC 3339 time, or "someday". */
  onLater: (item: Item, until: string) => void
  onCollect: (item: Item, collection: string) => void
  onSkip: (item: Item) => void
}

/** How far a finger moves a row before letting go decides. */
const swipeAt = 88

/** One article in the list: its source with its colour, the time and reading time, the title in larger type, two lines of
 * the text and why it is here (other sources on the same news, a rule, when it comes back). A tap opens the article.
 * With decide, a small bar at the end of the row (under the pointer, or on the row the keys are on) reads it, puts it
 * off, collects or skips it, with small menus for when and where; a finger swipes it right for later and left to skip.
 * The row keeps its height; a decided row folds away toward its side. */
export function ItemRow({
  item,
  words,
  lang,
  active,
  now,
  onOpen,
  decide,
  onCorrect,
}: {
  item: Item
  words: Words
  lang: string
  active: boolean
  now?: number
  onOpen: (item: Item) => void
  decide?: Decide
  /** For one of the five of today: the person corrects the choice, more or less like this. */
  onCorrect?: (item: Item, more: boolean) => void
}) {
  const excerpt = item.summary && item.summary !== item.title ? item.summary : ''
  const [offset, setOffset] = useState(0)
  const [dragging, setDragging] = useState(false)
  const [menu, setMenu] = useState<'later' | 'collect' | null>(null)
  const start = useRef<{ x: number; y: number; id: number } | null>(null)

  function down(e: PointerEvent) {
    if (!decide || e.pointerType !== 'touch') return
    start.current = { x: e.clientX, y: e.clientY, id: e.pointerId }
  }
  function move(e: PointerEvent) {
    const s = start.current
    if (!s || s.id !== e.pointerId) return
    const dx = e.clientX - s.x
    if (!dragging) {
      if (Math.abs(e.clientY - s.y) > Math.abs(dx)) {
        start.current = null // a scroll, not a swipe
        return
      }
      if (Math.abs(dx) < 8) return
      setDragging(true)
    }
    // Past the line it pulls harder, and a phone that can says so once.
    const past = Math.abs(dx) > swipeAt
    if (past && Math.abs(offset) <= swipeAt) navigator.vibrate?.(8)
    setOffset(past ? Math.sign(dx) * (swipeAt + (Math.abs(dx) - swipeAt) * 0.35) : dx)
  }
  function up() {
    if (!start.current || !decide) return
    start.current = null
    setDragging(false)
    if (offset > swipeAt) decide.onLater(item, 'someday')
    else if (offset < -swipeAt) decide.onSkip(item)
    setOffset(0)
  }

  const why: { icon: IconName; text: string }[] = []
  if (item.why) why.push({ icon: 'sparkles', text: item.why })
  if (item.later) {
    why.push({
      icon: 'clock',
      text:
        item.later === 'someday'
          ? words.whenTime
          : words.backAt(
              new Date(item.later).toLocaleString(lang, { weekday: 'short', hour: '2-digit', minute: '2-digit' }),
            ),
    })
  }
  if (item.covered && !item.why?.includes(String(item.covered)))
    why.push({ icon: 'newspaper', text: words.coveredBy(item.covered) })
  if (item.byRule) why.push({ icon: 'layers', text: words.byRule(item.byRule) })
  if (item.echo && !item.why?.includes(item.echo.title))
    why.push({ icon: 'library', text: words.echoOf(item.echo.title) })
  const chips = item.labels.filter((l) => l !== item.byRule)

  const swipe = offset > 0 ? 'later' : offset < 0 ? 'skip' : null
  const armed = Math.abs(offset) > swipeAt
  const leaving = decide?.leaving
  const bar = decide && (decide.selected || menu) ? 'flex' : 'hidden'
  return (
    <li
      data-id={item.id}
      className={`grid transition-[grid-template-rows,opacity,translate] duration-(--duration-emphasis) ease-calm motion-reduce:transition-none ${
        leaving
          ? `grid-rows-[0fr] opacity-0 ${leaving === 'left' ? '-translate-x-8' : 'translate-x-8'}`
          : 'grid-rows-[1fr]'
      }`}
    >
      <div className={menu ? '' : 'min-h-0'}>
        <div className="group relative my-0.5 rounded-card">
          {swipe && (
            <div
              aria-hidden="true"
              className={`absolute inset-0 flex items-center rounded-card px-5 text-meta font-medium transition-colors duration-(--duration-ui) ${
                swipe === 'later'
                  ? `justify-start ${armed ? 'bg-accent text-on-accent' : 'bg-accent-soft text-on-accent-soft'}`
                  : `justify-end ${armed ? 'bg-danger text-on-accent' : 'bg-sunken text-default'}`
              }`}
            >
              <span
                className={`flex items-center gap-2 transition-transform duration-(--duration-ui) ease-spring ${armed ? 'scale-110' : 'scale-90'}`}
              >
                <Icon name={swipe === 'later' ? 'clock' : 'x'} />
                {swipe === 'later' ? words.readLater : words.skip}
              </span>
            </div>
          )}
          <div
            className={`relative rounded-card bg-canvas ${dragging ? '' : 'transition-transform duration-(--duration-emphasis) ease-spring'}`}
            style={offset ? { transform: `translateX(${offset}px)` } : undefined}
            onPointerDown={down}
            onPointerMove={move}
            onPointerUp={up}
            onPointerCancel={() => {
              start.current = null
              setDragging(false)
              setOffset(0)
            }}
          >
            <button
              type="button"
              onClick={() => onOpen(item)}
              aria-current={active}
              className={`relative flex w-full cursor-pointer touch-pan-y gap-3 rounded-card px-3 py-4 text-left ${
                active ? 'bg-surface shadow-2' : decide?.selected ? 'bg-hover' : 'hover:bg-hover'
              }`}
            >
              <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                <span className="flex min-w-0 items-center gap-2 text-meta text-muted">
                  <span
                    aria-hidden="true"
                    data-hue={hueOf(item.source)}
                    className="size-2 shrink-0 rounded-full bg-hue-solid"
                  />
                  <span className="truncate text-default">{item.source}</span>
                  <span aria-hidden="true">·</span>
                  <time dateTime={item.published} className="shrink-0 tabular-nums">
                    {when(item.published, lang, now)}
                  </time>
                  {item.minutes ? (
                    <>
                      <span aria-hidden="true">·</span>
                      <span className="shrink-0">{words.minutes(item.minutes)}</span>
                    </>
                  ) : null}
                  {item.saved && (
                    <Icon name="star" size="xs" label={words.unsave} className="shrink-0 fill-current text-accent" />
                  )}
                  {!item.read && <span className="sr-only">{words.unread}</span>}
                </span>
                <span
                  className={`line-clamp-3 text-[1.0625rem] leading-[1.35] font-semibold ${item.read ? 'text-muted' : 'text-strong'}`}
                >
                  {item.title}
                </span>
                {excerpt && <span className="line-clamp-2 text-body text-muted">{excerpt}</span>}
                {(why.length > 0 || chips.length > 0) && (
                  <span
                    className={`flex flex-wrap items-center gap-x-3 gap-y-1 pt-0.5 text-hint text-muted ${onCorrect && item.why ? 'pe-20' : ''}`}
                  >
                    {why.map((w) => (
                      <span key={w.text} className="inline-flex items-center gap-1">
                        <Icon name={w.icon} size="xs" />
                        {w.text}
                      </span>
                    ))}
                    {chips.map((l) => (
                      <Chip key={l} hue={hueOf(l)}>
                        {l}
                      </Chip>
                    ))}
                  </span>
                )}
              </span>
            </button>
            {onCorrect && item.why && (
              <div className="absolute end-2 bottom-2 flex items-center gap-0.5">
                <Correct
                  label={words.moreLikeThis}
                  icon="thumbs-up"
                  pressed={item.said === true}
                  onClick={() => onCorrect(item, true)}
                />
                <Correct
                  label={words.lessLikeThis}
                  icon="thumbs-down"
                  pressed={item.said === false}
                  onClick={() => onCorrect(item, false)}
                />
              </div>
            )}
            {decide && (
              <div
                role="toolbar"
                aria-label={words.decisions(item.title)}
                className={`absolute end-2 top-2 ${bar} items-center gap-0.5 rounded-control border border-default bg-pop p-0.5 shadow-2 group-has-focus-visible:flex pointer-fine:group-hover:flex`}
              >
                <Quick label={words.readNow} icon="book-open" onClick={() => onOpen(item)} />
                <Quick
                  label={words.readLater}
                  icon="clock"
                  pressed={menu === 'later'}
                  onClick={() => setMenu(menu === 'later' ? null : 'later')}
                />
                <Quick
                  label={words.toCollection}
                  icon="layers"
                  pressed={menu === 'collect'}
                  onClick={() => setMenu(menu === 'collect' ? null : 'collect')}
                />
                <Quick label={words.skip} icon="x" onClick={() => decide.onSkip(item)} />
                {menu && (
                  <Popover onClose={() => setMenu(null)}>
                    {menu === 'later' ? (
                      <LaterMenu
                        words={words}
                        lang={lang}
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
          </div>
        </div>
      </div>
    </li>
  )
}

/** The source as a coloured initial; a dot while the article is unread. */
/** A correction of a choice: a small toggle that says whether it is on. */
function Correct({
  label,
  icon,
  pressed,
  onClick,
}: {
  label: string
  icon: IconName
  pressed: boolean
  onClick: () => void
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className={`ui-btn--icon ${pressed ? 'bg-selected text-strong' : 'text-muted'}`}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      onClick={onClick}
    >
      <Icon name={icon} size="sm" />
    </Button>
  )
}

function Quick({
  label,
  icon,
  pressed,
  onClick,
}: {
  label: string
  icon: IconName
  pressed?: boolean
  onClick: () => void
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className={`ui-btn--icon ${pressed ? 'bg-selected' : ''}`}
      aria-label={label}
      title={label}
      aria-expanded={pressed === undefined ? undefined : pressed}
      onClick={onClick}
    >
      <Icon name={icon} />
    </Button>
  )
}

/** A small menu under the bar; a click outside or Escape closes it. */
function Popover({ children, onClose }: { children: ReactNode; onClose: () => void }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    function away(e: MouseEvent) {
      if (!ref.current?.parentElement?.contains(e.target as Node)) onClose()
    }
    function esc(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        onClose()
      }
    }
    document.addEventListener('mousedown', away)
    document.addEventListener('keydown', esc, true)
    return () => {
      document.removeEventListener('mousedown', away)
      document.removeEventListener('keydown', esc, true)
    }
  }, [onClose])
  return (
    <div
      ref={ref}
      className="absolute end-0 top-full z-overlay mt-1 w-56 rounded-card border border-default bg-pop p-1 shadow-2"
    >
      {children}
    </div>
  )
}

function MenuItem({ children, hint, onClick }: { children: ReactNode; hint?: string; onClick: () => void }) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={onClick}
      className="flex w-full cursor-pointer items-center gap-2 rounded-control px-2.5 py-1.5 text-left text-meta text-default hover:bg-hover focus-visible:bg-hover"
    >
      <span className="flex-1 truncate">{children}</span>
      {hint && <span className="shrink-0 text-hint text-muted tabular-nums">{hint}</span>}
    </button>
  )
}

function LaterMenu({ words, lang, onPick }: { words: Words; lang: string; onPick: (until: string) => void }) {
  return (
    <div role="menu" aria-label={words.readLater}>
      {laterChoices(words, lang).map((c) => (
        <MenuItem key={c.label} hint={c.hint} onClick={() => onPick(c.until)}>
          {c.label}
        </MenuItem>
      ))}
    </div>
  )
}

function CollectMenu({
  words,
  collections,
  onPick,
}: {
  words: Words
  collections: string[]
  onPick: (c: string) => void
}) {
  const [name, setName] = useState('')
  function add(e: FormEvent) {
    e.preventDefault()
    if (name.trim()) onPick(name.trim())
  }
  return (
    <div role="menu" aria-label={words.toCollection}>
      {collections.map((c) => (
        <MenuItem key={c} onClick={() => onPick(c)}>
          <span className="inline-flex items-center gap-2">
            <span aria-hidden="true" data-hue={hueOf(c)} className="size-2 rounded-full bg-hue-solid" />
            {c}
          </span>
        </MenuItem>
      ))}
      <form onSubmit={add} className={collections.length ? 'mt-1 border-t border-soft pt-1' : ''}>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={`+ ${words.newLabel}`}
          aria-label={words.newLabel}
          maxLength={40}
          autoFocus
          className="w-full rounded-control bg-transparent px-2.5 py-1.5 text-meta outline-none placeholder:text-faint focus:bg-sunken"
        />
      </form>
    </div>
  )
}
