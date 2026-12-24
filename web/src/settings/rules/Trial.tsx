import type { RuleBody, RulePreview } from '../../api'
import type { Words } from '../../i18n/words'
import { shortDay } from '../../reader/place'
import { Chip, hueOf } from '../../ui'
import { around, parts, wordsIn } from './model'

/** What the rule would have taken in the last days, while it is made: how many, on which days, and the newest few with
 * the words that chose them. */
export function Trial({
  words,
  body,
  seen,
}: {
  words: Words
  body: RuleBody | undefined
  seen: RulePreview | undefined
}) {
  const lang = document.documentElement.lang || 'en'
  const title = body ? wordsIn(body.when, 'title', 'any') : []
  const text = body ? wordsIn(body.when, 'text', 'any') : []
  const author = body ? wordsIn(body.when, 'author', 'any') : []
  const top = Math.max(1, ...(seen?.perDay ?? []))
  return (
    <section
      id="rule-trial"
      aria-label={words.ruleTrial}
      className="scroll-mt-28 rounded-card border border-soft bg-surface p-4 max-lg:rounded-phone-card max-lg:border-0 @2xl:sticky @2xl:top-20"
    >
      {!body || !seen ? (
        <p className="text-body text-muted">{body ? '…' : words.ruleTrialEmpty}</p>
      ) : (
        <>
          <p role="status" className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-display text-strong tabular-nums">{seen.matches}</span>
            <span className="text-meta text-muted">{words.ruleOf(seen.total, seen.days)}</span>
          </p>
          {seen.perDay.filter((n) => n > 0).length > 1 && (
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
          {seen.unread > 0 && <p className="mt-3 text-meta text-default">{words.ruleNow(seen.unread)}</p>}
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
