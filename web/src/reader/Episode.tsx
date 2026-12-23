import { useEffect, useRef, useState } from 'react'
import type { Heard, Item } from '../api'
import type { Words } from '../i18n/words'
import { Problem } from '../ui'
import { clock } from './episodes'

/** How far apart, in seconds of the episode, the player says where the person is. */
const every = 15

/** The player of an article's episode. It goes on from where the person stopped, and says where they are: every few
 * seconds, when they pause or move, and when they leave. The sound comes through the server, which its host sees. */
export function Episode({
  words,
  item,
  onHeard,
}: {
  words: Words
  item: Item
  onHeard: (id: number, heard: Heard) => void
}) {
  const audio = useRef<HTMLAudioElement>(null)
  const [state, setState] = useState<'still' | 'started' | 'failed'>('still')
  // The second last said; null until something played, as what was not heard has no place to keep.
  const said = useRef<number | null>(null)

  function say(el: HTMLAudioElement) {
    const position = Math.floor(el.currentTime)
    if (said.current === null || said.current === position) return
    said.current = position
    onHeard(item.id, { position, ...(Number.isFinite(el.duration) && { duration: el.duration }) })
  }

  const leave = useRef(say)
  useEffect(() => {
    leave.current = say
  })
  useEffect(() => {
    const el = audio.current
    if (!el) return
    const hidden = () => {
      if (document.visibilityState === 'hidden') leave.current(el)
    }
    const gone = () => leave.current(el)
    document.addEventListener('visibilitychange', hidden)
    addEventListener('pagehide', gone)
    return () => {
      removeEventListener('pagehide', gone)
      document.removeEventListener('visibilitychange', hidden)
      if (!el.ended) leave.current(el)
    }
  }, [])

  return (
    <div className="mt-8 flex flex-col gap-1">
      <audio
        ref={audio}
        controls
        preload="none"
        aria-label={words.listen}
        className="w-full"
        src={`/api/v1/items/${item.id}/audio`}
        onLoadedMetadata={(e) => {
          if (said.current === null && item.position) e.currentTarget.currentTime = item.position
        }}
        onPlaying={(e) => {
          said.current ??= Math.floor(e.currentTarget.currentTime)
          setState('started')
        }}
        onTimeUpdate={(e) => {
          if (said.current !== null && Math.abs(e.currentTarget.currentTime - said.current) >= every)
            say(e.currentTarget)
        }}
        onPause={(e) => !e.currentTarget.ended && say(e.currentTarget)}
        onSeeked={(e) => say(e.currentTarget)}
        onEnded={(e) => {
          said.current = Math.floor(e.currentTarget.currentTime)
          onHeard(item.id, { position: said.current, finished: true })
        }}
        onError={() => setState('failed')}
      />
      {state === 'still' && !!item.position && (
        <p className="text-meta text-muted">{words.goesOnFrom(clock(item.position))}</p>
      )}
      <Problem>{state === 'failed' && words.noSound}</Problem>
    </div>
  )
}
