import { useEffect, useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, copyText, Icon, Markdown } from '../ui'
import { itemAddress } from './route'
import { asMarkdown, asText, useCopyLinks } from './summaryCopy'
import { LanguageSelect } from './LanguageSelect'
import { summaryChoices, type SummaryChoice } from './languages'

/** The language a summary is in, and making it in another or once more. */
export interface SummaryWriting {
  language: SummaryChoice
  busy: boolean
  onLanguage: (language: SummaryChoice) => void
  onRegenerate: () => void
}

/** The AI's summary, formatted, with a toolbar to take it elsewhere: as text or as its Markdown, and with the links the
 * person wants along. Where it can be written again, its language and the button for it. */
export function Summary({
  words,
  source,
  item,
  writing,
}: {
  words: Words
  source: string
  item: Pick<Item, 'id' | 'url'>
  writing?: SummaryWriting
}) {
  const [copied, setCopied] = useState<{ what: 'text' | 'markdown'; ok: boolean } | null>(null)
  const [withLinks, toggle] = useCopyLinks()
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(null), 2000)
    return () => clearTimeout(t)
  }, [copied])
  // A letter has no address of its own.
  const links = [
    { id: 'original', label: words.originalLink, name: words.originalArticle, url: item.url },
    { id: 'read', label: words.readLink, name: 'OpenTodo Read', url: itemAddress(item.id) },
  ] as const
  const available = links.filter((l) => l.url)
  const chosen = available.filter((l) => withLinks[l.id])
  const ways = [
    { what: 'text', label: words.copy, icon: 'copy', text: () => asText(source, chosen) },
    { what: 'markdown', label: words.copyMarkdown, icon: 'code', text: () => asMarkdown(source, chosen) },
  ] as const
  return (
    <section
      aria-label={words.summarise}
      className="mt-6 rounded-card bg-accent-soft px-4 pt-3.5 pb-2 text-body text-default"
    >
      {writing && (
        <div className="-mx-1.5 -mt-1.5 mb-1.5 flex items-center justify-between gap-2">
          <LanguageSelect
            words={words}
            choices={summaryChoices}
            className="ui-input--quiet min-w-0 max-lg:min-h-11"
            aria-label={words.summaryLanguage}
            value={writing.language}
            disabled={writing.busy}
            onChoose={writing.onLanguage}
          />
          <Button
            variant="ghost"
            size="sm"
            className="text-default max-lg:min-h-11"
            disabled={writing.busy}
            onClick={writing.onRegenerate}
          >
            <Icon name="rotate-cw" />
            {words.regenerate}
          </Button>
        </div>
      )}
      <div className="text-[calc(var(--text-body)*var(--read-scale,1))] leading-[calc(var(--text-body--line-height)*var(--read-scale,1))]">
        <Markdown source={source} />
      </div>
      <div
        role="group"
        aria-label={words.copySummary}
        className="mt-3 flex flex-wrap items-center justify-between gap-x-2 gap-y-1 border-t border-accent/30 pt-2"
      >
        <div className="-ml-2.5 flex gap-1">
          {ways.map((w) => {
            const done = copied?.what === w.what && copied.ok
            return (
              <Button
                key={w.what}
                variant="ghost"
                size="sm"
                aria-label={w.label}
                className="text-default max-lg:min-h-11"
                onClick={() => void copyText(w.text()).then((ok) => setCopied({ what: w.what, ok }))}
              >
                <Icon name={done ? 'check' : w.icon} />
                {/* Both labels hold their place, so that nothing moves when one takes the other's. */}
                <span className="grid text-left *:col-start-1 *:row-start-1">
                  <span className={done ? 'invisible' : ''}>{w.label}</span>
                  <span aria-hidden className={done ? '' : 'invisible'}>
                    {words.copied}
                  </span>
                </span>
              </Button>
            )
          })}
        </div>
        <div className="flex gap-1.5">
          {available.map((l) => (
            // The pill is smaller than what a finger can touch.
            <button
              key={l.id}
              type="button"
              aria-pressed={withLinks[l.id]}
              onClick={() => toggle(l.id)}
              className="group flex cursor-pointer items-center rounded-full outline-none focus-visible:ring-2 focus-visible:ring-focus max-lg:min-h-11"
            >
              <span className="inline-flex items-center gap-1 rounded-full border border-current/40 px-2 py-0.5 text-meta text-muted group-hover:text-strong group-aria-pressed:bg-surface group-aria-pressed:text-strong">
                <Icon name={withLinks[l.id] ? 'check' : 'plus'} size="xs" />
                {l.label}
              </span>
            </button>
          ))}
        </div>
      </div>
      <p role="status" className={copied && !copied.ok ? 'pb-1.5 text-meta text-danger' : 'sr-only'}>
        {copied && (copied.ok ? words.copied : words.copyFailed)}
      </p>
    </section>
  )
}
