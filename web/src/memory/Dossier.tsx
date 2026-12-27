import { useState, type FormEvent, type ReactNode } from 'react'
import type { Dossier as DossierData, Mark } from '../api'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon, Problem } from '../ui'

/** What a person knows of a subject, as a well-kept file (design A, "Il dossier", chosen by the maintainer): the
 * question large on top; the AI's short answer with numbered citations when there is one, else one line that counts
 * what was kept and where; then their highlights and notes first, because they are theirs; the articles, numbered as
 * the answer cites them; and what is new about it now. On a computer the evidence sits in two columns. */
export function DossierView({
  words,
  lang,
  subject,
  dossier: d,
  answering,
  problem,
  onAsk,
  onAnswer,
  onBack,
  onMenu,
  onOpenKept,
  onOpenItem,
  onCategory,
}: {
  words: Words
  lang: string
  subject: string
  dossier?: DossierData
  answering?: boolean
  problem?: string
  onAsk: (subject: string) => void
  onAnswer: () => void
  onBack: () => void
  onMenu: () => void
  onOpenKept: (id: number) => void
  onOpenItem?: (id: number) => void
  onCategory: (path: string) => void
}) {
  const [typed, setTyped] = useState(subject)
  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (typed.trim()) onAsk(typed.trim())
  }
  const source = (keptId: number) => d?.kept.find((k) => k.id === keptId)?.source ?? ''
  const month = (iso: string) => new Date(iso).toLocaleDateString(lang, { month: 'long', year: 'numeric' })
  const empty = d && d.kept.length === 0

  const numberOf = new Map((d?.cited ?? []).map((c) => [c.id, c.n]))
  const mostly = d?.categories[0]?.path
  const quotes = d && d.quotes.length > 0
  const keptList = d && !empty && (
    <Section title={words.dossierKept} count={d.kept.length}>
      <ul className="flex flex-col">
        {d.kept.map((k) => (
          <Row
            key={k.id}
            n={numberOf.get(k.id)}
            title={k.title}
            source={k.source}
            when={new Date(k.keptAt).toLocaleDateString(lang, { month: 'short', year: 'numeric' })}
            marks={k.markCount}
            onOpen={() => onOpenKept(k.id)}
          />
        ))}
      </ul>
    </Section>
  )
  const freshList = d && d.fresh.length > 0 && (
    <Section title={words.dossierFresh}>
      <ul className="flex flex-col">
        {d.fresh.map((f) => (
          <Row
            key={f.id}
            title={f.title}
            source={f.source}
            when={new Date(f.published).toLocaleDateString(lang, { day: 'numeric', month: 'short' })}
            onOpen={onOpenItem && (() => onOpenItem(f.id))}
          />
        ))}
      </ul>
    </Section>
  )

  return (
    <div className="min-w-0 flex-1 overflow-y-auto bg-canvas lg:min-h-0">
      <div className="mx-auto flex max-w-[64rem] flex-col gap-8 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <p className="flex items-center gap-1 text-meta text-muted">
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon -ml-2 lg:hidden"
            aria-label={words.menu}
            onClick={onMenu}
          >
            <Icon name="menu" />
          </Button>
          <Button variant="ghost" size="sm" className="-ml-2" onClick={onBack}>
            <Icon name="arrow-left" size="sm" />
            {words.library.tabs.kept}
          </Button>
        </p>
        <form onSubmit={submit} role="search">
          <label className="flex items-center gap-3 rounded-card border border-default bg-surface px-4 py-4 shadow-1">
            <Icon name="library" className="shrink-0 text-accent" />
            <input
              type="search"
              enterKeyHint="search"
              value={typed}
              onChange={(e) => setTyped(e.target.value)}
              aria-label={words.askMemory}
              placeholder={words.askMemoryHint}
              maxLength={200}
              className="min-w-0 flex-1 bg-transparent font-serif text-[1.5rem] text-strong outline-none placeholder:text-faint"
            />
          </label>
        </form>
        <Problem>{problem}</Problem>
        {d && empty && <p className="text-body text-default">{words.dossierNothing(d.subject)}</p>}
        {d && !empty && (
          <div className="flex flex-col gap-4">
            {d.answer ? (
              <Answer text={d.answer} cited={d.cited ?? []} onOpenKept={onOpenKept} />
            ) : (
              <p className="text-body text-default">
                {words.dossierCount(d.subject, d.counts.kept, d.counts.quotes, d.counts.notes)}
                {d.first && d.last && words.dossierSpan(month(d.first), month(d.last))}
                {mostly && (
                  <>
                    {' '}
                    {words.dossierMostly}{' '}
                    <button
                      type="button"
                      onClick={() => onCategory(mostly)}
                      className="cursor-pointer text-accent hover:underline"
                    >
                      {mostly.replaceAll('/', ' › ')}
                    </button>
                    .
                  </>
                )}
              </p>
            )}
            {!d.answer && d.ai && (
              <div>
                <Button disabled={answering} onClick={onAnswer}>
                  <Icon name="sparkles" size="sm" />
                  {answering ? words.dossierAnswering : words.dossierAnswer}
                </Button>
              </div>
            )}
          </div>
        )}
        {d && (
          <div className="grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-[minmax(0,1fr)_22rem]">
            <div className="flex min-w-0 flex-col gap-8">
              {quotes ? (
                <Section title={words.dossierYourWords} count={d.quotes.length}>
                  <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-3 sm:grid-cols-2">
                    {d.quotes.map((q) => (
                      <QuoteCard
                        key={q.id}
                        quote={q}
                        source={source(q.keptId)}
                        lang={lang}
                        onOpen={() => onOpenKept(q.keptId)}
                      />
                    ))}
                  </div>
                </Section>
              ) : (
                keptList || freshList
              )}
            </div>
            <div className="flex min-w-0 flex-col gap-8">
              {quotes && keptList}
              {(quotes || keptList) && freshList}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

/** One row of the dossier's lists: the citation's number when the answer cites it, a title on up to two lines, and
 * where and when under it. */
function Row({
  n,
  title,
  source,
  when,
  marks = 0,
  onOpen,
}: {
  n?: number
  title: string
  source: string
  when: string
  marks?: number
  onOpen?: () => void
}) {
  return (
    <li>
      <button
        type="button"
        disabled={!onOpen}
        onClick={onOpen}
        className="flex min-h-11 w-full cursor-pointer items-start gap-3 rounded-control px-2 py-2 text-left hover:bg-hover"
      >
        <span className="flex h-5 w-4 shrink-0 items-center justify-center">
          {n ? (
            <span className="font-sans text-[0.6875rem] font-semibold text-accent tabular-nums">{n}</span>
          ) : (
            <Dot name={source} />
          )}
        </span>
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="line-clamp-2 text-body text-strong">{title}</span>
          <span className="flex min-w-0 items-center gap-1.5 text-meta text-muted">
            <span className="truncate">{source}</span>
            <span aria-hidden="true">·</span>
            <span className="shrink-0">{when}</span>
            {marks > 0 && (
              <span className="flex shrink-0 items-center gap-1">
                <span aria-hidden="true">·</span>
                <Icon name="highlighter" size="xs" />
                {marks}
              </span>
            )}
          </span>
        </span>
      </button>
    </li>
  )
}

function Dot({ name }: { name: string }) {
  return <span aria-hidden="true" data-hue={hueOf(name)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Cite({ n, title, onOpen }: { n: number; title?: string; onOpen?: () => void }) {
  return (
    <button
      type="button"
      data-tip={title}
      disabled={!onOpen}
      onClick={onOpen}
      className="ml-0.5 cursor-pointer rounded-chip bg-accent-soft px-1 align-super font-sans text-[0.6875rem] font-semibold text-accent"
    >
      {n}
    </button>
  )
}

/** The AI's answer, each [n] a citation that opens what it cites. */
function Answer({
  text,
  cited,
  onOpenKept,
}: {
  text: string
  cited: { n: number; id: number; title: string }[]
  onOpenKept: (id: number) => void
}) {
  const parts: ReactNode[] = []
  let last = 0
  for (const m of text.matchAll(/\[(\d{1,2})\]/g)) {
    parts.push(text.slice(last, m.index).trimEnd()) // the number sits on the word it cites
    const c = cited.find((x) => x.n === Number(m[1]))
    parts.push(<Cite key={m.index} n={Number(m[1])} title={c?.title} onOpen={c ? () => onOpenKept(c.id) : undefined} />)
    last = m.index + m[0].length
  }
  parts.push(text.slice(last))
  return <p className="font-serif text-[1.1875rem] leading-[1.7] whitespace-pre-line text-strong">{parts}</p>
}

function QuoteCard({
  quote: q,
  source,
  lang,
  onOpen,
}: {
  quote: Mark
  source: string
  lang: string
  onOpen: () => void
}) {
  return (
    <figure className="flex flex-col gap-2 rounded-card border border-soft bg-surface p-4">
      <span className="flex min-w-0 items-center gap-2 text-meta text-muted">
        <Dot name={source} />
        <span className="truncate">{source}</span>
        <span aria-hidden="true">·</span>
        <span className="shrink-0">
          {new Date(q.createdAt).toLocaleDateString(lang, { month: 'long', year: 'numeric' })}
        </span>
      </span>
      <blockquote className="border-l-2 border-accent pl-3 font-serif text-[1.0625rem] leading-[1.6] text-strong">
        {q.quote}
      </blockquote>
      {q.note && (
        <figcaption className="flex items-start gap-1.5 text-meta text-default">
          <Icon name="pencil" size="xs" className="mt-0.5 shrink-0" />
          {q.note}
        </figcaption>
      )}
      <button
        type="button"
        onClick={onOpen}
        className="cursor-pointer truncate text-left text-meta text-muted hover:text-accent"
      >
        {q.title}
      </button>
    </figure>
  )
}

/** A group heading as OpenTodo draws one: sentence case, medium weight, the count in a pill after the label. */
function Section({ title, count, children }: { title: string; count?: number; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="flex items-center gap-2 text-meta font-medium text-default">
        {title}
        {count !== undefined && (
          <span className="rounded-full bg-selected px-1.5 text-hint text-muted tabular-nums">{count}</span>
        )}
      </h2>
      {children}
    </section>
  )
}
