import type { Item } from '../api'
import { originalOf } from './original'
import { isTimed } from './usePlace'
import type { Words } from '../i18n/words'
import { useState } from 'react'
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
  // One a model wrote is not taken away at the first press: writing it again takes minutes, and perhaps money.
  const [asked, setAsked] = useState(0)
  const asking = asked === item.id && item.page === 'said'
  if (!originalOf(item) && !item.transcript && item.page !== 'said') return null
  const said = item.file
    ? item.content
      ? ''
      : words.fileNoText
    : work === 'reading'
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
            ? item.byService
              ? words.pageByService
              : words.pageRead
            : item.page === 'said'
              ? item.video
                ? asking
                  ? words.videoForgetAsk
                  : words.videoSaid
                : item.saidBy
                  ? asking
                    ? words.saidForgetAsk
                    : words.saidByModel(item.saidBy)
                  : words.saidRead
              : item.page === 'demo'
                ? item.transcript
                  ? words.saidDemo
                  : words.pageDemo
                : ''
  const act =
    work === 'reading' || work === 'no-more' || !onPage || item.file || (item.video && item.page !== 'said')
      ? null
      : item.page === 'read'
        ? { label: words.pageBack, run: onFeed }
        : item.page === 'said'
          ? item.saidBy || item.video
            ? { label: words.saidForget, run: asking ? onFeed : () => setAsked(item.id) }
            : { label: words.saidBack, run: onFeed }
          : {
              label: work === 'failed' ? words.pageRetry : item.transcript ? words.saidTake : words.pageTake,
              run: onPage,
            }
  // Its way to the original is in the actions above the text: here only where the text may not be all of it.
  const original = !!originalOf(item) && work !== 'reading' && item.page !== 'read' && item.page !== 'said'
  return (
    <div className="mt-8 flex flex-wrap items-center text-meta text-muted">
      <span className="flex min-h-11 items-center md:min-h-8">
        <span role="status" className="not-empty:mr-4">
          {said}
          {item.page === 'said' &&
            !work &&
            !asking &&
            !!item.content &&
            !item.video &&
            !isTimed(item) &&
            `. ${words.saidNoTimes}`}
        </span>
        {act && (
          <Button variant="link" size="sm" className="mr-4 min-h-11 shrink-0 md:min-h-8" onClick={act.run}>
            {act.label}
          </Button>
        )}
        {asking && (
          <Button variant="ghost" size="sm" className="min-h-11 shrink-0 md:min-h-8" onClick={() => setAsked(0)}>
            {words.cancel}
          </Button>
        )}
      </span>
      {original && (
        <a
          href={originalOf(item)}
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
