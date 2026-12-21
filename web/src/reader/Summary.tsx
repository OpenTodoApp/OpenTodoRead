import { useEffect, useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, copyText, Icon, Markdown, markdownSource, plainText } from '../ui'

/** The AI's summary, formatted, with two ways to take it elsewhere: as text or as its Markdown. */
export function Summary({ words, source }: { words: Words; source: string }) {
  const [copied, setCopied] = useState<{ what: 'text' | 'markdown'; ok: boolean } | null>(null)
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(null), 2000)
    return () => clearTimeout(t)
  }, [copied])
  const ways = [
    { what: 'text', label: words.copy, icon: 'copy', text: () => plainText(source) },
    { what: 'markdown', label: words.copyMarkdown, icon: 'code', text: () => markdownSource(source) },
  ] as const
  return (
    <section
      aria-label={words.summarise}
      className="mt-6 rounded-card bg-accent-soft px-4 pt-3.5 pb-2 text-body text-default"
    >
      <Markdown source={source} />
      <div className="mt-2 -ml-2.5 flex flex-wrap gap-1">
        {ways.map((w) => {
          const done = copied?.what === w.what && copied.ok
          return (
            <Button
              key={w.what}
              variant="ghost"
              size="sm"
              aria-label={w.label}
              className="max-lg:min-h-11"
              onClick={() => void copyText(w.text()).then((ok) => setCopied({ what: w.what, ok }))}
            >
              <Icon name={done ? 'check' : w.icon} />
              {/* Both labels hold their place, so that nothing moves when one takes the other's. */}
              <span className="grid text-left font-normal *:col-start-1 *:row-start-1">
                <span className={done ? 'invisible' : ''}>{w.label}</span>
                <span aria-hidden className={done ? '' : 'invisible'}>
                  {words.copied}
                </span>
              </span>
            </Button>
          )
        })}
      </div>
      <p role="status" className={copied && !copied.ok ? 'pb-1.5 text-meta text-danger' : 'sr-only'}>
        {copied && (copied.ok ? words.copied : words.copyFailed)}
      </p>
    </section>
  )
}
