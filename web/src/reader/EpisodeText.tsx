import { useEffect, useRef, type ComponentProps, type MouseEvent } from 'react'
import type { Item } from '../api'
import { Prose } from '../memory/Prose'
import { usePlayer, useShown } from '../player/usePlayer'

type Props = ComponentProps<typeof Prose> & { item: Item }

/** The text of an article. Of an episode it may be what is said, each paragraph with its time (data-at, in seconds):
 * pressing one plays from there, and while the episode plays the paragraph being said stands out and stays in view, as
 * long as the person keeps it there. */
export function EpisodeText({ item, ...prose }: Props) {
  const player = usePlayer()
  const { now } = useShown(player)
  const box = useRef<HTMLDivElement>(null)
  const selecting = useRef(false)
  const last = useRef<HTMLElement | null>(null)
  const at = now?.item.id === item.id ? now.at : undefined
  const said = item.page === 'said' && !!player

  useEffect(() => {
    const before = last.current
    const next = said && at !== undefined ? paragraphAt(box.current, at) : null
    if (before === next) return
    before?.removeAttribute('data-now')
    next?.setAttribute('data-now', '')
    last.current = next
    // Who scrolled away to read something else is left there.
    if (before && next && inView(before) && !inView(next)) next.scrollIntoView({ block: 'center', behavior: pace() })
  }, [said, at, prose.html])

  function press(e: MouseEvent) {
    const on = e.target as HTMLElement
    const p = on.closest<HTMLElement>('[data-at]')
    // A press that ends a selection, or is on a link, a highlight or the bar of the selection, is not for the player.
    if (!p || !player || selecting.current || on.closest('a, mark') || !window.getSelection()?.isCollapsed) return
    player.play(item, Number(p.dataset.at))
  }

  if (!said) return <Prose {...prose} />
  return (
    <div
      ref={box}
      data-said
      onPointerDownCapture={() => (selecting.current = !(window.getSelection()?.isCollapsed ?? true))}
      onClick={press}
    >
      <Prose {...prose} />
    </div>
  )
}

/** The paragraph being said at a second: the last that started. */
function paragraphAt(root: HTMLElement | null, at: number): HTMLElement | null {
  let found: HTMLElement | null = null
  for (const p of root?.querySelectorAll<HTMLElement>('[data-at]') ?? []) {
    if (Number(p.dataset.at) > at) break
    found = p
  }
  return found
}

/** Whether an element starts where a person reads: in the window, above what is fixed at its foot. */
function inView(el: HTMLElement): boolean {
  const { top, bottom } = el.getBoundingClientRect()
  return bottom > 48 && top < window.innerHeight * 0.75
}

const pace = (): ScrollBehavior => (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth')
