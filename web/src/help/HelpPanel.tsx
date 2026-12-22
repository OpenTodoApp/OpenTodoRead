import { useEffect, useRef, useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon, Markdown } from '../ui'
import { useModal } from '../ui/useModal'
import { guideLink, guidePage } from './guide'
import { onWebsite, PAGES, type GuidePage } from './pages'

/** A page of the guide in a panel at the right edge, the whole screen on a phone, over what the person was doing, which
 * stays as it was. Links between pages stay in the panel. As OpenTodo's HelpPanel. */
export default function HelpPanel({
  words,
  page: first,
  onClose,
}: {
  words: Words
  page: GuidePage
  onClose: () => void
}) {
  const ref = useModal()
  const text = useRef<HTMLDivElement>(null)
  const lang = document.documentElement.lang
  // No page is the list of them all.
  const [page, setPage] = useState<GuidePage | undefined>(first)
  const shown = page && guidePage(page, lang)
  useEffect(() => {
    text.current?.scrollTo?.({ top: 0 })
  }, [page])

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      onClick={(e) => e.target === ref.current && onClose()}
      aria-label={shown ? words.helpOn(shown.title) : words.guide}
      className="m-0 ml-auto h-dvh max-h-none w-full max-w-none border-default bg-surface p-0 text-default shadow-3 backdrop:bg-scrim sm:w-[30rem] sm:border-l"
    >
      <div className="flex h-full flex-col">
        <header className="flex items-center gap-1 border-b border-soft py-2 pr-3 pl-4 max-sm:pt-[max(0.5rem,env(safe-area-inset-top))]">
          {page ? (
            <Button variant="ghost" size="sm" className="-ml-2 max-lg:min-h-11" onClick={() => setPage(undefined)}>
              <Icon name="list" size="sm" />
              {words.guide}
            </Button>
          ) : (
            <h2 className="text-h3 font-semibold text-strong">{words.guide}</h2>
          )}
          <a
            href={onWebsite(page)}
            target="_blank"
            rel="noreferrer"
            aria-label={words.guideOnWebsite}
            title={words.guideOnWebsite}
            className="ui-btn ui-btn--ghost ui-btn--sm ui-btn--icon ml-auto max-lg:min-h-11 max-lg:min-w-11"
          >
            <Icon name="external-link" />
          </a>
          <Button
            variant="ghost"
            size="sm"
            data-focus
            className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
            aria-label={words.close}
            onClick={onClose}
          >
            <Icon name="x" />
          </Button>
        </header>
        {/* Reached with the keyboard too, so that the arrows scroll it. */}
        {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex */}
        <div ref={text} tabIndex={0} className="min-h-0 flex-1 overflow-y-auto px-6 pt-6 pb-16 outline-none">
          {shown ? (
            <>
              <h2 className="mb-4 text-h1 text-strong">{shown.title}</h2>
              <div className="text-prose leading-relaxed [&_[role=heading]]:mt-4 [&_[role=heading]]:text-h3">
                <Markdown
                  source={shown.body}
                  link={(href, text) => {
                    const to = guideLink(href)
                    if (!to) return text
                    const look = 'cursor-pointer text-accent underline underline-offset-2'
                    return 'url' in to ? (
                      <a href={to.url} target="_blank" rel="noreferrer" className={look}>
                        {text}
                      </a>
                    ) : (
                      <button type="button" className={look} onClick={() => setPage(to.page)}>
                        {text}
                      </button>
                    )
                  }}
                />
              </div>
            </>
          ) : (
            <ul className="-mx-3 flex flex-col">
              {PAGES.map((p) => (
                <li key={p}>
                  <button
                    type="button"
                    onClick={() => setPage(p)}
                    className="flex min-h-11 w-full cursor-pointer items-center rounded-control px-3 text-left text-prose text-strong hover:bg-hover"
                  >
                    {guidePage(p, lang).title}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </dialog>
  )
}
