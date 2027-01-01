import { useEffect, useRef } from 'react'
import { feel } from '../appShell'
import { Icon } from '../ui'
import { PULL, pullFires, watchPull } from './pull'

/** On a phone, an article pulled up past its end goes on to the next, which is offered there by
 * name: a round mark comes up with the finger, as the one of a refresh comes down, and fills once letting go opens it. */
export function PullOn({ onGo }: { onGo: () => void }) {
  const mark = useRef<HTMLDivElement>(null)
  const go = useRef(() => {})
  useEffect(() => {
    go.current = onGo
  })

  useEffect(() => {
    const el = mark.current
    if (!el || !matchMedia('(pointer: coarse) and (width < 64rem)').matches) return
    let armed = false
    const show = (offset: number, dragging: boolean) => {
      el.style.transition = dragging ? 'none' : ''
      el.style.opacity = String(Math.min(1, (1.5 * offset) / PULL.threshold))
      el.style.translate = matchMedia('(prefers-reduced-motion: reduce)').matches ? '' : `0 ${-offset}px`
      el.toggleAttribute('data-armed', pullFires(offset))
    }
    return watchPull(
      document.body,
      {
        busy: () => false,
        onPull: (offset) => {
          if (pullFires(offset) && !armed) feel('tick')
          armed = pullFires(offset)
          show(offset, true)
        },
        onEnd: (fire) => {
          armed = false
          show(0, false)
          if (fire) go.current()
        },
      },
      'end',
    )
  }, [])

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-x-0 bottom-[calc(1.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))] z-overlay flex justify-center px-6 lg:hidden"
    >
      <div
        ref={mark}
        className="flex size-11 items-center justify-center rounded-full border border-default bg-pop text-muted opacity-0 shadow-3 transition-[translate,opacity,background-color] duration-(--duration-emphasis) ease-calm data-armed:border-transparent data-armed:bg-accent data-armed:text-on-accent"
      >
        <Icon name="arrow-down" />
      </div>
    </div>
  )
}
