import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { hueOf } from '../ui'
import { laterChoices } from './place'

/** A small menu under the bar; a click outside or Escape closes it. */
export function Popover({
  children,
  onClose,
  className = 'w-56',
}: {
  children: ReactNode
  onClose: () => void
  /** Its width, and its distance from the edge it hangs from. */
  className?: string
}) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    function away(e: MouseEvent) {
      if (!ref.current?.parentElement?.contains(e.target as Node)) onClose()
    }
    function esc(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        onClose()
      }
    }
    document.addEventListener('mousedown', away)
    document.addEventListener('keydown', esc, true)
    return () => {
      document.removeEventListener('mousedown', away)
      document.removeEventListener('keydown', esc, true)
    }
  }, [onClose])
  return (
    <div
      ref={ref}
      className={`absolute end-0 top-full z-overlay mt-1 rounded-card border border-default bg-pop p-1 shadow-2 ${className}`}
    >
      {children}
    </div>
  )
}

function MenuItem({ children, hint, onClick }: { children: ReactNode; hint?: string; onClick: () => void }) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={onClick}
      className="flex w-full cursor-pointer items-center gap-2 rounded-control px-2.5 py-1.5 text-left text-meta text-default hover:bg-hover focus-visible:bg-hover"
    >
      <span className="flex-1 truncate">{children}</span>
      {hint && <span className="shrink-0 text-hint text-muted tabular-nums">{hint}</span>}
    </button>
  )
}

export function LaterMenu({
  words,
  lang,
  off,
  onPick,
}: {
  words: Words
  lang: string
  /** It is put off already: it can come back now, "". */
  off: boolean
  onPick: (until: string) => void
}) {
  return (
    <div role="menu" aria-label={words.readLater}>
      {laterChoices(words, lang, undefined, off).map((c) => (
        <MenuItem key={c.label} hint={c.hint} onClick={() => onPick(c.until)}>
          {c.label}
        </MenuItem>
      ))}
    </div>
  )
}

export function CollectMenu({
  words,
  collections,
  onPick,
}: {
  words: Words
  collections: string[]
  onPick: (c: string) => void
}) {
  const [name, setName] = useState('')
  function add(e: FormEvent) {
    e.preventDefault()
    if (name.trim()) onPick(name.trim())
  }
  return (
    <div role="menu" aria-label={words.toCollection}>
      {collections.map((c) => (
        <MenuItem key={c} onClick={() => onPick(c)}>
          <span className="inline-flex items-center gap-2">
            <span aria-hidden="true" data-hue={hueOf(c)} className="size-2 rounded-full bg-hue-solid" />
            {c}
          </span>
        </MenuItem>
      ))}
      <form onSubmit={add} className={collections.length ? 'mt-1 border-t border-soft pt-1' : ''}>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={`+ ${words.newLabel}`}
          aria-label={words.newLabel}
          maxLength={40}
          autoFocus
          className="w-full rounded-control bg-transparent px-2.5 py-1.5 text-meta outline-none placeholder:text-faint focus:bg-sunken"
        />
      </form>
    </div>
  )
}
