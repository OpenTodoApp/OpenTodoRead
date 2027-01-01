import { MenuButton } from './MenuButton'
import { useEffect, useState, type ReactNode } from 'react'
import { api, type EntityCount, type Explore, type Item, type LabelCount, type Source, type Watcher } from '../api'
import { HelpLink } from '../help/HelpLink'
import { FindField, FoundSites } from '../discover/FindSites'
import { isSubject, type Discover } from '../discover/useDiscover'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import type { Decide } from './ItemRow'
import { Piece } from './Piece'
import type { Place } from './place'

/** Everything beyond the five, to look around in (proposal A of Proposals/calm). It opens with a line to search the web
 * for new sites; what is found takes the place of the rest until it is closed. The rest: one article out of the ordinary, what
 * is talked about, two from each folder, then the collections and the watchers. Nothing is counted; the whole list and
 * the sources are at the top. */
export function ExplorePage({
  explore,
  words,
  lang,
  talked,
  labels,
  watchers,
  broken,
  found,
  onLook,
  decide,
  onOpen,
  onListen,
  onPlace,
  onName,
  onAtlas,
  onSources,
  onStats,
  onCollections,
  onNewWatcher,
  onFollowSubject,
  onMenu,
}: {
  /** What there is to see; nothing yet while it loads. */
  explore: Explore | null
  words: Words
  lang: string
  talked: EntityCount[]
  labels: LabelCount[]
  watchers: Watcher[]
  /** Some source cannot be read: its page says which. */
  broken: boolean
  /** The search of the web for new sites; absent on the demo. */
  found?: Discover
  /** Shows the site at an address before it is followed. */
  onLook: (address: string) => void
  decide: (item: Item) => Decide
  onOpen: (item: Item) => void
  onListen: (item: Item) => (() => void) | undefined
  onPlace: (p: Place) => void
  /** Opens the page of a name, and the atlas of them all. */
  onName: (e: EntityCount) => void
  onAtlas: () => void
  onSources: () => void
  onStats: () => void
  /** Opens the page of every collection. */
  onCollections: () => void
  onNewWatcher: () => void
  /** Has the articles on a subject brought in from the whole web. */
  onFollowSubject: (subject: string) => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}) {
  const piece = (it: Item, large = false) => (
    <Piece
      key={it.id}
      large={large}
      item={it}
      words={words}
      lang={lang}
      decide={decide(it)}
      onOpen={onOpen}
      onListen={onListen(it)}
    />
  )
  const chip = (key: string, name: ReactNode, to: Place | (() => void), dot = false) => (
    <li key={key}>
      <Button
        size="sm"
        className="rounded-full max-lg:min-h-11"
        onClick={() => (typeof to === 'function' ? to() : onPlace(to))}
      >
        {name}
        {dot && <span role="img" aria-label={words.newHere} className="size-1.5 rounded-full bg-accent" />}
      </Button>
    </li>
  )
  const heading = 'part-title'
  return (
    <main aria-label={words.explore} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className="page pb-16">
        <header className="flex flex-wrap items-center gap-x-1 gap-y-3 lg:justify-between">
          <div className="flex items-center gap-1 max-lg:basis-full">
            <h1 className="page-title">{words.explore}</h1>
            <HelpLink words={words} page="explore" topic={words.explore} className="me-auto" />
            <MenuButton words={words} onMenu={onMenu} />
          </div>
          <nav aria-label={words.exploreWays} className="-ms-2 flex flex-wrap lg:-ms-3 lg:-me-3">
            <Button
              variant="ghost"
              className="max-lg:min-h-11 max-lg:gap-1.5 max-lg:px-2"
              onClick={() => onPlace({ show: 'all' })}
            >
              <Icon name="newspaper" /> {words.everything}
            </Button>
            <Button variant="ghost" className="max-lg:min-h-11 max-lg:gap-1.5 max-lg:px-2" onClick={onSources}>
              <Icon name="rss" /> {words.sources}
              {broken && <span role="img" aria-label={words.sourceError} className="size-1.5 rounded-full bg-danger" />}
            </Button>
            <Button variant="ghost" className="max-lg:min-h-11 max-lg:gap-1.5 max-lg:px-2" onClick={onAtlas}>
              <Icon name="waypoints" /> {words.atlas.title}
            </Button>
            <Button variant="ghost" className="max-lg:min-h-11 max-lg:gap-1.5 max-lg:px-2" onClick={onStats}>
              <Icon name="chart-column" /> {words.stats.title}
            </Button>
          </nav>
        </header>
        {found && (
          <FindField
            words={words}
            about={found.about}
            busy={found.busy}
            onClose={found.close}
            onSearch={(a) => (isSubject(a) ? void found.search(a) : onLook(a))}
          />
        )}
        {found?.about && found.problem !== 'no_engine' ? (
          <FoundSites
            words={words}
            found={found}
            onLook={(site) => onLook(site.url)}
            onOpen={(s: Source) => onPlace({ show: 'all', source: s.id })}
            onEngine={() => found.ask(true)}
            onFollowSubject={() => onFollowSubject(found.about)}
          />
        ) : (
          <>
            {explore?.unusual && (
              <section className="mt-8 border-b border-soft pb-10 lg:mt-10">
                <h2 className={heading}>{words.unusual}</h2>
                <ul className="mt-5">{piece(explore.unusual, true)}</ul>
              </section>
            )}
            {talked.length > 0 && (
              <section className="mt-10">
                <h2 className={heading}>
                  <button
                    type="button"
                    onClick={onAtlas}
                    className="group/shelf inline-flex cursor-pointer items-center gap-1 text-left max-lg:min-h-11"
                  >
                    {words.talkedAbout}
                    <Icon name="chevron-right" size="md" className="text-muted group-hover/shelf:text-strong" />
                  </button>
                </h2>
                <ul className="mt-4 flex flex-wrap gap-2">
                  {talked.map((e) => chip(`${e.id}`, e.name, () => onName(e)))}
                </ul>
              </section>
            )}
            {explore?.shelves.map((s) => (
              <section key={s.folder} className="mt-12">
                <h2 className={heading}>
                  {s.folder ? (
                    <button
                      type="button"
                      onClick={() => onPlace({ show: 'all', folder: s.folder })}
                      className="group/shelf inline-flex cursor-pointer items-center gap-1 text-left max-lg:min-h-11"
                    >
                      {s.folder}
                      <Icon name="chevron-right" size="md" className="text-muted group-hover/shelf:text-strong" />
                    </button>
                  ) : explore.shelves.length > 1 ? (
                    words.otherSources
                  ) : (
                    words.fromSources
                  )}
                </h2>
                <ul className="mt-5 grid gap-x-12 gap-y-8 lg:grid-cols-2">{s.items.map((it) => piece(it))}</ul>
              </section>
            ))}
            {explore && !explore.unusual && explore.shelves.length === 0 && (
              <p className="mt-12 font-serif text-[1.375rem] leading-tight text-strong">{words.seenAll}</p>
            )}
            {labels.length > 0 && (
              <section className="mt-14 border-t border-soft pt-10">
                <h2 className={heading}>
                  <button
                    type="button"
                    onClick={onCollections}
                    className="group/shelf inline-flex cursor-pointer items-center gap-1 text-left max-lg:min-h-11"
                  >
                    {words.labels}
                    <Icon name="chevron-right" size="md" className="text-muted group-hover/shelf:text-strong" />
                  </button>
                </h2>
                <ul className="mt-4 flex flex-wrap gap-2">
                  {labels.map((l) =>
                    chip(
                      l.label,
                      <>
                        <Icon name={l.temporary ? 'sparkles' : l.shared ? 'share-2' : 'tag'} size="xs" />
                        {l.label}
                      </>,
                      { show: 'all', label: l.label },
                    ),
                  )}
                </ul>
              </section>
            )}
            <section className={labels.length > 0 ? 'mt-10' : 'mt-14 border-t border-soft pt-10'}>
              <h2 className={heading}>{words.watchers}</h2>
              <ul className="mt-4 flex flex-wrap gap-2">
                {watchers.map((w) =>
                  chip(
                    w.id,
                    <>
                      <Icon name={w.web ? 'globe' : 'eye'} size="xs" />
                      {w.name}
                    </>,
                    { show: 'all', watcher: w },
                    w.new > 0,
                  ),
                )}
                <li>
                  <Button variant="ghost" size="sm" className="rounded-full max-lg:min-h-11" onClick={onNewWatcher}>
                    <Icon name="plus" size="xs" /> {words.newWatcher}
                  </Button>
                </li>
              </ul>
            </section>
          </>
        )}
      </div>
    </main>
  )
}

/** The same page with another list in place of each of its lists. */
export function inExplore(e: Explore, change: (list: Item[]) => Item[]): Explore {
  return {
    unusual: e.unusual && change([e.unusual])[0],
    shelves: e.shelves.map((s) => ({ ...s, items: change(s.items) })).filter((s) => s.items.length > 0),
  }
}

/** What there is to explore, read each time the page is come to. */
export function useExplore(shown: boolean) {
  const [explore, setExplore] = useState<Explore | null>(null)
  useEffect(() => {
    if (!shown) return
    api.explore().then(setExplore, () => setExplore((was) => was ?? { shelves: [] }))
  }, [shown])
  return [explore, setExplore] as const
}
