import { useEffect, useRef, useState } from 'react'
import { feel } from '../appShell'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { PULL, pullFires, watchPull } from './pull'

/** Where the mark rests while the refresh runs. */
const REST = 52

/** Pull to refresh on a phone (phone-look), as OpenTodo's pull to sync: a small round mark at the top of the list that
 * follows the finger, turns while the sources are asked for what is new, and goes when the list is read again. Only
 * with a finger and below 1024 px; the gesture is pull.ts. */
export function PullToRefresh({ words, onRefresh }: { words: Words; onRefresh: () => Promise<unknown> }) {
  const mark = useRef<HTMLDivElement>(null)
  const [busy, setBusy] = useState(false)
  const refresh = useRef(onRefresh)
  useEffect(() => {
    refresh.current = onRefresh
  }, [onRefresh])

  useEffect(() => {
    const el = mark.current
    if (!el || !matchMedia('(pointer: coarse) and (width < 64rem)').matches) return
    let running = false
    let armed = false
    let gone = false
    const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches
    const show = (offset: number, dragging: boolean) => {
      const y = still() ? (offset > 0 ? REST : 0) : offset
      el.style.transition = dragging && !still() ? 'none' : ''
      el.style.transform = `translateY(${y}px)`
      el.style.opacity = String(Math.min(1, (2 * y) / PULL.threshold))
      el.style.setProperty('--pull-turn', still() ? '0deg' : `${Math.round((offset / PULL.threshold) * 270)}deg`)
      el.toggleAttribute('data-armed', pullFires(offset))
    }
    const stop = watchPull(document.body, {
      busy: () => running,
      onPull: (offset) => {
        if (pullFires(offset) && !armed) feel('tick')
        armed = pullFires(offset)
        show(offset, true)
      },
      onEnd: (fire) => {
        armed = false
        if (!fire) return show(0, false)
        running = true
        setBusy(true)
        show(REST, false)
        void refresh.current().finally(() => {
          running = false
          if (gone) return
          setBusy(false)
          show(0, false)
        })
      },
    })
    return () => {
      gone = true
      stop()
    }
  }, [])

  return (
    <div className="pointer-events-none relative z-sticky h-0 lg:hidden" data-pull={busy ? 'busy' : 'idle'}>
      <div className="absolute inset-x-0 top-0 flex h-28 justify-center overflow-hidden">
        <div
          ref={mark}
          className="relative -top-9 flex size-8 items-center justify-center rounded-full border border-default bg-surface text-muted opacity-0 shadow-2 transition-[transform,opacity] duration-(--duration-emphasis) ease-calm data-armed:text-accent"
        >
          <span className="flex" style={{ rotate: 'var(--pull-turn, 0deg)' }}>
            <Icon name="rotate-cw" size="sm" className={busy ? 'animate-spin motion-reduce:animate-none' : undefined} />
          </span>
        </div>
      </div>
      <span role="status" className="sr-only">
        {busy ? words.refreshing : ''}
      </span>
    </div>
  )
}
