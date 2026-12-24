import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** The video an article is the page of: its still picture, and YouTube's player only once the person presses it, so that
 * reading tells YouTube nothing. While it plays it stays in view, for who reads what is said along with it. */
export function Video({
  words,
  item,
  from,
  onPlay,
}: {
  words: Words
  item: Item
  /** The second it plays from; undefined until it is pressed. */
  from?: number
  onPlay: (from?: number) => void
}) {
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
    <div className="sticky top-0 z-[5] bg-surface pt-12 max-lg:pt-[calc(3rem+env(safe-area-inset-top))]">
      <iframe
        key={from}
        title={item.title}
        src={`${item.video}?autoplay=1&playsinline=1&rel=0&start=${from}`}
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
