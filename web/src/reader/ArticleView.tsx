import { useEffect, useRef, useState, type FormEvent, type PointerEvent, type ReactNode } from 'react'
import type { Entity, Item, Kept, Mark, OTDItem } from '../api'
import type { Words } from '../i18n/words'
import { Prose } from '../memory/Prose'
import { Button, Chip, hueOf, Icon, Problem, type IconName } from '../ui'

/** One article on a quiet page: a few icon actions, the title large, then the text in a serif. Similar articles and
 * the summary come from the container, which fetches them. */
export function ArticleView({
  words,
  item,
  lang,
  labels,
  ai,
  summary,
  summing,
  failed,
  similar,
  onSummarise,
  onAbout,
  onOpen,
  onBack,
  onPatch,
  onCorrect,
  onLabel,
  onRemoveAILabels,
  marks,
  onKeep,
  onMark,
  onMarkNote,
  onUnmark,
  otd,
  onOpenTodo,
  known = [],
  onOpenKept,
  onLater,
  onNext,
  columns,
}: {
  words: Words
  item: Item
  lang: string
  labels: string[]
  ai: boolean
  summary?: string
  summing?: boolean
  failed?: string
  similar: Item[]
  onSummarise: () => void
  onAbout: (e: Entity) => void
  onOpen: (it: Item) => void
  onBack: () => void
  onPatch: (id: number, s: Partial<Pick<Item, 'read' | 'saved'>>) => void
  /** The person's thumb: more like this, or less; the same one again takes it back. */
  onCorrect?: (more: boolean) => void
  onLabel: (id: number, label: string, on: boolean) => void
  /** Takes the article out of every collection the AI put it in. */
  onRemoveAILabels: (id: number) => void
  /** The person's highlights, when the article is kept. */
  marks?: Mark[]
  /** Keeps the article, or opens it in the memory when kept. */
  onKeep: () => void
  /** Highlights words, keeping the article first if needed. */
  onMark: (quote: string, at: number, note: string) => void
  onMarkNote: (id: number, note: string) => void
  onUnmark: (id: number) => void
  /** Whether the article is in the person's OpenTodo, when they linked one. */
  otd?: OTDItem
  /** Sends the article to OpenTodo now. */
  onOpenTodo?: () => void
  /** What the person already kept close to this article, each with its highlights («Lo sai già»). */
  known?: Kept[]
  onOpenKept?: (id: number) => void
  /** Puts the article off for later and goes back. */
  onLater?: () => void
  /** Opens the next article to read (of the five first); absent when there is none. */
  onNext?: () => void
  /** On a computer: whether the article is alone, without the list beside it, and changing it. */
  columns?: { one: boolean; onToggle: () => void }
}) {
  const [label, setLabel] = useState('')
  const read = useReadSoFar(item.id)
  const [how, setHow] = useState(false)
  useEffect(() => {
    if (!how) return
    const t = setTimeout(() => setHow(false), 3500)
    return () => clearTimeout(t)
  }, [how])
  const edge = useEdgeBack(onBack)
  function addLabel(e: FormEvent) {
    e.preventDefault()
    const l = label.trim()
    if (l) onLabel(item.id, l, true)
    setLabel('')
  }
  const audio = item.enclosureUrl && item.enclosureType?.startsWith('audio/')
  const date = new Date(item.published).toLocaleDateString(lang, { day: 'numeric', month: 'long', year: 'numeric' })
  return (
    <div {...edge} className="touch-pan-y touch-pinch-zoom max-lg:min-h-dvh">
      <div className="sticky top-0 z-10 flex h-12 items-center gap-1 bg-surface/95 px-3 backdrop-blur max-lg:box-content max-lg:pt-[env(safe-area-inset-top)]">
        <div
          role="progressbar"
          aria-label={words.readSoFar(read)}
          aria-valuenow={read}
          aria-valuemin={0}
          aria-valuemax={100}
          className="absolute inset-x-0 bottom-0 h-0.5"
        >
          <div
            className="h-full bg-accent transition-[width] duration-(--duration-ui) ease-calm motion-reduce:transition-none"
            style={{ width: `${read}%` }}
          />
        </div>
        <Tool label={words.back} className={columns?.one ? '' : 'lg:hidden'} onClick={onBack}>
          <Icon name="arrow-left" />
        </Tool>
        {columns && (
          <Tool
            label={columns.one ? words.showList : words.hideList}
            shortcut="]"
            className="max-lg:hidden"
            onClick={columns.onToggle}
          >
            <Icon name={columns.one ? 'panel-left-open' : 'panel-left-close'} />
          </Tool>
        )}
        <div className="ml-auto flex items-center gap-1">
          {ai && (
            <Tool label={words.summarise} pressed={summary !== undefined} disabled={summing} onClick={onSummarise}>
              <Icon name="sparkles" />
            </Tool>
          )}
          {otd?.linked &&
            (otd.sent && otd.task ? (
              <a
                href={otd.task}
                target="_blank"
                rel="noopener noreferrer"
                aria-label={words.otdSent}
                title={words.otdSent}
                className="ui-btn ui-btn--ghost ui-btn--sm ui-btn--icon text-accent"
              >
                <Icon name="list-checks" />
              </a>
            ) : (
              <Tool label={words.otdSend} onClick={() => onOpenTodo?.()}>
                <Icon name="list-checks" />
              </Tool>
            ))}
          {onCorrect && (
            <div className="me-2 flex items-center gap-1 pointer-coarse:gap-3">
              <Tool label={words.moreLikeThis} pressed={item.said === true} onClick={() => onCorrect(true)}>
                <Icon name="thumbs-up" className={item.said === true ? 'fill-current text-accent' : ''} />
              </Tool>
              <Tool label={words.lessLikeThis} pressed={item.said === false} onClick={() => onCorrect(false)}>
                <Icon name="thumbs-down" className={item.said === false ? 'fill-current text-strong' : ''} />
              </Tool>
            </div>
          )}
          <Tool
            label={item.read ? words.markUnread : words.markRead}
            onClick={() => onPatch(item.id, { read: !item.read })}
          >
            <Icon name={item.read ? 'circle' : 'check'} />
          </Tool>
          <Tool
            label={item.kept ? words.kept : words.keep}
            pressed={!!item.kept}
            className="max-lg:hidden"
            onClick={onKeep}
          >
            <Icon name="bookmark" className={item.kept ? 'fill-current text-accent' : ''} />
          </Tool>
          <Tool
            label={item.saved ? words.unsave : words.save}
            pressed={item.saved}
            onClick={() => onPatch(item.id, { saved: !item.saved })}
          >
            <Icon name="star" className={item.saved ? 'fill-current text-accent' : ''} />
          </Tool>
          {item.url && (
            <a
              href={item.url}
              target="_blank"
              rel="noopener noreferrer"
              aria-label={words.openOriginal}
              title={words.openOriginal}
              className="ui-btn ui-btn--ghost ui-btn--sm ui-btn--icon"
            >
              <Icon name="external-link" />
            </a>
          )}
        </div>
      </div>
      <div className="mx-auto max-w-[38rem] px-5 pt-4 pb-16 max-lg:pb-[calc(8rem+env(safe-area-inset-bottom))] lg:px-8 lg:pt-6">
        <p className="flex items-center gap-1.5 text-meta text-muted">
          {!item.url && <Icon name="mail" size="xs" label={words.newsletter} />}
          <span>
            {item.source} — <time dateTime={item.published}>{date}</time>
            {item.author ? ` · ${item.author}` : ''}
          </span>
        </p>
        <h1 className="mt-4 font-serif text-[1.875rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.375rem] lg:leading-[1.1]">
          {item.title}
        </h1>
        {otd?.sent && otd.task && (
          <a
            href={otd.task}
            target="_blank"
            rel="noopener noreferrer"
            className="mt-4 inline-flex items-center gap-2 rounded-full bg-accent-soft px-3 py-1 text-meta text-accent"
          >
            <Icon name={otd.closed ? 'check' : 'list-checks'} size="xs" />
            {otd.closed ? words.otdDone : otd.digest ? words.otdInDigest : words.otdIn(otd.project ?? '')}
            <Icon name="external-link" size="xs" />
          </a>
        )}
        <div className="mt-4 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-meta text-muted">
          {item.entities && item.entities.length > 0 && (
            <ul aria-label={words.about} className="contents">
              {item.entities.map((e) => (
                <li key={e.id}>
                  <button
                    type="button"
                    title={words[e.kind]}
                    onClick={() => onAbout(e)}
                    className="cursor-pointer rounded-chip px-1 hover:bg-hover hover:text-strong"
                  >
                    {e.kind === 'topic' ? `#${e.name}` : e.name}
                  </button>
                </li>
              ))}
            </ul>
          )}
          {item.minutes ? <span>{words.minutes(item.minutes)}</span> : null}
          <form className="contents" onSubmit={addLabel}>
            {item.labels.length > 0 && <span className="basis-full" />}
            {item.labels.map((l) => {
              const ai = item.aiLabels?.find((a) => a.label === l)
              const by = ai && (ai.temporary ? words.temporaryLabel : words.labelByAI)
              return (
                <button
                  key={l}
                  type="button"
                  aria-label={by ? `${words.removeLabel(l)} (${by})` : words.removeLabel(l)}
                  onClick={() => onLabel(item.id, l, false)}
                  className="inline-flex cursor-pointer max-lg:py-1.5"
                >
                  <Chip hue={hueOf(l)} temporary={ai?.temporary} title={by}>
                    {ai && <Icon name="sparkles" size="xs" />}
                    {l} <span aria-hidden>×</span>
                  </Chip>
                </button>
              )
            })}
            <input
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              placeholder={`+ ${words.addLabel}`}
              aria-label={words.newLabel}
              list="labels"
              maxLength={40}
              className="w-24 rounded-chip bg-transparent px-1 py-0.5 text-meta outline-none placeholder:text-faint focus:bg-sunken"
            />
            <datalist id="labels">
              {labels.map((l) => (
                <option key={l} value={l} />
              ))}
            </datalist>
            {!!item.aiLabels?.length && (
              <button
                type="button"
                onClick={() => onRemoveAILabels(item.id)}
                className="cursor-pointer rounded-chip px-1 text-meta text-muted max-lg:py-1.5 hover:bg-hover hover:text-strong"
              >
                {words.removeAILabels}
              </button>
            )}
          </form>
        </div>
        <Problem>{failed}</Problem>
        {known.length > 0 && <Known words={words} lang={lang} known={known} onOpen={onOpenKept} />}
        {summary !== undefined && (
          <section
            aria-label={words.summarise}
            className="mt-6 rounded-card bg-accent-soft px-4 py-3 text-body whitespace-pre-line text-default"
          >
            {summary}
          </section>
        )}
        {audio && (
          <audio controls preload="none" className="mt-8 w-full" src={item.enclosureUrl}>
            {words.listen}
          </audio>
        )}
        <div className="mt-10">
          <Prose
            words={words}
            html={item.content ?? `<p>${item.summary}</p>`}
            marks={marks}
            cite={`${item.title}, ${item.source}, ${item.url}`}
            onMark={onMark}
            onNote={onMarkNote}
            onUnmark={onUnmark}
          />
        </div>
        {item.url && (
          <p className="mt-10 text-meta">
            <a href={item.url} target="_blank" rel="noopener noreferrer" className="text-accent underline">
              {words.openOriginal} ↗
            </a>
          </p>
        )}
        {similar.length > 0 && (
          <section aria-labelledby="similar" className="mt-12">
            <h2 id="similar" className="text-hint font-semibold tracking-wide text-muted uppercase">
              {words.similar}
            </h2>
            <ul className="mt-2 flex flex-col">
              {similar.map((it) => (
                <li key={it.id} className="border-t border-soft first:border-t-0">
                  <button
                    type="button"
                    onClick={() => onOpen(it)}
                    className="-mx-2 flex w-[calc(100%+1rem)] cursor-pointer flex-col gap-0.5 rounded-control px-2 py-3 text-left hover:bg-hover"
                  >
                    <span
                      className={`font-serif text-[1.125rem] leading-snug ${it.read ? 'text-muted' : 'text-strong'}`}
                    >
                      {it.title}
                    </span>
                    <span className="text-meta text-muted">{it.source}</span>
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
      <PhoneActions
        words={words}
        kept={!!item.kept}
        how={how}
        onKeep={onKeep}
        onHighlight={() => setHow(true)}
        onLater={onLater}
        onNext={onNext}
      />
    </div>
  )
}

/** On a phone the article's actions sit under the thumb, with their words (proposal A, "Come OpenTodo"): Keep,
 * Highlight (which says how: select a sentence), Later and Next. */
function PhoneActions({
  words,
  kept,
  how,
  onKeep,
  onHighlight,
  onLater,
  onNext,
}: {
  words: Words
  kept: boolean
  how: boolean
  onKeep: () => void
  onHighlight: () => void
  onLater?: () => void
  onNext?: () => void
}) {
  const actions: { label: string; icon: IconName; on?: boolean; run?: () => void }[] = [
    { label: kept ? words.kept : words.keep, icon: 'bookmark', on: kept, run: onKeep },
    { label: words.highlight, icon: 'highlighter', run: onHighlight },
    { label: words.readLater, icon: 'clock', run: onLater },
    { label: words.nextArticle, icon: 'arrow-right', run: onNext },
  ]
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-bar lg:hidden">
      <div
        aria-hidden="true"
        className="absolute inset-x-0 bottom-0 h-[calc(7rem+env(safe-area-inset-bottom))] bg-linear-to-t from-surface via-surface/80 to-transparent"
      />
      <div className="relative mx-auto flex max-w-[30rem] flex-col items-center gap-2 px-4 pb-[calc(1rem+env(safe-area-inset-bottom))]">
        {how && (
          <p role="status" className="rounded-full bg-pop px-3 py-1.5 text-hint text-default shadow-2">
            {words.highlightHow}
          </p>
        )}
        <div
          role="toolbar"
          aria-label={words.articleActions}
          className="pointer-events-auto flex w-full items-center rounded-full border border-soft bg-pop p-1 shadow-3"
        >
          {actions.map((a) => (
            <button
              key={a.icon}
              type="button"
              aria-pressed={a.on === undefined ? undefined : a.on}
              disabled={!a.run}
              onClick={a.run}
              className={`flex h-12 min-w-0 flex-1 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-full text-hint select-none [-webkit-tap-highlight-color:transparent] disabled:cursor-default disabled:opacity-40 ${
                a.on ? 'bg-accent-soft text-accent' : 'text-muted'
              }`}
            >
              <Icon name={a.icon} size="md" className={a.on ? 'fill-current' : ''} />
              <span className="max-w-full truncate">{a.label}</span>
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}

/** How much of the article has gone by, 0 to 100: the page scrolls on a phone, the article's own pane on a computer. */
function useReadSoFar(id: number): number {
  const [read, setRead] = useState(0)
  useEffect(() => {
    // A new article starts at its top.
    // oxlint-disable-next-line react/set-state-in-effect
    setRead(0)
    const on = (e: Event) => {
      const el = e.target instanceof HTMLElement ? e.target : document.scrollingElement
      if (!el || (e.target instanceof HTMLElement && !el.matches('article'))) return
      const room = el.scrollHeight - el.clientHeight
      setRead(room > 0 ? Math.min(100, Math.round((el.scrollTop / room) * 100)) : 0)
    }
    document.addEventListener('scroll', on, { capture: true, passive: true })
    return () => document.removeEventListener('scroll', on, { capture: true })
  }, [id])
  return read
}

/** A swipe from the left edge goes back, as a phone's own back gesture does: from the first 24 px, mostly sideways,
 * further than 80 px. */
function useEdgeBack(onBack: () => void) {
  const start = useRef<{ x: number; y: number; id: number } | null>(null)
  return {
    onPointerDown: (e: PointerEvent) => {
      start.current =
        e.pointerType === 'touch' && e.clientX < 24 ? { x: e.clientX, y: e.clientY, id: e.pointerId } : null
    },
    onPointerUp: (e: PointerEvent) => {
      const s = start.current
      start.current = null
      if (!s || s.id !== e.pointerId) return
      const dx = e.clientX - s.x
      if (dx > 80 && Math.abs(e.clientY - s.y) < dx / 2) {
        navigator.vibrate?.(8)
        onBack()
      }
    },
    onPointerCancel: () => {
      start.current = null
    },
  }
}

function Tool({
  label,
  pressed,
  disabled,
  className = '',
  shortcut,
  onClick,
  children,
}: {
  label: string
  /** The key that does the same, shown after the name. */
  shortcut?: string
  pressed?: boolean
  disabled?: boolean
  className?: string
  onClick: () => void
  children: ReactNode
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className={`ui-btn--icon ${className}`}
      aria-label={label}
      title={shortcut ? `${label} ${shortcut}` : label}
      aria-keyshortcuts={shortcut}
      aria-pressed={pressed}
      disabled={disabled}
      onClick={onClick}
    >
      {children}
    </Button>
  )
}

/** «Lo sai già»: the memory speaks up under the article's facts, before reading starts. The closest kept thing's first
 * highlight and note, then every close kept article, each opening in the memory. */
function Known({
  words,
  lang,
  known,
  onOpen,
}: {
  words: Words
  lang: string
  known: Kept[]
  onOpen?: (id: number) => void
}) {
  const first = known[0]
  const mark = first.marks.find((m) => m.note) ?? first.marks[0]
  const last = known.reduce((a, k) => (k.keptAt > a ? k.keptAt : a), first.keptAt)
  return (
    <aside className="mt-6 flex flex-col gap-3 rounded-card bg-sunken p-4">
      <p className="flex items-center gap-2 text-meta font-medium text-default">
        <Icon name="library" size="xs" className="text-muted" />
        {words.knownAlready(known.length, new Date(last).toLocaleDateString(lang, { month: 'long', year: 'numeric' }))}
      </p>
      {mark ? (
        <>
          <blockquote className="border-l-2 border-accent pl-3 font-serif text-[1.0625rem] leading-[1.6] text-strong">
            {mark.quote}
          </blockquote>
          {mark.note && (
            <p className="flex items-start gap-1.5 text-meta text-muted">
              <Icon name="pencil" size="xs" className="mt-0.5 shrink-0" />
              {mark.note}
            </p>
          )}
        </>
      ) : (
        first.note && <p className="text-meta text-muted">{first.note}</p>
      )}
      {onOpen && (
        <ul aria-label={words.knownOpen} className="flex flex-col">
          {known.map((k) => (
            <li key={k.id}>
              <button
                type="button"
                onClick={() => onOpen(k.id)}
                className="flex min-h-9 w-full cursor-pointer items-center gap-2 rounded-control text-left text-meta text-default hover:bg-hover hover:text-strong"
              >
                <span className="min-w-0 flex-1 truncate">{k.title}</span>
                <span className="shrink-0 text-faint">{k.source}</span>
                <Icon name="arrow-right" size="xs" className="shrink-0 text-muted" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </aside>
  )
}
