import { useEffect, useState } from 'react'
import { api, type RuleBody, type RulePreview } from '../../api'
import type { Words } from '../../i18n/words'
import { shortDay } from '../../reader/place'
import { Chip, hueOf } from '../../ui'
import { around, parts, wordsIn } from './model'

/** What the rule would have taken in the last days, while it is made: how many, on which days, and the newest few with
 * the words that chose them. */
export function Trial({ words, body }: { words: Words; body: RuleBody | undefined }) {
  const seen = usePreview(body)
  const lang = document.documentElement.lang || 'en'
  const title = body ? wordsIn(body.when, 'title', 'any') : []
  const text = body ? wordsIn(body.when, 'text', 'any') : []
  const author = body ? wordsIn(body.when, 'author', 'any') : []
  const top = Math.max(1, ...(seen?.perDay ?? []))
  return (
    <section
      aria-label={words.ruleTrial}
      className="rounded-card border border-soft bg-surface p-4 max-lg:rounded-phone-card max-lg:border-0 lg:sticky lg:top-6"
    >
      {!body || !seen ? (
        <p className="text-body text-muted">{body ? '…' : words.ruleTrialEmpty}</p>
      ) : (
        <>
          <p role="status" className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-display text-strong tabular-nums">{seen.matches}</span>
            <span className="text-meta text-muted">{words.ruleOf(seen.total, seen.days)}</span>
          </p>
          {seen.perDay.some((n) => n > 0) && (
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

/** Asked a moment after the conditions stop changing; what was seen stays until the new answer comes. */
function usePreview(body: RuleBody | undefined): RulePreview | undefined {
  const [seen, setSeen] = useState<RulePreview>()
  const sig = body && JSON.stringify(body.when)
  useEffect(() => {
    if (!sig) return
    let live = true
    const t = setTimeout(() => {
      // Only what it takes counts here; an action not finished yet does not matter.
      api.previewRule({ when: JSON.parse(sig), then: [{ do: 'read' }] }).then(
        (got) => live && setSeen(got),
        () => {},
      )
    }, 250)
    return () => {
      live = false
      clearTimeout(t)
    }
  }, [sig])
  return seen
}
