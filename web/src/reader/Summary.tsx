import { useEffect, useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { isSummaryLanguage, summaryLabels, summaryOptions, type SummaryLanguage } from '../i18n/summaryLanguage'
import { Button, copyText, Icon, Markdown, Select } from '../ui'
import { itemAddress } from './route'
import { asMarkdown, asText, useCopyLinks } from './summaryCopy'

/** The AI's summary, formatted, with a toolbar to take it elsewhere: as text or as its Markdown, and with the links the
 * person wants along. */
export function Summary({
  words,
  source,
  item,
  lang = 'en',
  language,
  busy,
  onLanguage,
  onRegenerate,
}: {
  words: Words
  source: string
  item: Pick<Item, 'id' | 'url'>
  lang?: string
  language?: SummaryLanguage
  busy?: boolean
  onLanguage?: (language: SummaryLanguage) => void
  onRegenerate?: () => void
}) {
  const labels = summaryLabels(lang)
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
      {language && onLanguage && onRegenerate && (
        <div className="mb-3 flex flex-wrap items-center gap-2" aria-busy={busy}>
          <Select
            aria-label={labels.language}
            value={language}
            disabled={busy}
            onChange={(e) => {
              if (isSummaryLanguage(e.target.value)) onLanguage(e.target.value)
            }}
          >
            {summaryOptions(lang).map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </Select>
          <Button variant="ghost" size="sm" disabled={busy} onClick={onRegenerate}>
            {labels.regenerate}
          </Button>
        </div>
      )}
      <Markdown source={source} />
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
