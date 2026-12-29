import { useEffect, useRef } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** The video an article is the page of: its still picture, and YouTube's player only once the person presses it, so that
 * reading tells YouTube nothing. While it plays it stays in view, for who reads what is said along with it, and says where
 * it is. */
export function Video({
  words,
  item,
  from,
  onPlay,
  onTime,
}: {
  words: Words
  item: Pick<Item, 'title' | 'picture' | 'video'>
  /** The second it plays from; undefined until it is pressed. */
  from?: number
  onPlay: (from?: number) => void
  /** The second it is at, from when it first plays. */
  onTime?: (at: number) => void
}) {
  const frameOf = useRef<HTMLIFrameElement>(null)
  const heard = useRef(onTime)
  useEffect(() => {
    heard.current = onTime
  })
  const { video } = item
  useEffect(() => {
    const player = frameOf.current
    if (from === undefined || !player || !video) return
    const { origin } = new URL(video)
    let at: number | undefined
    let begun = false
    let asking = 0
    const listen = (e: MessageEvent) => {
      if (e.origin !== origin || e.source !== player.contentWindow) return
      clearInterval(asking)
      const said = timeIn(e.data)
      // Before it plays it says it is at the start, wherever it was asked to begin.
      begun ||= said.playing
      if (!begun || said.at === undefined || said.at === at) return
      at = said.at
      heard.current?.(at)
    }
    // YouTube's own script asks like this. That script is not in Read; if the player stops answering, the text only stops
    // following. It is asked again until it answers, as it may not be ready when its page is.
    const ask = () => player.contentWindow?.postMessage('{"event":"listening"}', origin)
    const loaded = () => {
      clearInterval(asking)
      asking = window.setInterval(ask, 500)
      ask()
    }
    window.addEventListener('message', listen)
    player.addEventListener('load', loaded)
    return () => {
      window.removeEventListener('message', listen)
      player.removeEventListener('load', loaded)
      clearInterval(asking)
    }
  }, [video, from])

  // Never so tall that the text has no room under it.
  const frame =
    'relative mx-auto block aspect-video w-full max-w-[calc(36dvh*16/9)] overflow-hidden rounded-card bg-sunken'
  if (from === undefined)
    return (
      <button
        type="button"
        aria-label={words.playVideo}
        data-tip={words.playVideo}
        onClick={() => onPlay(0)}
        className={`${frame} group mt-12 cursor-pointer`}
      >
        {item.picture && <img src={item.picture} alt="" className="size-full object-cover" />}
        <span className="absolute inset-0 m-auto flex size-16 items-center justify-center rounded-full bg-surface/90 text-accent shadow-2 transition-transform duration-(--duration-ui) ease-calm group-hover:scale-105 motion-reduce:transition-none">
          <Icon name="play" className="translate-x-0.5 fill-current" />
        </span>
      </button>
    )
  // The room above it is for the tools of the article, which come back over it.
  return (
    <div data-over className="sticky top-0 z-[5] bg-surface pt-12 max-lg:pt-[calc(3rem+env(safe-area-inset-top))]">
      <iframe
        key={from}
        ref={frameOf}
        title={item.title}
        src={`${item.video}?autoplay=1&playsinline=1&rel=0&enablejsapi=1&origin=${encodeURIComponent(location.origin)}&start=${from}`}
        // YouTube plays only for a site that says its name: it gets the address of this server, not of the article.
        referrerPolicy="strict-origin-when-cross-origin"
        allow="autoplay; encrypted-media; fullscreen; picture-in-picture"
        allowFullScreen
        className={frame}
      />
      <p className="flex justify-center">
        <Button variant="link" size="sm" onClick={() => onPlay()}>
          {words.closeVideo}
        </Button>
      </p>
    </div>
  )
}

/** What a message of the player says of where it is: whole seconds, and whether it plays (1, of YouTube's states). Nothing
 * else is taken from it. */
function timeIn(data: unknown): { at?: number; playing: boolean } {
  let info
  try {
    info = (JSON.parse(String(data)) as { info?: { currentTime?: unknown; playerState?: unknown } | null } | null)?.info
  } catch {
    // Not the player's way of saying it.
  }
  const at = info?.currentTime
  return { at: typeof at === 'number' && at >= 0 ? Math.floor(at) : undefined, playing: info?.playerState === 1 }
}
