import { type ComponentProps } from 'react'
import type { Item } from '../api'
import type { Prose } from '../memory/Prose'
import { usePlayer, useShown } from '../player/usePlayer'
import { isEpisode } from './episodes'
import { FollowedText } from './FollowedText'
import { placeOfElement } from './usePlace'

type Props = ComponentProps<typeof Prose> & {
  item: Item
  /** Plays the video of the article from a second of it. */
  onSecond?: (second: number) => void
  /** Where that video is, once it was pressed, and whether it has begun to play: YouTube stops and goes on by itself, so
   * only the first time counts as pressing play. */
  video?: { at: number; begun: boolean }
}

/** The text of an article. Of an episode it may be what is said, each paragraph with its time (data-at, in seconds):
 * pressing one plays from there, and while the episode plays the paragraph being said stands out and stays in view, as
 * long as the person keeps it there. Those of a video do the same with its player, and an article the device's voice is
 * saying does by its places. */
export function EpisodeText({ item, onSecond, video, ...prose }: Props) {
  const player = usePlayer()
  const { now, plays } = useShown(player)
  const mine = now?.item.id === item.id ? now : undefined
  const at = video ? video.at : mine?.at
  const paused = video ? !video.begun : mine?.state === 'paused'
  const playing = mine?.state === 'playing' || mine?.state === 'loading'
  const said = item.page === 'said' && (item.video ? !!video : plays.episodes)
  // The places are those of the text being said: another text of the same article has others.
  const place = !isEpisode(item) && mine?.item.content === item.content ? mine?.place : undefined
  const follows = said || place !== undefined

  function press(p: HTMLElement | null, on: HTMLElement, box: HTMLElement) {
    if (onSecond && p) onSecond(Number(p.dataset.at))
    else if (!player || item.video) return
    else if (said && p) player.play(item, Number(p.dataset.at))
    // A press on an article that is not being said is only a press.
    else if (place !== undefined && playing) player.say(item, placeOfElement(box, on))
  }

  return (
    <FollowedText
      {...prose}
      said={said}
      at={at}
      place={place}
      paused={paused}
      live={follows || (!!onSecond && item.page === 'said')}
      onPress={press}
    />
  )
}
