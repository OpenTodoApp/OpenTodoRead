import { useState, type FormEvent, type ReactNode } from 'react'
import type { Category, Echo, Kept, Route } from '../api'
import type { Words } from '../i18n/words'
import { TextLookMenu } from '../reader/TextLookMenu'
import { hueOfRoute } from '../routes/line'
import { Button, Icon } from '../ui'
import type { AskAbout } from './AskPassage'
import { Prose } from './Prose'
import { SharePage } from './SharePage'

/** Something kept, on a quiet page like an article: its place in the memory, a note on the whole, the kept text with
 * the highlights in it, and the highlights with their notes after it. */
export function KeptView({
  words,
  kept: k,
  lang,
  categories,
  onBack,
  onPlace,
  onNote,
  onForget,
  onRead,
  onMark,
  onMarkNote,
  onUnmark,
  onAsk,
  onShare,
  related = [],
  echoes = [],
  onOpenKept,
  onOpenItem,
  routes = [],
  onRoute,
  onContinue,
}: {
  words: Words
  kept: Kept
  lang: string
  categories: Category[]
  onBack: () => void
  onPlace: (category: string) => void
  onNote: (note: string) => void
  onForget: () => void
  /** Tries again to read the text of a page kept without it. */
  onRead?: () => Promise<void>
  onMark: (quote: string, at: number, note: string) => void
  onMarkNote: (id: number, note: string) => void
  onUnmark: (id: number) => void
  onAsk?: AskAbout
  /** Shares the page of its highlights and notes, gives it another address or ends it; absent on the demo. */
  onShare?: (how: 'share' | 'renew' | 'stop') => Promise<unknown>
  /** The kept things closest to this one, and the new articles that follow it up. */
  related?: Kept[]
  echoes?: Echo[]
  onOpenKept?: (id: number) => void
  onOpenItem?: (id: number) => void
  /** The routes it is in. */
  routes?: Route[]
  onRoute?: (id: number) => void
  /** Adds it to a route. */
  onContinue?: () => void
}) {
  const [placing, setPlacing] = useState(false)
  const [path, setPath] = useState(k.category)
  const [note, setNote] = useState(k.note ?? '')
  const [sure, setSure] = useState(false)
  const [reading, setReading] = useState(false)
  const [sharing, setSharing] = useState(false)

  function place(e: FormEvent) {
    e.preventDefault()
    onPlace(path)
    setPlacing(false)
  }

  return (
    <>
      <div className="sticky top-0 z-10 flex h-12 items-center gap-1 bg-surface/95 px-3 backdrop-blur">
        <Button variant="ghost" size="sm" className="ui-btn--icon lg:hidden" aria-label={words.back} onClick={onBack}>
          <Icon name="arrow-left" />
        </Button>
        {!!k.itemId && onOpenItem && (
          <Button variant="ghost" size="sm" onClick={() => onOpenItem(k.itemId!)}>
            <Icon name="book-open" size="sm" />
            {words.openArticle}
          </Button>
        )}
        <div className="ml-auto flex items-center gap-1">
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon ${k.page ? 'text-accent' : ''}`}
            aria-label={k.page ? words.outShared : words.outOf}
            onClick={() => setSharing(true)}
          >
            <Icon name="share-2" />
          </Button>
          <Button
            variant={sure ? 'danger' : 'ghost'}
            size="sm"
            className={sure ? '' : 'ui-btn--icon'}
            aria-label={words.forget}
            data-tip={words.forget}
            onClick={() => (sure ? onForget() : setSure(true))}
            onBlur={() => setSure(false)}
          >
            {sure ? words.forgetSure : <Icon name="x" />}
          </Button>
          {k.url && (
            <a
              href={k.url}
              target="_blank"
              rel="noopener noreferrer"
              aria-label={words.openOriginal}
              className="ui-btn ui-btn--ghost ui-btn--sm ui-btn--icon"
            >
              <Icon name="external-link" />
            </a>
          )}
          <TextLookMenu words={words} />
        </div>
      </div>
      <div className="mx-auto max-w-[var(--read-width,38rem)] px-5 pt-4 pb-16 lg:px-8 lg:pt-6">
        <p className="text-meta text-muted">
          {k.source}
          {k.published && (
            <>
              {' — '}
              <time dateTime={k.published}>
                {new Date(k.published).toLocaleDateString(lang, { day: 'numeric', month: 'long', year: 'numeric' })}
              </time>
            </>
          )}
          {k.author ? ` · ${k.author}` : ''}
        </p>
        <h1 className="article-title mt-4 text-strong">{k.title}</h1>
        {placing ? (
          <form className="mt-4 flex items-center gap-2" onSubmit={place}>
            <input
              autoFocus
              value={path}
              onChange={(e) => setPath(e.target.value)}
              aria-label={words.category}
              data-tip={words.categoryHint}
              placeholder={words.categoryHint}
              list="memory-categories"
              maxLength={120}
              className="ui-input min-w-0 flex-1"
            />
            <datalist id="memory-categories">
              {categories.map((c) => (
                <option key={c.path} value={c.path} />
              ))}
            </datalist>
            <Button variant="primary" size="sm" type="submit">
              {words.save}
            </Button>
          </form>
        ) : (
          <button
            type="button"
            onClick={() => setPlacing(true)}
            className="mt-4 flex cursor-pointer items-center gap-1.5 rounded-chip px-1 text-meta text-muted hover:bg-hover hover:text-strong"
          >
            <Icon name="folder" size="xs" />
            {k.category ? k.category.split('/').join(' › ') : words.unplaced}
            {k.placedBy === 'ai' && (
              <span data-tip={words.placedByAi} className="text-faint">
                <Icon name="sparkles" size="xs" />
              </span>
            )}
            {k.placedBy === 'rule' && (
              <span data-tip={words.placedByRule} className="text-faint">
                <Icon name="layers" size="xs" />
              </span>
            )}
          </button>
        )}
        {onContinue && (
          <div className="mt-1 flex flex-col items-start">
            {routes.map((q) => (
              <button
                key={q.id}
                type="button"
                onClick={() => onRoute?.(q.id)}
                className="flex min-h-7 cursor-pointer items-center gap-1.5 rounded-chip px-1 text-left text-meta text-default hover:bg-hover hover:text-strong max-lg:min-h-11"
              >
                <span
                  aria-hidden="true"
                  data-hue={hueOfRoute(q.id)}
                  className="h-1.5 w-4 shrink-0 rounded-full bg-hue-solid"
                />
                {q.title}
              </button>
            ))}
            <button
              type="button"
              onClick={onContinue}
              className="flex min-h-7 cursor-pointer items-center gap-1.5 rounded-chip px-1 text-meta text-muted hover:bg-hover hover:text-strong max-lg:min-h-11"
            >
              <Icon name="plus" size="xs" />
              {words.continueRoute}
            </button>
          </div>
        )}
        <textarea
          value={note}
          onChange={(e) => setNote(e.target.value)}
          onBlur={() => note !== (k.note ?? '') && onNote(note.trim())}
          aria-label={words.keptNote}
          placeholder={words.keptNote}
          maxLength={4000}
          rows={note ? 3 : 1}
          className="mt-4 w-full resize-none rounded-card bg-sunken px-3 py-2 text-body text-default outline-none placeholder:text-faint focus:ring-2 focus:ring-focus/30"
        />
        <div className="mt-8">
          {k.linkOnly ? (
            <div className="flex flex-wrap items-center gap-x-4 text-meta text-muted">
              <span role="status" className="flex min-h-11 items-center md:min-h-8">
                {reading ? words.keeping : k.waiting ? words.textWaiting : words.linkOnly}
              </span>
              {onRead && !reading && (
                <Button
                  variant="link"
                  size="sm"
                  className="min-h-11 md:min-h-8"
                  onClick={() => {
                    setReading(true)
                    void onRead().finally(() => setReading(false))
                  }}
                >
                  {k.waiting ? words.readNow : words.pageRetry}
                </Button>
              )}
              <a
                href={k.url}
                target="_blank"
                rel="noopener noreferrer"
                className="ui-btn ui-btn--link ui-btn--sm min-h-11 md:min-h-8"
              >
                {words.openOriginal} ↗
              </a>
            </div>
          ) : (
            <Prose
              words={words}
              html={k.content ?? ''}
              marks={k.marks}
              quotes={k.onlyHighlights}
              cite={
                k.onlyHighlights ? [k.author, k.title].filter(Boolean).join(', ') : `${k.title}, ${k.source}, ${k.url}`
              }
              from={{ title: k.title, source: k.onlyHighlights ? k.author : k.source }}
              onMark={onMark}
              onNote={onMarkNote}
              onUnmark={onUnmark}
              onAsk={onAsk}
            />
          )}
        </div>
        {k.marks.length > 0 && !k.onlyHighlights && (
          <section aria-labelledby="marks" className="mt-12">
            <h2 id="marks" className="text-hint font-semibold tracking-wide text-muted uppercase">
              {words.marks}
            </h2>
            <ul className="mt-3 flex flex-col gap-4">
              {k.marks.map((m) => (
                <li key={m.id} className="flex flex-col gap-1">
                  <button
                    type="button"
                    onClick={() =>
                      document.querySelector(`mark[data-mark="${m.id}"]`)?.scrollIntoView({ block: 'center' })
                    }
                    className="cursor-pointer border-l-2 border-accent pl-3 text-left font-serif text-[calc(1rem*var(--read-scale,1))] leading-[1.5] text-default hover:text-strong"
                  >
                    {m.quote}
                  </button>
                  {m.note && (
                    <p className="flex items-start gap-1.5 pl-3 text-meta text-muted">
                      <Icon name="pencil" size="xs" className="mt-0.5 shrink-0" />
                      {m.note}
                    </p>
                  )}
                </li>
              ))}
            </ul>
          </section>
        )}
        {echoes.length > 0 && (
          <Linked id="echoes" title={words.echoesOfKept}>
            {echoes.map((e) => (
              <LinkedRow
                key={e.item.id}
                title={e.item.title}
                meta={`${e.item.source} · ${new Date(e.item.published).toLocaleDateString(lang, { day: 'numeric', month: 'short' })}`}
                onOpen={() => onOpenItem?.(e.item.id)}
              />
            ))}
          </Linked>
        )}
        {related.length > 0 && (
          <Linked id="related" title={words.relatedKept}>
            {related.map((r) => (
              <LinkedRow
                key={r.id}
                title={r.title}
                meta={[r.source, r.category.split('/').join(' › ')].filter(Boolean).join(' · ')}
                onOpen={() => onOpenKept?.(r.id)}
              />
            ))}
          </Linked>
        )}
      </div>
      {sharing && <SharePage words={words} kept={k} onShare={onShare} onClose={() => setSharing(false)} />}
    </>
  )
}

function Linked({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section aria-labelledby={id} className="mt-12">
      <h2 id={id} className="text-hint font-semibold tracking-wide text-muted uppercase">
        {title}
      </h2>
      <ul className="mt-2 -mx-2 flex flex-col">{children}</ul>
    </section>
  )
}

function LinkedRow({ title, meta, onOpen }: { title: string; meta: string; onOpen: () => void }) {
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className="flex w-full cursor-pointer flex-col gap-0.5 rounded-control px-2 py-2 text-left hover:bg-hover"
      >
        <span className="font-serif text-[1.0625rem] leading-snug text-strong">{title}</span>
        <span className="text-meta text-muted">{meta}</span>
      </button>
    </li>
  )
}
