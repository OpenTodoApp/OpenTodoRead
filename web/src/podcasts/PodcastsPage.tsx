import { useState, type ReactNode, type RefObject } from 'react'
import type { Item, Source } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { dayName } from '../library/when'
import { useQueue } from '../player/useQueue'
import { useQueueAll } from '../player/useQueueActions'
import { useInView } from '../player/useInView'
import { Dots } from '../reader/Piece'
import { Button, Icon, Problem } from '../ui'
import { Cover, Glow } from './Cover'
import { EpisodeRow, EpisodeSheet, lengthOf, PlayRound, Track, useHears, type Acts } from './EpisodeRow'
import { shownOf, type Podcasts } from './usePodcasts'

const serif = 'font-serif text-strong'
const heading = `${serif} text-[1.375rem] leading-tight`

/** How many podcasts a computer shows before the others are asked for: a phone scrolls them. */
const row = 6

/** The room of the podcasts' pages, with the colours of a cover at the top. */
export const Page = ({ label, glow, children }: { label: string; glow?: ReactNode; children: ReactNode }) => (
  <main aria-label={label} className="relative min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
    {glow}
    <div className="relative mx-auto w-full max-w-[66rem] px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] pb-16 lg:px-12 lg:pt-10">
      {children}
    </div>
  </main>
)

/** The podcasts in a place of their own ("In copertina", proposal A of Proposals/podcasts, chosen by the maintainer): the
 * episode to go on with, on the colours of its cover, then the podcasts followed, and what is new by the day. Nothing is
 * counted. */
export function PodcastsPage({
  podcasts,
  shows,
  words,
  lang,
  now,
  fieldRef,
  onShow,
  onAdd,
  onMenu,
  onListen,
  ...acts
}: Acts & {
  podcasts: Podcasts
  /** The podcasts followed. */
  shows: Source[]
  words: Words
  lang: string
  now?: number
  fieldRef?: RefObject<HTMLInputElement | null>
  /** Opens the page of a podcast. */
  onShow: (id: string) => void
  /** Follows a podcast; absent where nothing can be followed. */
  onAdd: () => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}) {
  const { typed, setTyped, area, found } = podcasts
  const [all, setAll] = useState(false)
  const hears = useHears(onListen)
  const { openQueue } = useQueue()
  const lineUp = useQueueAll(found?.items ?? [])
  const searching = typed !== undefined
  const at = area && shownOf(area)
  const front = searching ? undefined : at?.front
  // Nobody is followed and nothing is left: the page says how to begin.
  const empty = !searching && at && !front && shows.length === 0 && at.later.length === 0
  const list = (items: Item[]) => (
    <ul className="mt-5 grid gap-x-12 gap-y-6 lg:grid-cols-2">
      {items.map((it) => (
        <EpisodeRow key={it.id} item={it} words={words} lang={lang} hears={hears} {...acts} />
      ))}
    </ul>
  )
  const section = (title: string, items: Item[]) =>
    items.length > 0 && (
      <section key={title} className="mt-12">
        <h2 className={heading}>{title}</h2>
        {list(items)}
      </section>
    )
  const more = (run?: () => void) =>
    run && (
      <Button variant="ghost" className="-ms-3 mt-6 max-lg:min-h-11" onClick={run}>
        {words.more}
      </Button>
    )
  return (
    <Page
      label={words.podcasts}
      glow={front && <Glow key={front.id} of={{ name: front.source, picture: front.picture }} />}
    >
      <header className="flex min-h-11 items-center gap-1">
        <Button
          variant="ghost"
          className="ui-btn--icon -ms-3 size-11 lg:hidden"
          aria-label={words.menu}
          aria-haspopup="dialog"
          onClick={onMenu}
        >
          <Icon name="menu" />
        </Button>
        <h1 className={`${serif} text-[2rem] leading-[1.12] tracking-[-0.015em] ${searching ? 'max-lg:sr-only' : ''}`}>
          {words.podcasts}
        </h1>
        {searching ? (
          <label className="flex h-11 min-w-0 flex-1 items-center gap-2 rounded-full bg-sunken ps-4 text-muted focus-within:ring-2 focus-within:ring-focus/30 lg:ms-6">
            <Icon name="search" />
            <input
              ref={fieldRef}
              type="search"
              autoFocus
              value={typed}
              aria-label={words.findEpisode}
              placeholder={words.findEpisode}
              onChange={(e) => setTyped(e.target.value)}
              onKeyDown={(e) => e.key === 'Escape' && setTyped(undefined)}
              className="min-w-0 flex-1 bg-transparent text-body text-strong outline-none placeholder:text-muted [&::-webkit-search-cancel-button]:hidden"
            />
            <Button
              variant="ghost"
              className="ui-btn--icon size-11 rounded-full"
              aria-label={words.close}
              onClick={() => setTyped(undefined)}
            >
              <Icon name="x" />
            </Button>
          </label>
        ) : (
          <>
            <HelpLink words={words} page="listen" topic={words.podcasts} />
            <span className="flex-1" />
            {openQueue && !empty && (
              <Button variant="ghost" className="ui-btn--icon size-11" aria-label={words.upNext} onClick={openQueue}>
                <Icon name="list-music" />
              </Button>
            )}
            {shows.length > 0 && (
              <Button
                variant="ghost"
                className="ui-btn--icon size-11"
                aria-label={words.findEpisode}
                onClick={() => setTyped('')}
              >
                <Icon name="search" />
              </Button>
            )}
            {!empty && (
              <Button
                variant="ghost"
                className="ui-btn--icon -me-2 size-11"
                aria-label={words.followPodcast}
                onClick={onAdd}
              >
                <Icon name="plus" />
              </Button>
            )}
          </>
        )}
      </header>
      <Problem>{podcasts.problem}</Problem>
      {searching ? (
        found && (
          <section aria-label={words.findEpisode} className="mt-6">
            {found.items.length > 0 ? list(found.items) : <p className={heading}>{words.noEpisodeFound}</p>}
            {lineUp && (
              <Button variant="ghost" className="-ms-3 mt-6 me-3 max-lg:min-h-11" onClick={lineUp}>
                <Icon name="list-end" /> {words.allToQueue}
              </Button>
            )}
            {more(podcasts.moreFound)}
          </section>
        )
      ) : (
        <>
          {front && (
            <Front
              item={front}
              words={words}
              lang={lang}
              hears={hears(front)}
              onSource={shows.some((s) => s.id === front.sourceId) ? () => onShow(front.sourceId) : undefined}
              {...acts}
            />
          )}
          {at && section(words.halfHeard, at.started)}
          {shows.length > 0 && (
            <section className="mt-14 lg:mt-16">
              <h2 className={heading}>{words.yourPodcasts}</h2>
              <ul className="-mx-5 mt-5 flex snap-x scroll-px-5 gap-4 overflow-x-auto px-5 pb-3 [scrollbar-width:none] lg:mx-0 lg:grid lg:grid-cols-6 lg:gap-x-5 lg:gap-y-7 lg:overflow-visible lg:px-0">
                {shows.map((s, i) => (
                  <li
                    key={s.id}
                    className={`w-32 shrink-0 snap-start lg:w-auto lg:min-w-0 ${all || i < row ? '' : 'lg:hidden'}`}
                  >
                    <button
                      type="button"
                      onClick={() => onShow(s.id)}
                      className="block w-full cursor-pointer rounded-card text-left outline-offset-4"
                    >
                      <Cover of={s} className="w-full rounded-card" />
                      <span className="mt-2.5 block truncate text-body font-medium text-strong">{s.name}</span>
                    </button>
                  </li>
                ))}
              </ul>
              {!all && shows.length > row && (
                <Button variant="ghost" className="-ms-3 mt-4 max-lg:hidden" onClick={() => setAll(true)}>
                  {words.more}
                </Button>
              )}
            </section>
          )}
          {at && (
            <>
              {byDay(at.fresh, lang, now).map(([day, items]) => section(day, items))}
              {more(podcasts.moreFresh)}
              {section(words.putOffEpisodes, at.later)}
            </>
          )}
          {empty && (
            <div className="mt-12 max-w-[34ch]">
              <p className={heading}>{words.nothingToHear}</p>
              <Button variant="primary" className="mt-6 max-lg:min-h-11" onClick={onAdd}>
                <Icon name="plus" /> {words.followPodcast}
              </Button>
            </div>
          )}
        </>
      )}
    </Page>
  )
}

/** The episode the page opens on: the one to go on with, or the newest. */
function Front({
  item,
  words,
  lang,
  hears: { mine, on, done, press },
  onSource,
  onOpen,
  decide,
  onLetGo,
}: Omit<Acts, 'onListen'> & {
  item: Item
  words: Words
  lang: string
  hears: ReturnType<ReturnType<typeof useHears>>
  onSource?: () => void
}) {
  const [sheet, setSheet] = useState(false)
  const [box, here] = useInView()
  const length = lengthOf(item, words)
  return (
    <section
      ref={box}
      data-episode-here={(mine && here) || undefined}
      aria-label={item.position ? words.pickUp : words.newEpisode}
      data-id={item.id}
      className="group/piece mt-6 grid items-center gap-7 lg:mt-10 lg:grid-cols-[18rem_1fr] lg:gap-12"
    >
      <button
        type="button"
        tabIndex={-1}
        aria-hidden="true"
        onClick={() => onOpen(item)}
        className="mx-auto w-full max-w-64 cursor-pointer lg:max-w-none"
      >
        <Cover eager of={{ name: item.source, picture: item.picture }} className="w-full rounded-surface shadow-3" />
      </button>
      <div className="min-w-0">
        <div className="flex h-6 items-center gap-1 text-meta text-default">
          {onSource ? (
            <button type="button" onClick={onSource} className="min-w-0 cursor-pointer truncate hover:underline">
              {item.source}
            </button>
          ) : (
            <span className="truncate">{item.source}</span>
          )}
          <Dots words={words} item={item} onClick={() => setSheet(true)} />
        </div>
        <h2 className={`${serif} mt-2 text-[1.875rem] leading-[1.12] tracking-[-0.015em] lg:text-[2.75rem]`}>
          <button type="button" onClick={() => onOpen(item)} className="cursor-pointer text-left">
            <span className="line-clamp-4">{item.title}</span>
          </button>
        </h2>
        <div className="mt-7 flex min-h-16 items-center gap-5">
          {press && <PlayRound big title={item.title} words={words} on={on} onClick={press} />}
          <div className="min-w-0 max-w-96 flex-1">
            {done > 0 && <Track done={done} className="mb-2" />}
            <p className="text-meta text-default">{length}</p>
          </div>
        </div>
      </div>
      {sheet && (
        <EpisodeSheet
          item={item}
          words={words}
          lang={lang}
          decide={decide}
          onLetGo={onLetGo}
          onClose={() => setSheet(false)}
        />
      )}
    </section>
  )
}

function byDay(items: Item[], lang: string, now?: number) {
  const days = new Map<string, Item[]>()
  for (const it of items) {
    const day = dayName(it.published, lang, now)
    days.set(day, [...(days.get(day) ?? []), it])
  }
  return [...days]
}
