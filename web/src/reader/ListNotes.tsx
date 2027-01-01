import { levels } from './collections'
import type { PickProposal, Source, Suggestion, Watcher } from '../api'
import { problemOf } from '../discover/WebEngine'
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
    <div role="status" className="mx-2 mb-2 flex flex-col gap-2 rounded-card bg-sunken px-4 py-3 text-meta">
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

/** What a watcher is doing on the web: looking, or why it cannot. Nothing when all is well. */
export function WebNote({ words, watcher, onEngine }: { words: Words; watcher: Watcher; onEngine: () => void }) {
  if (!watcher.web) return null
  if (watcher.webNow)
    return (
      <p role="status" className="mb-2 flex items-center gap-2 px-5 py-2 text-meta text-muted lg:px-0">
        <Icon name="globe" size="xs" className="motion-safe:animate-pulse" /> {words.watcherWebNow}
      </p>
    )
  if (!watcher.webProblem) return null
  return (
    <p className="mx-2 mb-2 rounded-card bg-danger-soft px-4 py-2 text-meta text-danger">
      {problemOf(words, watcher.webProblem)}{' '}
      <Button variant="link" onClick={onEngine}>
        {words.find.change}
      </Button>
    </p>
  )
}

/** An empty list, and why: no sources yet, nothing found, or nothing left in the place. */
export function EmptyList({
  words,
  place,
  noSources,
  source,
  arriving = false,
  onAdd,
  onImport,
  onAll,
  onWeb,
}: {
  words: Words
  place: Place
  noSources: boolean
  /** The source whose list it is. */
  source?: Source
  /** Sources were just followed, and their articles are on their way. */
  arriving?: boolean
  onAdd: () => void
  /** Where an OPML file is brought in. */
  onImport: () => void
  /** Shows the articles already read too, of a source or a folder with nothing unread. */
  onAll?: () => void
  /** Lets the watcher look on the web too. */
  onWeb?: () => void
}) {
  const [title, body] = arriving
    ? [words.several.arriving, '']
    : noSources
      ? [words.noSources, words.noSourcesBody]
      : source?.watch && !source.articles30
        ? [words.watching.nothing, words.watching.saysNow(source.says ?? '')]
        : place.watcher
          ? place.watcher.entityId || readFilters(words, place.watcher.words).words
            ? [words.watcherNothing, words.watcherNothingBody]
            : [words.viewNothing, words.viewNothingBody]
          : place.show === 'unread'
            ? [words.nothingUnread, words.nothingUnreadBody]
            : [words.viewNothing, words.viewNothingBody]
  const icon = arriving ? 'clock' : noSources ? 'rss' : source?.watch ? 'bell' : place.watcher ? 'eye' : 'check'
  // On a phone the empty list is centred under an icon in a circle, as OpenTodo's empty views (phone-look).
  return (
    <div className="flex flex-col items-start gap-2 px-6 py-10 max-lg:items-center max-lg:py-16 max-lg:text-center">
      <span
        aria-hidden
        className="mb-2 flex size-14 items-center justify-center rounded-full bg-sunken text-muted lg:hidden"
      >
        <Icon name={icon} size="lg" />
      </span>
      <h2 className="part-title">{title}</h2>
      {body && <p className="max-w-[40ch] text-body text-muted">{body}</p>}
      {noSources && (
        <div className="mt-2 flex flex-wrap gap-2 max-lg:justify-center">
          <Button variant="primary" onClick={onAdd}>
            {words.addSource}
          </Button>
          <Button onClick={onImport}>{words.importFile}</Button>
        </div>
      )}
      {!noSources && onWeb && (
        <Button className="mt-2" onClick={onWeb}>
          <Icon name="globe" size="sm" /> {words.watcherWeb}
        </Button>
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
export function placeTitle(words: Words, place: Place, source?: Source, byDate = false): string {
  return (
    source?.name ??
    place.folder ??
    (place.label && levels(place.label)) ??
    place.entity?.name ??
    place.watcher?.name ??
    (place.show === 'all' ? words.everything : byDate ? words.unread : words.tabToday)
  )
}
