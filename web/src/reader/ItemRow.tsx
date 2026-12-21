import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Chip, hueOf, Icon, type IconName } from '../ui'
import { laterChoices, when } from './place'
import { Swipe } from './Swipe'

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

/** One article in the list: its source with its colour, the time and reading time, the title in larger type, two lines of
 * the text and why it is here (other sources on the same news, a rule, when it comes back). A tap opens the article.
 * The thumbs are always at the end of the row; with decide, under the pointer or on the row the keys are on, they grow
 * into a small bar that reads it, puts it off, collects or skips it, with small menus for when and where; a finger swipes it right for later and left to skip.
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
  /** The person's thumb on it: more or less like this. */
  onCorrect?: (item: Item, more: boolean) => void
}) {
  const excerpt = item.summary && item.summary !== item.title ? item.summary : ''
  const [menu, setMenu] = useState<'later' | 'collect' | null>(null)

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
  const temporary = new Set(item.aiLabels?.filter((l) => l.temporary).map((l) => l.label))

  const leaving = decide?.leaving
  const open = !!decide && (decide.selected || !!menu)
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
          <Swipe
            words={words}
            className="rounded-card bg-canvas"
            onLater={decide && (() => decide.onLater(item, 'someday'))}
            onSkip={decide && (() => decide.onSkip(item))}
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
                <span
                  className={`flex min-w-0 items-center gap-2 text-meta text-muted ${onCorrect ? 'pe-18 pointer-coarse:pe-20' : ''}`}
                >
                  <span
                    aria-hidden="true"
                    data-hue={hueOf(item.source)}
                    className="size-2 shrink-0 rounded-full bg-hue-solid"
                  />
                  {!item.url && <Icon name="mail" size="xs" label={words.newsletter} className="text-muted" />}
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
                  <span className={`flex flex-wrap items-center gap-x-3 gap-y-1 pt-0.5 text-hint text-muted`}>
                    {why.map((w) => (
                      <span key={w.text} className="inline-flex items-center gap-1">
                        <Icon name={w.icon} size="xs" />
                        {w.text}
                      </span>
                    ))}
                    {chips.map((l) => (
                      <Chip
                        key={l}
                        hue={hueOf(l)}
                        temporary={temporary.has(l)}
                        title={temporary.has(l) ? words.temporaryLabel : undefined}
                      >
                        {l}
                      </Chip>
                    ))}
                  </span>
                )}
              </span>
            </button>
            {(decide || onCorrect) && (
              <div
                role="toolbar"
                aria-label={words.decisions(item.title)}
                className={`absolute end-2 top-1.5 items-center gap-0.5 rounded-control pointer-coarse:gap-3 border p-0.5 group-has-focus-visible:flex group-has-focus-visible:border-default group-has-focus-visible:bg-pop group-has-focus-visible:shadow-2 pointer-fine:group-hover:flex pointer-fine:group-hover:border-default pointer-fine:group-hover:bg-pop pointer-fine:group-hover:shadow-2 ${
                  open ? 'flex border-default bg-pop shadow-2' : `${onCorrect ? 'flex' : 'hidden'} border-transparent`
                }`}
              >
                {decide && (
                  <div
                    className={`${open ? 'flex' : 'hidden'} items-center gap-0.5 group-has-focus-visible:flex pointer-fine:group-hover:flex`}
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
                  </div>
                )}
                {onCorrect && (
                  <>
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
                  </>
                )}
                {decide && menu && (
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
          </Swipe>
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
      className={`ui-btn--icon bg-transparent hover:bg-hover ${!pressed ? 'text-muted' : icon === 'thumbs-up' ? 'text-accent' : 'text-strong'}`}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      onClick={onClick}
    >
      <Icon name={icon} size="sm" className={pressed ? 'fill-current' : ''} />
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
