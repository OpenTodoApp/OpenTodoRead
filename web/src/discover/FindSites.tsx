import { useState } from 'react'
import type { FoundSite, Source } from '../api'
import type { Words } from '../i18n/words'
import { SourceAvatar, siteOf } from '../sources/parts'
import { inHand } from '../sources/inHand'
import { Button, Icon, Problem } from '../ui'
import type { Discover, Proposed } from './useDiscover'
import { problemOf } from './WebEngine'

/** The one line Explore opens with: a subject, and the web is searched for sites that write about it. */
export function FindField({
  words,
  about,
  busy,
  onSearch,
  onClose,
}: {
  words: Words
  about: string
  busy: boolean
  onSearch: (about: string) => void
  /** Puts what was found away. */
  onClose: () => void
}) {
  const [written, setWritten] = useState(about)
  const [was, setWas] = useState(about)
  if (was !== about) {
    // The search was closed, or came from elsewhere: the field follows it.
    setWas(about)
    setWritten(about)
  }
  const subject = written.trim()
  return (
    <form
      role="search"
      className="mt-5 flex items-center gap-2"
      onSubmit={(e) => {
        e.preventDefault()
        if (subject) onSearch(subject)
      }}
    >
      <label className="search-box min-w-0 flex-1">
        <Icon name="search" size="sm" />
        <input
          type="search"
          aria-label={words.find.field}
          placeholder={words.find.example}
          value={written}
          onChange={(e) => setWritten(e.target.value)}
          onPaste={(e) => {
            // A line has no place for a list: it is looked at as it is.
            const text = e.clipboardData.getData('text')
            if (!inHand(text).many) return
            e.preventDefault()
            onSearch(text)
          }}
          maxLength={200}
          enterKeyHint="search"
          className="truncate [&::-webkit-search-cancel-button]:hidden"
        />
        {about && (
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon -my-2 -me-2 shrink-0 max-lg:-me-3 max-lg:size-11"
            aria-label={words.close}
            onClick={onClose}
          >
            <Icon name="x" />
          </Button>
        )}
      </label>
      {/* Only once there is something to look for: the field is then like every other one. */}
      {subject && (
        <Button variant="primary" size="lg" type="submit" className="lg:min-h-10" disabled={busy && subject === about}>
          {words.find.search}
        </Button>
      )}
    </form>
  )
}

/** The sites found, one under the other as they come. */
export function FoundSites({
  words,
  found,
  onLook,
  onOpen,
  onEngine,
  onFollowSubject,
}: {
  words: Words
  found: Discover
  /** Shows a site before it is followed. */
  onLook: (site: FoundSite) => void
  /** Goes to the articles of a site followed here. */
  onOpen: (source: Source) => void
  onEngine: () => void
  /** Has every new article on the subject brought in, wherever it comes out. */
  onFollowSubject: () => void
}) {
  const { about, sites, busy, problem } = found
  // Until the first few are there, their places are kept, so that the page does not jump at each.
  const waiting = busy ? Math.max(1, 4 - sites.length) : 0
  return (
    <section aria-labelledby="found-sites" className="mt-8 lg:mt-10">
      <h2 id="found-sites" className="part-title break-words">
        {words.find.about(about)}
      </h2>
      <ul className="row-list -mx-3 mt-4">
        {sites.map((p) => (
          <SiteRow
            key={p.site.url}
            words={words}
            proposed={p}
            onLook={() => onLook(p.site)}
            onFollow={() => void found.follow(p.site)}
            onOpen={onOpen}
            onRefuse={(back) => found.refuse(p.site, back)}
          />
        ))}
        {Array.from({ length: waiting }, (_, i) => (
          <li
            key={`waiting-${i}`}
            aria-hidden
            className="flex items-center gap-4 px-3 py-4 max-lg:gap-3 motion-safe:animate-pulse"
          >
            <span className="size-8 shrink-0 rounded-control bg-(--ot-border-soft)" />
            <span className="flex flex-1 flex-col gap-2">
              <span className="h-3.5 w-40 rounded-full bg-(--ot-border-soft)" />
              <span className="h-3 w-full max-w-md rounded-full bg-(--ot-border-soft)" />
            </span>
          </li>
        ))}
      </ul>
      <p role="status" className={busy || (!problem && !sites.length) ? 'mt-4 text-body text-muted' : 'sr-only'}>
        {busy ? words.find.looking : problem ? '' : sites.length ? words.find.done(sites.length) : words.find.none}
      </p>
      {!busy && !problem && (
        <Button className="mt-6 max-lg:min-h-11" onClick={onFollowSubject}>
          <Icon name="globe" size="sm" /> {words.find.watch}
        </Button>
      )}
      {problem && (
        <div className="mt-4 flex flex-wrap items-center gap-3">
          <Problem>{problemOf(words, problem)}</Problem>
          {problem.startsWith('engine') ? (
            <Button size="sm" className="max-lg:min-h-11" onClick={onEngine}>
              {words.find.change}
            </Button>
          ) : (
            <Button size="sm" className="max-lg:min-h-11" onClick={() => void found.search(about)}>
              {words.pageRetry}
            </Button>
          )}
        </div>
      )}
    </section>
  )
}

/** Why it is worth a look: who recommends it, two by name, and how much it writes. */
function why(words: Words, { by, perDay }: FoundSite) {
  const names = by.slice(0, 2).join(', ') + (by.length > 2 ? ` ${words.find.more(by.length - 2)}` : '')
  const writes = words.previewWrites(perDay, 0).replace(/\.$/, '')
  return names ? `${writes} · ${words.find.by(names)}` : writes
}

function SiteRow({
  words,
  proposed: { site, did, source, problem },
  onLook,
  onFollow,
  onOpen,
  onRefuse,
}: {
  words: Words
  proposed: Proposed
  onLook: () => void
  onFollow: () => void
  onOpen: (source: Source) => void
  onRefuse: (back: boolean) => void
}) {
  const at = siteOf(site.siteUrl || site.url)
  const name = site.title || at
  if (did === 'refused')
    return (
      <li className="flex min-h-11 items-center justify-between gap-3 px-3 py-2 text-body text-muted">
        <span role="status" className="min-w-0 truncate">
          {words.find.refused(name)}
        </span>
        <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={() => onRefuse(true)}>
          {words.undo}
        </Button>
      </li>
    )
  // Some feeds describe themselves with their own name, or a stray character: their articles say more.
  const described = (site.description ?? '').length > 3 && site.description !== name
  const says =
    (described && site.description) ||
    site.articles
      .slice(0, 2)
      .map((a) => a.title)
      .join(' · ')
  return (
    <li className="settings-in relative grid grid-cols-[auto_minmax(0,1fr)_auto] grid-rows-[auto_1fr] items-start gap-x-4 px-3 py-4 max-lg:gap-x-3">
      <div className="row-span-2">
        <SourceAvatar name={name} />
      </div>
      <p className="flex min-w-0 items-baseline gap-2 max-lg:min-h-8 max-lg:items-center">
        {/* The name's button covers the row; what else can be pressed lies over it. */}
        <button
          type="button"
          onClick={() => (source ? onOpen(source) : onLook())}
          aria-label={source ? name : words.find.look(name)}
          className="min-w-0 cursor-pointer text-left text-body font-medium text-strong after:absolute after:inset-0 max-lg:line-clamp-2 lg:truncate"
        >
          {name}
        </button>
        <span className="shrink-0 text-meta text-muted max-lg:hidden">{at}</span>
      </p>
      <div className="relative z-raised flex shrink-0 items-center gap-1 lg:row-span-2">
        {did === 'following' ? (
          <span role="status" className="inline-flex items-center gap-1.5 text-meta text-muted max-lg:min-h-8">
            <Icon name="check" size="sm" className="text-success" /> {words.find.followed}
          </span>
        ) : (
          <>
            {/* On a phone a finger has more room than the button shows. */}
            <Button
              size="sm"
              className="relative after:absolute after:-inset-y-2 after:-start-1 after:end-0 lg:after:hidden"
              aria-label={words.followName(name)}
              onClick={onFollow}
            >
              {words.find.follow}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon relative after:absolute after:-inset-y-2 after:start-0 after:-end-3 max-lg:-me-2 lg:after:hidden"
              aria-label={words.find.refuse(name)}
              data-tip={words.find.refuse(name)}
              onClick={() => onRefuse(false)}
            >
              <Icon name="x" size="sm" />
            </Button>
          </>
        )}
      </div>
      {/* On a phone the words go under the buttons too, in the whole width. */}
      <div className="col-span-2 col-start-2 lg:col-span-1">
        <p className="mt-0.5 line-clamp-2 text-body text-default">{says}</p>
        <p className="mt-1 text-meta text-muted">
          <span className="block truncate lg:hidden">{at}</span>
          {why(words, site)}
        </p>
        {problem && <Problem>{words.sourceRefused[problem] ?? words.offline}</Problem>}
      </div>
    </li>
  )
}
