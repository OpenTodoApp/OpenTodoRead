import type { Source } from '../api'
import type { Words } from '../i18n/words'
import { daysAgo, dayName } from '../library/when'
import { useQueueAll } from '../player/useQueueActions'
import { isEpisode } from '../reader/episodes'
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
  ...acts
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
}) {
  const hears = useHears(onListen)
  const { show } = podcasts
  const items = show?.items ?? []
  // The one left halfway, or the first to hear in the order of the list.
  const lineUp = useQueueAll(items)
  const next = items.find((i) => i.position && !i.read) ?? items.find((i) => isEpisode(i) && !i.read && !putOff(i))
  const play = next && hears(next)
  const oldest = show?.order === 'oldest'
  const day = (iso: string) => (daysAgo(iso, now) < 2 ? dayName(iso, lang, now) : shortDay(new Date(iso), lang, now))
  return (
    <Page label={source.name} glow={<Glow of={source} />}>
      <div className="flex items-center gap-1">
        <Button variant="ghost" className="-ms-3 me-auto max-lg:min-h-11" onClick={onBack}>
          <Icon name="arrow-left" /> {words.podcasts}
        </Button>
        <Button
          variant="ghost"
          className={`ui-btn--icon size-11 ${oldest ? 'text-accent' : ''}`}
          aria-label={words.oldestFirst}
          aria-pressed={oldest}
          onClick={onTurn}
        >
          <Icon name="arrow-up-down" />
        </Button>
        {lineUp && (
          <Button variant="ghost" className="ui-btn--icon size-11" aria-label={words.allToQueue} onClick={lineUp}>
            <Icon name="list-end" />
          </Button>
        )}
        {onMarkAll && (
          <Button
            variant="ghost"
            className="ui-btn--icon -me-2 size-11"
            aria-label={words.markAllHeard}
            onClick={onMarkAll}
          >
            <Icon name="list-checks" />
          </Button>
        )}
      </div>
      <section className="mt-4 grid items-end gap-6 lg:mt-6 lg:grid-cols-[15rem_1fr] lg:gap-10">
        <Cover eager of={source} className="w-44 rounded-surface shadow-3 lg:w-full" />
        <div className="min-w-0">
          <h1 className="font-serif text-[2.25rem] leading-[1.08] tracking-[-0.02em] break-words text-strong lg:text-[3.25rem]">
            {source.name}
          </h1>
          {source.about && <p className="mt-3 line-clamp-4 max-w-[56ch] text-prose text-default">{source.about}</p>}
          <div className="mt-5 flex flex-wrap gap-2">
            {next && play?.press && (
              <Button
                variant="primary"
                className="max-lg:min-h-11"
                aria-label={`${play.on ? words.pause : next.position ? words.pickUp : words.listen}: ${next.title}`}
                onClick={play.press}
              >
                <Icon name={play.on ? 'pause' : 'play'} className="fill-current" />{' '}
                {play.on ? words.pause : next.position ? words.pickUp : words.listen}
              </Button>
            )}
            <Button variant="ghost" className="max-lg:min-h-11" aria-pressed={pin.on} onClick={pin.run}>
              <Icon name="pin" className={pin.on ? 'fill-current text-accent' : ''} />{' '}
              {pin.on ? words.podcastPinned : words.pinPodcast}
            </Button>
            {onNotify && (
              <Button variant="ghost" className="max-lg:min-h-11" aria-pressed={!!source.notify} onClick={onNotify}>
                <Icon name="bell" className={source.notify ? 'fill-current text-accent' : ''} /> {words.notifyEpisodes}
              </Button>
            )}
          </div>
        </div>
      </section>
      <Problem>{podcasts.problem || (source.error && `${words.sourceError}: ${source.error}`)}</Problem>
      <ul className="mt-12 flex flex-col gap-7 lg:mt-14">
        {items.map((it) => (
          <EpisodeRow key={it.id} item={it} words={words} lang={lang} day={day(it.published)} hears={hears} {...acts} />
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
