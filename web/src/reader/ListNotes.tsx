import type { PickProposal, Source, Suggestion } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { readFilters } from './filters'
import type { Place } from './place'

/** A small card above the list that asks one thing. */
function Ask({
  text,
  yes,
  no,
  onYes,
  onNo,
}: {
  text: string
  yes: string
  no: string
  onYes: () => void
  onNo: () => void
}) {
  return (
    <div role="status" className="mx-2 mb-2 flex flex-col gap-2 rounded-card bg-surface px-4 py-3 text-meta shadow-1">
      <p className="text-default">{text}</p>
      <div className="flex gap-2">
        <Button variant="primary" size="sm" onClick={onYes}>
          {yes}
        </Button>
        <Button size="sm" onClick={onNo}>
          {no}
        </Button>
      </div>
    </div>
  )
}

/** What the corrections of the five propose, one at a time. */
export function ProposalNote({
  words,
  proposal: p,
  onAnswer,
}: {
  words: Words
  proposal: PickProposal
  onAnswer: (p: PickProposal, accept: boolean) => void
}) {
  const text =
    p.kind === 'rule'
      ? words.proposeRule(p.word ?? '', p.count)
      : p.more
        ? words.proposeMore(p.source ?? '', p.count)
        : words.proposeFewer(p.source ?? '', p.count)
  return (
    <Ask text={text} yes={words.yes} no={words.no} onYes={() => onAnswer(p, true)} onNo={() => onAnswer(p, false)} />
  )
}

/** A rule proposed from the articles skipped. */
export function SuggestionNote({
  words,
  suggestion: g,
  onAdopt,
  onDecline,
}: {
  words: Words
  suggestion: Suggestion
  onAdopt: (g: Suggestion) => void
  onDecline: (g: Suggestion) => void
}) {
  return (
    <Ask
      text={words.suggestion(g.word, g.source, g.skipped)}
      yes={words.makeRule}
      no={words.notNow}
      onYes={() => onAdopt(g)}
      onNo={() => onDecline(g)}
    />
  )
}

/** Why a source's articles may be missing, with a way to try again. */
export function SourceErrorNote({ words, source, onRefresh }: { words: Words; source: Source; onRefresh: () => void }) {
  return (
    <p className="mx-2 mb-2 rounded-card bg-danger-soft px-4 py-2 text-meta text-danger">
      {words.sourceError}: {source.error}{' '}
      <Button variant="link" onClick={onRefresh}>
        {words.refresh}
      </Button>
    </p>
  )
}

/** An empty list, and why: no sources yet, nothing found, or nothing left in the place. */
export function EmptyList({
  words,
  place,
  noSources,
  onAdd,
  onImport,
  onAll,
}: {
  words: Words
  place: Place
  noSources: boolean
  onAdd: () => void
  /** Where an OPML file is brought in. */
  onImport: () => void
  /** Shows the articles already read too, of a source or a folder with nothing unread. */
  onAll?: () => void
}) {
  const [title, body] = noSources
    ? [words.noSources, words.noSourcesBody]
    : place.watcher
      ? place.watcher.entityId || readFilters(words, place.watcher.words).words
        ? [words.watcherNothing, words.watcherNothingBody]
        : [words.viewNothing, words.viewNothingBody]
      : place.q
        ? [words.noResults, place.show === 'all' ? words.noResultsBody : words.noResultsElsewhere]
        : place.show === 'later'
          ? [words.nothingLater, words.nothingLaterBody]
          : [words.nothingUnread, words.nothingUnreadBody]
  const icon = noSources
    ? 'rss'
    : place.watcher
      ? 'eye'
      : place.q
        ? 'search'
        : place.show === 'later'
          ? 'clock'
          : 'check'
  // On a phone the empty list is centred under an icon in a circle, as OpenTodo's empty views (phone-look).
  return (
    <div className="flex flex-col items-start gap-2 px-6 py-10 max-lg:items-center max-lg:py-16 max-lg:text-center">
      <span
        aria-hidden
        className="mb-2 flex size-14 items-center justify-center rounded-full bg-surface text-muted lg:hidden"
      >
        <Icon name={icon} size="lg" />
      </span>
      <h2 className="text-h3 font-semibold text-strong">{title}</h2>
      <p className="max-w-[40ch] text-body text-muted">{body}</p>
      {noSources && (
        <div className="mt-2 flex flex-wrap gap-2 max-lg:justify-center">
          <Button variant="primary" onClick={onAdd}>
            {words.addSource}
          </Button>
          <Button onClick={onImport}>{words.importFile}</Button>
        </div>
      )}
      {!noSources && onAll && (
        <Button className="mt-2" onClick={onAll}>
          {words.showRead}
        </Button>
      )}
    </div>
  )
}

/** The list's title: the source, folder, collection, subject or watcher it shows, else the view. */
export function placeTitle(words: Words, place: Place, source?: Source): string {
  return (
    source?.name ??
    place.folder ??
    place.label ??
    place.entity?.name ??
    place.watcher?.name ??
    (place.show === 'all' ? words.everything : place.show === 'later' ? words.later : words.tabToday)
  )
}
