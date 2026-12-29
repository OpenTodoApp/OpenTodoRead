import { useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Cover } from '../podcasts/Cover'
import { clock, isEpisode, silent } from '../reader/episodes'
import { Icon } from '../ui'
import { Key, left, Line, PlayKey, Speed } from './Controls'
import { useQueue } from './useQueue'
import { ahead, back, type Now, type Player } from './player'

/** The room the bar takes at the foot of the window, for everything that lies there: put it on what holds the app. */
export const playerRoom =
  '[--player-room:calc(4rem+env(safe-area-inset-bottom))] max-lg:[--player-room:0px] max-lg:has-data-played:[--player-room:4rem] lg:has-data-episode-here:[--player-room:0px]'

const down = 'group-has-data-away/app:translate-y-17'
const gone =
  'group-has-data-away/app:translate-y-40 group-has-data-away/app:opacity-0 group-has-data-away/app:pointer-events-none'

/** The player while there is an episode in it (proposal A, "Sotto la pagina", of Proposals/podcast): on a computer one
 * quiet line under everything, on a phone a pill above the bar at the bottom, which only names it, skips and pauses.
 * It steps aside while the episode it plays is large in view. Its name opens the episode. */
export function PlayerBar({
  words,
  player,
  now,
  speed,
  onOpen,
}: {
  words: Words
  player: Player
  now: Now
  speed: number
  onOpen: (item: Item) => void
}) {
  const { item, state, at, length } = now
  const { openQueue } = useQueue()
  const play = { words, state, onPlay: () => player.play(item), onPause: () => player.pause() }
  const by = (label: string, text: string, seconds: number) => (
    <Key label={label} onClick={() => player.seek(at + seconds)}>
      {text}
    </Key>
  )
  const on = by(words.skipAhead(ahead), `+${ahead}`, ahead)
  const close = (
    <Key label={words.closePlayer} onClick={() => player.close()}>
      <Icon name="x" />
    </Key>
  )
  const episode = isEpisode(item)
  // On a phone the last episode, brought back when the app opens, waits on the page of the podcasts, which opens
  // on it, and nothing lies over the others until it plays.
  const [played, setPlayed] = useState(false)
  if (state !== 'paused' && !played) setPlayed(true)
  // While one reads on, the bar of the article leaves: what plays goes down into its room, what is still leaves too.
  const goes = state === 'playing' || state === 'loading' ? down : gone
  const cover = (look: string) =>
    episode && <Cover eager of={{ name: item.source, picture: item.picture }} className={look} />
  const name = (className: string) => (
    <button
      type="button"
      onClick={() => onOpen(item)}
      className={`min-w-0 cursor-pointer rounded-control text-left ${className}`}
    >
      <span className="block truncate text-body font-medium text-strong">{item.title}</span>
      <span className={`block truncate text-meta ${state === 'failed' ? 'text-danger' : 'text-muted'}`}>
        {state === 'failed' ? silent(words, item) : item.source}
      </span>
    </button>
  )
  return (
    <section aria-label={words.player}>
      <div
        data-player-bar
        className="fixed inset-x-0 bottom-0 z-bar hidden border-t border-default bg-surface pb-[env(safe-area-inset-bottom)] lg:block lg:group-has-data-episode-here/app:hidden"
      >
        <div className="flex h-[calc(4rem-1px)] items-center gap-4 px-4">
          <div className="flex items-center gap-1">
            {by(words.skipBack(back), `−${back}`, -back)}
            <PlayKey {...play} />
            {on}
          </div>
          {cover('size-10 rounded-control')}
          {name('w-72')}
          <span className="text-meta text-muted tabular-nums">{clock(at)}</span>
          <Line words={words} at={at} length={length} className="flex-1" onSeek={(to) => player.seek(to)} />
          <span className="text-meta text-muted tabular-nums">{left(at, length)}</span>
          <div className="flex items-center gap-1">
            {openQueue && (
              <Key label={words.upNext} onClick={openQueue}>
                <Icon name="list-music" />
              </Key>
            )}
            <Speed words={words} speed={speed} onSpeed={(s) => player.setSpeed(s)} />
            {close}
          </div>
        </div>
      </div>
      <div
        aria-hidden="true"
        className="pointer-events-none fixed inset-x-0 bottom-0 z-bar bar-fade group-has-data-phone-bar/app:hidden lg:hidden"
      />
      {played && (
        <div
          data-player-bar
          data-played
          className={`${episode ? 'gap-3 ps-1.5' : 'ps-5'} fixed inset-x-4 bottom-[calc(1rem+env(safe-area-inset-bottom))] z-bar mx-auto flex max-w-[28rem] items-center overflow-hidden rounded-full border border-soft bg-pop py-1.5 pe-1.5 shadow-3 group-has-data-episode-here/app:hidden group-has-data-phone-bar/app:bottom-[calc(5.25rem+env(safe-area-inset-bottom))] ${goes} transition-[translate,opacity] duration-(--duration-emphasis) ease-calm focus-within:translate-y-0! focus-within:opacity-100! motion-reduce:transition-none lg:hidden`}
        >
          {cover('size-11 rounded-full')}
          {name('flex-1')}
          {state !== 'playing' && state !== 'loading' && close}
          <PlayKey {...play} />
          {length > 0 && (
            <span aria-hidden="true" className="absolute inset-x-5 bottom-1 h-0.5 rounded-full bg-sunken">
              <span
                className="block h-full rounded-full bg-accent"
                style={{ width: `${Math.min(100, (at / length) * 100)}%` }}
              />
            </span>
          )}
        </div>
      )}
    </section>
  )
}
