import { useEffect, useRef } from 'react'
import type { Item } from '../api'
import { feel } from '../appShell'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { PULL, pullFires, watchPull } from './pull'

/** On a phone, an article pulled up past its end goes on to the next, whose name comes up under the finger. It is
 * offered at the end of the text too, for who does not pull. */
export function PullOn({ words, next, onOpen }: { words: Words; next: Item; onOpen: (it: Item) => void }) {
  const mark = useRef<HTMLDivElement>(null)
  const go = useRef(() => {})
  useEffect(() => {
    go.current = () => onOpen(next)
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
        className="flex max-w-full items-center gap-2.5 rounded-full border border-default bg-pop px-5 py-3 text-body text-default opacity-0 shadow-3 transition-[translate,opacity] duration-(--duration-emphasis) ease-calm data-armed:text-strong [&_svg]:transition-transform data-armed:[&_svg]:rotate-180"
      >
        <Icon name="arrow-up" size="sm" className="shrink-0 text-accent" />
        <span className="truncate">{words.nextIs(next.title)}</span>
      </div>
    </div>
  )
}
