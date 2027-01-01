import type { RuleBody } from '../../api'
import type { Words } from '../../i18n/words'
import { shortDay } from '../../reader/place'
import { Button, Chip, hueOf, Icon, Notice } from '../../ui'
import { around, asks, parts, wordsIn } from './model'
import type { Preview } from './usePreview'

/** What the rule would have taken in the last days, while it is made: how many, on which days, and the newest few with
 * the words that chose them. What an article is about only the AI can say, so there it is tried on the newest few. */
export function Trial({
  words,
  body,
  preview: { seen, ask, asking, problem },
}: {
  words: Words
  body: RuleBody | undefined
  preview: Preview
}) {
  const lang = document.documentElement.lang || 'en'
  const title = body ? wordsIn(body.when, 'title', 'any') : []
  const text = body ? wordsIn(body.when, 'text', 'any') : []
  const author = body ? wordsIn(body.when, 'author', 'any') : []
  const about = !!body && asks(body.when)
  const top = Math.max(1, ...(seen?.perDay ?? []))
  // Of some, their site was not asked yet: they may be taken too.
  const unseen = !!seen?.unseen && (
    <div className="mt-3 space-y-3">
      <p className="text-meta text-muted">{words.rulePaid.waiting(seen.unseen)}</p>
      <Button className="max-lg:min-h-11" disabled={asking} onClick={ask}>
        {asking ? words.rulePaid.looking : words.ruleAsk(Math.min(seen.unseen, 10))}
      </Button>
      {problem !== undefined && <Notice tone="danger">{problem || words.offline}</Notice>}
    </div>
  )
  return (
    <section
      id="rule-trial"
      aria-label={words.ruleTrial}
      className="scroll-mt-28 rounded-card border border-soft bg-surface p-4 max-lg:rounded-phone-card max-lg:border-0 @2xl:sticky @2xl:top-20"
    >
      {!body || !seen ? (
        <p className="text-body text-muted">{body ? '…' : words.ruleTrialEmpty}</p>
      ) : about && !seen.asked ? (
        <div className="space-y-3">
          <p className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-display text-strong tabular-nums">{seen.matches}</span>
            <span className="text-meta text-muted">{words.ruleAsks(seen.matches, seen.days)}</span>
          </p>
          {seen.matches > 0 && (
            <Button className="max-lg:min-h-11" disabled={asking} onClick={ask}>
              <Icon name="sparkles" className="text-accent" />
              {asking ? words.ruleAsking : words.ruleAsk(Math.min(seen.matches, 20))}
            </Button>
          )}
          {!seen.matches && unseen}
          {!unseen && problem !== undefined && <Notice tone="danger">{problem || words.offline}</Notice>}
        </div>
      ) : (
        <>
          <p role="status" className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-display text-strong tabular-nums">{seen.matches}</span>
            <span className="text-meta text-muted">
              {seen.asked ? words.ruleAsked(seen.asked) : words.ruleOf(seen.total, seen.days)}
            </span>
          </p>
          {!seen.asked && seen.perDay.filter((n) => n > 0).length > 1 && (
            <div aria-hidden="true" className="mt-3 flex h-10 items-end gap-[3px]">
              {seen.perDay.map((n, i) => (
                <span
                  key={i}
                  className={`flex-1 rounded-[2px] transition-[height] duration-300 motion-reduce:transition-none ${n ? 'bg-accent' : 'bg-selected'}`}
                  style={{ height: n ? `${Math.max(12, (n / top) * 100)}%` : '2px' }}
                />
              ))}
            </div>
          )}
          {seen.unread > 0 && (
            <p className="mt-3 text-meta text-default">
              {about ? words.ruleAskNow(seen.unread) : words.ruleNow(seen.unread)}
            </p>
          )}
          {unseen}
          {seen.items.length > 0 && (
            <ul className="mt-3 divide-y divide-soft border-t border-soft">
              {seen.items.map((it) => {
                const from = around(it.summary ?? '', text)
                return (
                  <li key={it.id} className="py-3 last:pb-0">
                    <p className="flex min-w-0 items-center gap-2 text-hint text-muted">
                      <Chip hue={hueOf(it.source)}>{it.source}</Chip>
                      {it.published && shortDay(new Date(it.published), lang)}
                    </p>
                    <p className="mt-1 text-body text-strong">
                      <Marked parts={parts(it.title, title)} />
                    </p>
                    {it.author && author.length > 0 && (
                      <p className="mt-0.5 text-meta text-muted">
                        <Marked parts={parts(it.author, author)} />
                      </p>
                    )}
                    {from && (
                      <p className="mt-0.5 line-clamp-2 text-meta text-muted">
                        <Marked parts={from} />
                      </p>
                    )}
                  </li>
                )
              })}
            </ul>
          )}
        </>
      )}
    </section>
  )
}

function Marked({ parts }: { parts: string[] }) {
  return parts.map((p, i) =>
    i % 2 ? (
      <mark key={i} className="rounded-[3px] bg-highlight px-0.5 text-on-highlight">
        {p}
      </mark>
    ) : (
      p
    ),
  )
}
