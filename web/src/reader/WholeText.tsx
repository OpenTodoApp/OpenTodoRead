import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button } from '../ui'

/** What is happening with an article's page: being read, or why it gave nothing. */
export type PageWork = 'reading' | 'failed' | 'no-more'

/** The end of an article's text: the way to the original, and where the text is from. A feed often cuts it: the rest is
 * read from the page, and the person can go back to the feed's. */
export function WholeText({
  words,
  item,
  work,
  onPage,
  onFeed,
}: {
  words: Words
  item: Item
  work?: PageWork
  /** Reads the article from its page; absent where that is off (the demo). */
  onPage?: () => void
  onFeed?: () => void
}) {
  if (!item.url && !item.transcript) return null
  const said =
    work === 'reading'
      ? item.transcript
        ? words.saidReading
        : words.pageReading
      : work === 'failed'
        ? item.transcript
          ? words.saidFailed
          : words.pageFailed
        : work === 'no-more'
          ? words.pageNoMore
          : item.page === 'read'
            ? words.pageRead
            : item.page === 'said'
              ? words.saidRead
              : item.page === 'demo'
                ? item.transcript
                  ? words.saidDemo
                  : words.pageDemo
                : ''
  const act =
    work === 'reading' || work === 'no-more' || !onPage
      ? null
      : item.page === 'read'
        ? { label: words.pageBack, run: onFeed }
        : item.page === 'said'
          ? { label: words.saidBack, run: onFeed }
          : {
              label: work === 'failed' ? words.pageRetry : item.transcript ? words.saidTake : words.pageTake,
              run: onPage,
            }
  // Its way to the original is in the actions above the text: here only where the text may not be all of it.
  const original = !!item.url && work !== 'reading' && item.page !== 'read' && item.page !== 'said'
  return (
    <div className="mt-8 flex flex-wrap items-center text-meta text-muted">
      <span className="flex min-h-11 items-center md:min-h-8">
        <span role="status" className="not-empty:mr-4">
          {said}
        </span>
        {act && (
          <Button variant="link" size="sm" className="mr-4 min-h-11 shrink-0 md:min-h-8" onClick={act.run}>
            {act.label}
          </Button>
        )}
      </span>
      {original && (
        <a
          href={item.url}
          target="_blank"
          rel="noopener noreferrer"
          className="ui-btn ui-btn--link ui-btn--sm min-h-11 md:min-h-8"
        >
          {words.openOriginal} ↗
        </a>
      )}
    </div>
  )
}
