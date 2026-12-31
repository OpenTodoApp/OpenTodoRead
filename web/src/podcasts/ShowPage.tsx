import type { Source } from '../api'
import type { Words } from '../i18n/words'
import { daysAgo, dayName } from '../library/when'
import { useQueueAll } from '../player/useQueueActions'
import { isEpisode } from '../reader/episodes'
import { ListMenu, type ListAct } from '../reader/ListMenu'
import { MenuButton } from '../reader/MenuButton'
import { putOff, shortDay } from '../reader/place'
import { Button, Icon, Problem } from '../ui'
import { Cover, Glow } from './Cover'
import { EpisodeRow, useHears, type Acts } from './EpisodeRow'
import { Page } from './PodcastsPage'
import type { Podcasts } from './usePodcasts'

/** The page of one podcast: its cover and what it says of itself, then every episode, heard or not. */
export function ShowPage({
  source,
  podcasts,
  words,
  lang,
  now,
  pin,
  onBack,
  onTurn,
  onNotify,
  onMarkAll,
  onListen,
  onMenu,
  ...rest
}: Acts & {
  source: Source
  podcasts: Podcasts
  words: Words
  lang: string
  now?: number
  /** Whether it is in the sidebar, and changing it. */
  pin: { on: boolean; run: () => void }
  onBack: () => void
  /** Turns the list from its other end. */
  onTurn: () => void
  /** Turns the notification of every new episode on or off; absent on the demo. */
  onNotify?: () => void
  /** Absent when everything was heard. */
  onMarkAll?: () => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}) {
  const hears = useHears(onListen)
  const { show } = podcasts
  const items = show?.items ?? []
  // The one left halfway, or the first to hear in the order of the list.
  const lineUp = useQueueAll(items)
  const next = items.find((i) => i.position && !i.read) ?? items.find((i) => isEpisode(i) && !i.read && !putOff(i))
  const play = next && hears(next)
  const day = (iso: string) => (daysAgo(iso, now) < 2 ? dayName(iso, lang, now) : shortDay(new Date(iso), lang, now))
  const acts: ListAct[] = [
    { icon: 'pin', label: pin.on ? words.unpinIt : words.pinIt, run: pin.run },
    ...(onNotify ? [{ icon: 'bell' as const, label: words.notifyEpisodes, on: !!source.notify, run: onNotify }] : []),
    ...(onMarkAll ? [{ icon: 'list-checks' as const, label: words.markAllHeard, run: onMarkAll }] : []),
    ...(lineUp ? [{ icon: 'list-end' as const, label: words.allToQueue, run: lineUp }] : []),
    { icon: 'arrow-up-down', label: words.oldestFirst, on: show?.order === 'oldest', run: onTurn },
  ]
  return (
    <Page label={source.name} glow={<Glow of={source} />}>
      <div className="flex items-center gap-1">
        <Button variant="ghost" className="-ms-3 me-auto max-lg:min-h-11" onClick={onBack}>
          <Icon name="arrow-left" /> {words.podcasts}
        </Button>
        <ListMenu words={words} title={source.name} acts={acts} />
        <MenuButton words={words} onMenu={onMenu} />
      </div>
      <section className="mt-4 grid items-end gap-6 lg:mt-6 lg:grid-cols-[15rem_1fr] lg:gap-10">
        <Cover eager of={source} className="w-44 rounded-surface shadow-3 lg:w-full" />
        <div className="min-w-0">
          <h1 className="font-serif text-[2.25rem] leading-[1.08] tracking-[-0.02em] break-words text-strong lg:text-[3.25rem]">
            {source.name}
          </h1>
          {source.about && <p className="mt-3 line-clamp-4 max-w-[56ch] text-prose text-default">{source.about}</p>}
          {next && play?.press && (
            <Button
              variant="primary"
              className="mt-5 rounded-full px-5 max-lg:min-h-11"
              aria-label={`${play.on ? words.pause : next.position ? words.pickUp : words.listen}: ${next.title}`}
              onClick={play.press}
            >
              <Icon name={play.on ? 'pause' : 'play'} className="fill-current" />{' '}
              {play.on ? words.pause : next.position ? words.pickUp : words.listen}
            </Button>
          )}
        </div>
      </section>
      <Problem>{podcasts.problem || (source.error && `${words.sourceError}: ${source.error}`)}</Problem>
      <ul className="mt-12 flex flex-col gap-7 lg:mt-14">
        {items.map((it) => (
          <EpisodeRow key={it.id} item={it} words={words} lang={lang} day={day(it.published)} hears={hears} {...rest} />
        ))}
      </ul>
      {podcasts.moreOfShow && (
        <Button variant="ghost" className="-ms-3 mt-6 max-lg:min-h-11" onClick={podcasts.moreOfShow}>
          {words.more}
        </Button>
      )}
    </Page>
  )
}
