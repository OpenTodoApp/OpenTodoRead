import { useState } from 'react'
import type { Edition, EditionStory, Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon } from '../ui'
import { minutesOf } from './episodes'
import { day, when } from './place'

/** The edition as "Rassegna" (the design the maintainer chose): one quiet column, the news numbered, the one most
 * sources cover first and large, each with its sources; a news opens in place to show every source's headline. It
 * ends with "Done", which marks what it showed read. */
export function EditionView({
  words,
  lang,
  edition,
  finished,
  busy,
  now,
  onOpen,
  onBack,
  onFinish,
}: {
  words: Words
  lang: string
  edition: Edition
  /** Whether the person just finished it: the page says so instead of showing an empty edition. */
  finished?: boolean
  busy?: boolean
  now?: number
  onOpen: (it: Item) => void
  onBack: () => void
  onFinish: () => void
}) {
  const { stories } = edition
  const articles = stories.reduce((n, s) => n + 1 + s.also.length, 0)
  const minutes = stories.reduce((n, s) => n + (minutesOf(s.lead) ?? 0), 0)
  const today = day(lang, now)
  const since = new Date(edition.since).toLocaleString(lang, { weekday: 'long', hour: '2-digit', minute: '2-digit' })
  return (
    <>
      <div className="sticky top-0 z-10 flex h-12 items-center bg-surface/95 px-3 backdrop-blur lg:hidden">
        <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.back} onClick={onBack}>
          <Icon name="arrow-left" />
        </Button>
      </div>
      <div className="mx-auto max-w-[40rem] px-5 pt-2 pb-16 lg:px-8 lg:pt-10">
        <header className="border-b border-default pb-5">
          <p className="text-meta text-muted first-letter:uppercase">
            {today} · {words.editionSince(since)}
          </p>
          <h1 className="mt-1 font-serif text-[2.25rem] leading-[1.1] tracking-[-0.015em] text-strong lg:text-[2.75rem]">
            {words.editionTitle}
          </h1>
          {stories.length > 0 && (
            <p className="mt-2 text-body text-muted">{words.editionSize(stories.length, articles, minutes)}</p>
          )}
        </header>
        {stories.length === 0 ? (
          <div className="flex flex-col gap-2 py-10">
            <p className="font-serif text-[1.25rem] leading-snug text-strong">
              {finished ? words.editionDone : words.editionEmpty}
            </p>
            <p className="text-body text-muted">{words.editionEmptyBody}</p>
          </div>
        ) : (
          <>
            <ol>
              {stories.map((s, i) => (
                <Entry key={s.lead.id} n={i + 1} story={s} words={words} lang={lang} now={now} onOpen={onOpen} />
              ))}
            </ol>
            <div className="flex flex-col items-center gap-3 py-10 text-center">
              <p className="font-serif text-[1.25rem] leading-snug text-strong">{words.editionEnd}</p>
              {edition.more > 0 && <p className="text-body text-muted">{words.editionLeft(edition.more)}</p>}
              <Button onClick={onFinish} disabled={busy}>
                <Icon name="check" /> {words.finished}
              </Button>
            </div>
          </>
        )}
      </div>
    </>
  )
}

function Entry({
  n,
  story,
  words,
  lang,
  now,
  onOpen,
}: {
  n: number
  story: EditionStory
  words: Words
  lang: string
  now?: number
  onOpen: (it: Item) => void
}) {
  const first = n === 1
  const [shown, setShown] = useState(first)
  const { lead, also } = story
  const excerpt = lead.summary && lead.summary !== lead.title ? lead.summary : ''
  return (
    <li className="flex gap-4 border-b border-soft py-5">
      <span aria-hidden className="w-5 shrink-0 pt-1 text-right font-serif text-[1.125rem] text-faint tabular-nums">
        {n}
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <h2>
          <button
            type="button"
            onClick={() => onOpen(lead)}
            className={`cursor-pointer text-left font-serif leading-[1.2] text-strong hover:underline ${
              first ? 'text-[1.625rem] lg:text-[1.875rem]' : 'text-[1.25rem]'
            }`}
          >
            {lead.title}
          </button>
        </h2>
        {first && excerpt && (
          <p className="line-clamp-4 font-serif text-[1.0625rem] leading-[1.55] text-default">{excerpt}</p>
        )}
        <p className="flex flex-wrap items-center gap-x-1.5 text-meta text-muted">
          {also.length > 0 && <Dots names={[lead.source, ...also.map((a) => a.source)]} />}
          <span className="text-default">{lead.source}</span>
          {also.length > 0 && (
            <button
              type="button"
              aria-expanded={shown}
              onClick={() => setShown(!shown)}
              className="cursor-pointer hover:text-strong"
            >
              {words.covered(also.length)}
            </button>
          )}
          <span aria-hidden>·</span>
          <time dateTime={lead.published}>{when(lead.published, lang, now)}</time>
          {minutesOf(lead) ? (
            <>
              <span aria-hidden>·</span>
              {words.minutes(minutesOf(lead)!)}
            </>
          ) : null}
          {lead.paid && <Icon name="lock" size="xs" label={words.paid} />}
        </p>
        {shown && also.length > 0 && (
          <ul className="flex flex-col gap-1.5 border-l-2 border-default pl-3">
            {also.map((a) => (
              <li key={a.id} className="flex flex-col">
                <button
                  type="button"
                  onClick={() => onOpen(a)}
                  className="cursor-pointer text-left font-serif text-[1rem] leading-[1.35] text-strong hover:underline"
                >
                  {a.title}
                </button>
                <span className="text-meta text-muted">
                  {a.source} · <time dateTime={a.published}>{when(a.published, lang, now)}</time>
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </li>
  )
}

/** The sources of a news as overlapping dots, each in its source's hue. */
function Dots({ names }: { names: string[] }) {
  return (
    <span aria-hidden className="flex shrink-0 -space-x-1">
      {[...new Set(names)].map((name) => (
        <span key={name} data-hue={hueOf(name)} className="size-2.5 rounded-full bg-hue-solid ring-2 ring-surface" />
      ))}
    </span>
  )
}
