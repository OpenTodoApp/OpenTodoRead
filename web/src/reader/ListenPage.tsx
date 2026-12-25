import { useEffect, useState } from 'react'
import { api, type Item } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { usePlayer, useShown } from '../player/usePlayer'
import { Button, Icon } from '../ui'
import { isEpisode } from './episodes'
import type { Decide } from './ItemRow'
import { From, Piece } from './Piece'

/** What there is to hear: the episode to go on with, others half heard, those nobody started, today's articles. */
export type ToHear = { goOn?: Item; started: Item[]; episodes: Item[]; articles: Item[] }

/** How many new episodes show before the others are asked for. */
const few = 6

/** What can be heard, in its own place (proposal A of Proposals/calm): the episode left halfway first, then the new ones
 * and the articles of today, said by the voice. Nothing is counted. */
export function ListenPage({
  toHear,
  words,
  lang,
  decide,
  onOpen,
  onListen,
  onLetGo,
  onAdd,
  onMenu,
}: {
  /** Nothing yet while it loads. */
  toHear: ToHear | null
  words: Words
  lang: string
  decide: (item: Item) => Decide
  onOpen: (item: Item) => void
  /** Hears it at once; absent where this device or the demo cannot. */
  onListen: (item: Item) => (() => void) | undefined
  onLetGo: (item: Item) => void
  /** Adds a source: a podcast to follow. */
  onAdd: () => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}) {
  const player = usePlayer()
  const { now } = useShown(player)
  const [all, setAll] = useState(false)
  const plays = (it: Item) => now?.item.id === it.id && (now.state === 'playing' || now.state === 'loading')
  /** Starts it, or stops it while it is what is heard. */
  const press = (it: Item) => (plays(it) ? () => player?.pause() : onListen(it))
  const row = (it: Item) => {
    const go = press(it)
    return (
      <Piece
        key={it.id}
        item={it}
        words={words}
        lang={lang}
        decide={decide(it)}
        onOpen={onOpen}
        action={
          go && (
            <Button
              className="ui-btn--icon size-11 shrink-0 self-center rounded-full"
              aria-label={`${plays(it) ? words.pause : words.listen}: ${it.title}`}
              onClick={go}
            >
              <Icon name={plays(it) ? 'pause' : 'play'} />
            </Button>
          )
        }
      />
    )
  }
  const heading = 'font-serif text-[1.375rem] leading-tight text-strong'
  const section = (title: string, list: Item[], more = false) =>
    list.length > 0 && (
      <section className="min-w-0">
        <h2 className={heading}>{title}</h2>
        <ul className="mt-6 flex flex-col gap-8">{list.map(row)}</ul>
        {more && (
          <Button variant="ghost" className="-ms-3 mt-6 max-lg:min-h-11" onClick={() => setAll(true)}>
            {words.more}
          </Button>
        )}
      </section>
    )
  // Without a voice on this device there is nothing to press beside an article: it is on Today to read.
  const articles = toHear?.articles.filter((it) => onListen(it)) ?? []
  const episodes = toHear?.episodes ?? []
  const started = toHear?.started ?? []
  const groups = [started, episodes, articles].filter((l) => l.length > 0).length
  const goOn = toHear?.goOn
  const nothing = toHear && !goOn && groups === 0
  return (
    <main aria-label={words.listen} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className="mx-auto w-full max-w-[62rem] px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] pb-16 lg:px-12 lg:pt-14">
        <header className="flex items-center gap-1">
          <Button
            variant="ghost"
            className="ui-btn--icon -ms-3 size-11 lg:hidden"
            aria-label={words.menu}
            aria-haspopup="dialog"
            onClick={onMenu}
          >
            <Icon name="menu" />
          </Button>
          <h1 className="font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong">{words.listen}</h1>
          <HelpLink words={words} page="listen" topic={words.listen} />
        </header>
        {goOn && (
          <GoOn
            key={goOn.id}
            item={goOn}
            words={words}
            heard={now?.item.id === goOn.id}
            onPlay={onListen(goOn)}
            onOpen={() => onOpen(goOn)}
            onLetGo={() => onLetGo(goOn)}
          />
        )}
        <div className={`mt-12 grid gap-x-14 gap-y-12 ${groups > 1 ? 'lg:grid-cols-2' : ''}`}>
          {section(words.halfHeard, started)}
          {section(words.newEpisodes, all ? episodes : episodes.slice(0, few), !all && episodes.length > few)}
          {section(words.readAloud, articles)}
        </div>
        {nothing && (
          <div className="max-w-[34ch]">
            <p className={heading}>{words.nothingToHear}</p>
            <Button className="mt-6 max-lg:min-h-11" onClick={onAdd}>
              <Icon name="plus" /> {words.addSource}
            </Button>
          </div>
        )}
      </div>
    </main>
  )
}

/** The episode left halfway: how far it is, and the way on. */
function GoOn({
  item,
  words,
  heard,
  onPlay,
  onOpen,
  onLetGo,
}: {
  item: Item
  words: Words
  /** It is in the player, which says where it is and stops it. */
  heard: boolean
  onPlay?: () => void
  onOpen: () => void
  onLetGo: () => void
}) {
  const [missing, setMissing] = useState(false)
  const picture = !missing && item.picture
  return (
    <section
      aria-label={words.pickUp}
      className={`mt-8 grid gap-6 border-b border-soft pb-12 lg:mt-10 lg:items-center lg:gap-10 ${picture ? 'lg:grid-cols-[16rem_1fr]' : ''}`}
    >
      {picture && (
        <img
          src={picture}
          alt=""
          decoding="async"
          onError={() => setMissing(true)}
          className="aspect-square w-full rounded-surface bg-sunken object-cover max-lg:max-w-48"
        />
      )}
      <div className="min-w-0 max-w-[44rem]">
        <From item={item} words={words} />
        <h2 className="mt-2 font-serif text-[1.75rem] leading-[1.15] tracking-[-0.01em] text-strong lg:text-[2.25rem]">
          <button type="button" onClick={onOpen} className="cursor-pointer text-left">
            {item.title}
          </button>
        </h2>
        {!heard && !!item.duration && (
          <div aria-hidden="true" className="mt-6 h-1 overflow-hidden rounded-full bg-stat-track">
            <div
              className="h-full rounded-full bg-accent"
              style={{ width: `${Math.min(100, ((item.position ?? 0) / item.duration) * 100)}%` }}
            />
          </div>
        )}
        <div className="mt-6 flex flex-wrap items-center gap-2">
          {!heard && onPlay && (
            <Button variant="primary" className="max-lg:min-h-11" onClick={onPlay}>
              <Icon name="play" /> {words.pickUp}
            </Button>
          )}
          <Button variant="ghost" className="max-lg:min-h-11" onClick={onLetGo}>
            {words.letGo}
          </Button>
        </div>
      </div>
    </section>
  )
}

/** The same page without one of its things. */
export function withoutHeard(t: ToHear, id: number): ToHear {
  return inToHear(t, (list) => list.filter((i) => i.id !== id))
}

/** Changes the articles of every part of it. */
export function inToHear(t: ToHear, change: (list: Item[]) => Item[]): ToHear {
  return {
    goOn: t.goOn && change([t.goOn])[0],
    started: change(t.started),
    episodes: change(t.episodes),
    articles: change(t.articles),
  }
}

/** What there is to hear, read each time the page is come to. */
export function useListen(shown: boolean) {
  const [toHear, setToHear] = useState<ToHear | null>(null)
  useEffect(() => {
    if (!shown) return
    const none = { items: [] as Item[] }
    void Promise.all([
      api.halfway().catch(() => none),
      api.items({ show: 'listening' }).catch(() => none),
      api.items({ show: 'episodes' }).catch(() => none),
      api.today().catch(() => null),
    ]).then(([halfway, half, fresh, today]) => {
      const goOn = halfway.items.find(isEpisode)
      setToHear({
        goOn,
        started: half.items.filter((i) => i.id !== goOn?.id),
        episodes: fresh.items,
        articles: (today?.picks ?? []).filter((i) => !isEpisode(i) && !i.read),
      })
    })
  }, [shown])
  return [toHear, setToHear] as const
}
