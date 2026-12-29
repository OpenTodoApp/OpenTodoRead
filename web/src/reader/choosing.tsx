import type { MouseEvent } from 'react'
import type { Item } from '../api'
import { Icon } from '../ui'
import type { Decide } from './ItemRow'

/** What the button that covers a card does: it opens the article or, while the person chooses, ticks it. Held with a key,
 * a press begins choosing. */
export function pressing(item: Item, decide: Decide | undefined, onOpen: (item: Item) => void) {
  const { onPick, onSelect } = decide ?? {}
  if (onPick)
    return {
      role: 'checkbox' as const,
      'aria-checked': !!decide!.picked,
      onClick: (e: MouseEvent) => onPick(item, e.shiftKey),
    }
  return {
    onClick: (e: MouseEvent) => (onSelect && (e.metaKey || e.ctrlKey || e.shiftKey) ? onSelect(item) : onOpen(item)),
  }
}

/** The tick at the start of a card while the person chooses: the card itself is what is pressed. */
export function Tick({ on, className = '' }: { on?: boolean; className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={`pointer-events-none absolute grid size-5 place-items-center rounded-full border ${
        on ? 'border-accent bg-accent text-on-accent' : 'border-input bg-surface'
      } ${className}`}
    >
      {on && <Icon name="check" size="xs" />}
    </span>
  )
}
