import { useRef, useState, type FormEvent, type PointerEvent } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Chip, hueOf, Icon } from '../ui'
import { laterChoices, when } from './place'

/** What a row can decide before the article is opened (the triage the maintainer chose: A, in the list). */
export type Decide = {
  /** The row open in place, with the start of the text and the decisions. */
  peeked: boolean
  /** The person's collections, to put the article in one. */
  collections: string[]
  onPeek: (item: Item) => void
  /** Put off until an RFC 3339 time, or "someday". */
  onLater: (item: Item, until: string) => void
  onCollect: (item: Item, collection: string) => void
  onSkip: (item: Item) => void
}

/** How far a finger moves a row before letting go decides. */
const swipeAt = 80

/** One article in the list: a dot while unread, the title, then the source, the time and the start of the text. With
 * decide, a tap opens the row in place to read now, put off, collect or skip it; a finger swipes it right for later
 * and left to skip, and a pointer finds the same at the end of the row. */
export function ItemRow({
  item,
  words,
  lang,
  active,
  now,
  onOpen,
  decide,
}: {
  item: Item
  words: Words
  lang: string
  active: boolean
  now?: number
  onOpen: (item: Item) => void
  decide?: Decide
}) {
  const excerpt = item.summary && item.summary !== item.title ? item.summary : ''
  const [offset, setOffset] = useState(0)
  const start = useRef<{ x: number; y: number; id: number } | null>(null)

  function down(e: PointerEvent) {
    if (!decide || e.pointerType !== 'touch') return
    start.current = { x: e.clientX, y: e.clientY, id: e.pointerId }
  }
  function move(e: PointerEvent) {
    const s = start.current
    if (!s || s.id !== e.pointerId) return
    const dx = e.clientX - s.x
    if (offset === 0 && Math.abs(e.clientY - s.y) > Math.abs(dx)) {
      start.current = null // a scroll, not a swipe
      return
    }
    setOffset(dx)
  }
  function up() {
    if (!start.current || !decide) return
    start.current = null
    if (offset > swipeAt) decide.onLater(item, 'someday')
    else if (offset < -swipeAt) decide.onSkip(item)
    setOffset(0)
  }

  const meta = (
    <span className="line-clamp-2 text-meta text-muted">
      <span className="text-default">{item.source}</span> ·{' '}
      <time dateTime={item.published}>{when(item.published, lang, now)}</time>
      {item.minutes ? ` · ${words.minutes(item.minutes)}` : ''}
      {!decide?.peeked && excerpt && ` — ${excerpt}`}
    </span>
  )
  const marks = (item.saved || item.labels.length > 0) && (
    <span className="flex flex-wrap items-center gap-1">
      {item.saved && <Icon name="star" size="xs" label={words.unsave} className="text-accent" />}
      {item.labels.map((l) => (
        <Chip key={l} hue={hueOf(l)}>
          {l}
        </Chip>
      ))}
    </span>
  )

  if (decide?.peeked)
    return (
      <li data-id={item.id} className="my-1 flex flex-col gap-3 rounded-card bg-surface px-4 py-4 shadow-2">
        <button
          type="button"
          onClick={() => decide.onPeek(item)}
          aria-expanded="true"
          className="flex cursor-pointer flex-col gap-1.5 text-left"
        >
          {meta}
          <span className="text-[1.0625rem] leading-[1.35] font-semibold text-strong">{item.title}</span>
        </button>
        {excerpt && <p className="line-clamp-6 text-body text-default">{excerpt}</p>}
        {marks}
        <Decisions item={item} words={words} decide={decide} onOpen={onOpen} />
      </li>
    )

  const swipe = offset > 0 ? 'later' : offset < 0 ? 'skip' : null
  return (
    <li data-id={item.id} className="group relative overflow-hidden rounded-card">
      {swipe && (
        <div
          aria-hidden="true"
          className={`absolute inset-0 flex items-center gap-2 px-4 text-meta font-medium ${
            swipe === 'later' ? 'justify-start bg-accent text-on-accent' : 'justify-end bg-sunken text-default'
          }`}
        >
          <Icon name={swipe === 'later' ? 'clock' : 'x'} size="sm" />
          {swipe === 'later' ? words.readLater : words.skip}
        </div>
      )}
      <div
        className="relative flex items-center bg-canvas"
        style={offset ? { transform: `translateX(${offset}px)` } : undefined}
        onPointerDown={down}
        onPointerMove={move}
        onPointerUp={up}
        onPointerCancel={() => {
          start.current = null
          setOffset(0)
        }}
      >
        <button
          type="button"
          onClick={() => (decide ? decide.onPeek(item) : onOpen(item))}
          aria-current={active}
          aria-expanded={decide ? false : undefined}
          className={`relative flex min-w-0 flex-1 cursor-pointer touch-pan-y flex-col gap-1 rounded-card px-4 py-3 text-left ${
            active ? 'bg-surface shadow-2' : 'hover:bg-hover'
          }`}
        >
          {!item.read && (
            <span className="absolute top-[1.15rem] left-1.5 size-1.5 rounded-full bg-accent">
              <span className="sr-only">{words.unread}</span>
            </span>
          )}
          <span
            className={`line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold ${item.read ? 'text-muted' : 'text-strong'}`}
          >
            {item.title}
          </span>
          {meta}
          {marks}
        </button>
        {decide && (
          <div className="absolute end-2 top-1/2 hidden -translate-y-1/2 items-center gap-0.5 rounded-control bg-surface shadow-1 group-focus-within:flex pointer-fine:group-hover:flex">
            <Quick label={words.readNow} icon="book-open" onClick={() => onOpen(item)} />
            <Quick label={words.readLater} icon="clock" onClick={() => decide.onLater(item, 'someday')} />
            <Quick label={words.toCollection} icon="layers" onClick={() => decide.onPeek(item)} />
            <Quick label={words.skip} icon="x" onClick={() => decide.onSkip(item)} />
          </div>
        )}
      </div>
    </li>
  )
}

function Quick({
  label,
  icon,
  onClick,
}: {
  label: string
  icon: 'book-open' | 'clock' | 'layers' | 'x'
  onClick: () => void
}) {
  return (
    <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={label} title={label} onClick={onClick}>
      <Icon name={icon} />
    </Button>
  )
}

/** The four decisions; later and collect open their choices in place of the row of buttons. */
function Decisions({
  item,
  words,
  decide,
  onOpen,
}: {
  item: Item
  words: Words
  decide: Decide
  onOpen: (item: Item) => void
}) {
  const [step, setStep] = useState<'later' | 'collect' | null>(null)
  const [name, setName] = useState('')

  function collect(e: FormEvent) {
    e.preventDefault()
    const n = name.trim()
    if (n) decide.onCollect(item, n)
    setName('')
    setStep(null)
  }

  if (step === 'later')
    return (
      <div role="group" aria-label={words.readLater} className="grid grid-cols-2 gap-2">
        {laterChoices(words).map((c) => (
          <Button key={c.label} size="sm" onClick={() => decide.onLater(item, c.until)}>
            {c.label}
          </Button>
        ))}
        <Button size="sm" variant="ghost" onClick={() => setStep(null)}>
          {words.cancel}
        </Button>
      </div>
    )
  if (step === 'collect')
    return (
      <form onSubmit={collect} className="flex flex-wrap items-center gap-2" aria-label={words.toCollection}>
        {decide.collections
          .filter((c) => !item.labels.includes(c))
          .map((c) => (
            <Button key={c} size="sm" onClick={() => (decide.onCollect(item, c), setStep(null))}>
              <span aria-hidden="true" data-hue={hueOf(c)} className="size-2 rounded-full bg-hue-solid" />
              {c}
            </Button>
          ))}
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={words.newLabel}
          aria-label={words.newLabel}
          maxLength={40}
          autoFocus
          className="ui-input h-8 w-40 text-meta"
        />
        <Button size="sm" variant="ghost" onClick={() => setStep(null)}>
          {words.cancel}
        </Button>
      </form>
    )
  return (
    <div role="group" aria-label={words.decisions(item.title)} className="grid grid-cols-2 gap-2">
      <Button size="sm" variant="primary" onClick={() => onOpen(item)}>
        <Icon name="book-open" size="sm" />
        {words.readNow}
      </Button>
      <Button size="sm" onClick={() => setStep('later')}>
        <Icon name="clock" size="sm" />
        {words.readLater}
      </Button>
      <Button size="sm" onClick={() => setStep('collect')}>
        <Icon name="layers" size="sm" />
        {words.toCollection}
      </Button>
      <Button size="sm" onClick={() => decide.onSkip(item)}>
        <Icon name="x" size="sm" />
        {words.skip}
      </Button>
    </div>
  )
}
