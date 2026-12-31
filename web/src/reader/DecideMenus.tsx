import { useEffect, useLayoutEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon } from '../ui'
import { isIn, levels, sameName } from './collections'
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
  // Near the foot of what it is in, it opens upward, so that all of it is in sight.
  const [up, setUp] = useState(false)
  useLayoutEffect(() => {
    const menu = ref.current!
    let pane = menu.parentElement
    while (pane && !/auto|scroll/.test(getComputedStyle(pane).overflowY)) pane = pane.parentElement
    const foot = Math.min(innerHeight, pane?.getBoundingClientRect().bottom ?? innerHeight)
    const { bottom, height } = menu.getBoundingClientRect()
    const above = menu.parentElement!.getBoundingClientRect().top - (pane?.getBoundingClientRect().top ?? 0)
    // oxlint-disable-next-line react/set-state-in-effect
    setUp(bottom > foot && above > height)
  }, [])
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
      className={`absolute end-0 z-overlay ${up ? 'bottom-full mb-1' : 'top-full mt-1'} rounded-card border border-default bg-pop p-1 shadow-2 ${className}`}
    >
      {children}
    </div>
  )
}

export function MenuItem({
  children,
  hint,
  on,
  name,
  onClick,
}: {
  children: ReactNode
  hint?: string
  /** For one that is on or off: a tick when it is on. */
  on?: boolean
  /** What a list finds its row by. */
  name?: string
  onClick: () => void
}) {
  return (
    <button
      type="button"
      role={on === undefined ? 'menuitem' : 'menuitemcheckbox'}
      aria-checked={on}
      data-name={name}
      onClick={onClick}
      className="flex w-full cursor-pointer items-center gap-2 rounded-control px-2.5 py-1.5 text-left text-meta text-default hover:bg-hover focus-visible:bg-hover pointer-coarse:min-h-11"
    >
      <span className="flex-1 truncate">{children}</span>
      {hint && <span className="shrink-0 text-hint text-muted tabular-nums">{hint}</span>}
      {on && <Icon name="check" size="sm" className="shrink-0 text-accent" />}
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

/** Every collection, ticked when the article is in it or below it, and a new one: the one way to file, for what is kept
 * too. It stays open, as an article can be in many; it closes when a change is not saved, since the page under it says
 * why. */
export function CollectMenu({
  words,
  collections,
  chosen,
  onChoose,
  onClose,
}: {
  words: Words
  collections: string[]
  /** Those the article is in. */
  chosen: string[]
  /** Puts it in or takes it out, and says whether that was saved. */
  onChoose: (c: string, on: boolean) => Promise<boolean>
  onClose: () => void
}) {
  const [name, setName] = useState('')
  // One left empty is gone from the collections: it stays here, to be put back.
  const [touched, setTouched] = useState<string[]>([])
  // The one just written is brought into sight, or a long list would hide that it was saved.
  const [added, setAdded] = useState<{ name: string }>()
  const list = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const row = [...(list.current?.children ?? [])].find((r) => r.getAttribute('data-name') === added?.name)
    row?.scrollIntoView?.({ block: 'nearest' })
  }, [added])
  const all = [...new Set([...collections, ...chosen, ...touched])].sort((a, b) => a.localeCompare(b))
  const holds = (c: string) => chosen.some((x) => isIn(x, c))
  async function choose(c: string, on: boolean) {
    setTouched((list) => [...list, c])
    if (!(await onChoose(c, on))) onClose()
  }
  function add(e: FormEvent) {
    e.preventDefault()
    const c = sameName(all, name)
    if (!c) return
    setName('')
    setAdded({ name: c })
    if (!chosen.includes(c)) void choose(c, true)
  }
  return (
    <>
      {/* The new one stays in sight under many. It is beside the menu: a menu may hold only its items. */}
      <div
        ref={list}
        role={all.length ? 'menu' : undefined}
        aria-label={all.length ? words.toCollection : undefined}
        className="max-h-[45dvh] overflow-y-auto lg:max-h-56"
      >
        {all.map((c) => (
          <MenuItem key={c} name={c} on={holds(c)} onClick={() => void choose(c, !holds(c))}>
            <span className="flex items-center gap-2">
              <span aria-hidden="true" data-hue={hueOf(c)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
              <span className="truncate">{levels(c)}</span>
            </span>
          </MenuItem>
        ))}
      </div>
      <form onSubmit={add} className={`flex items-center gap-1 ${all.length ? 'mt-1 border-t border-soft pt-1' : ''}`}>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={`+ ${words.newLabel}`}
          aria-label={words.newLabel}
          maxLength={200}
          // On a phone the keyboard would cover the collections.
          autoFocus={!globalThis.matchMedia?.('(pointer: coarse)').matches}
          className="min-w-0 flex-1 rounded-control border border-input bg-transparent px-2.5 py-1.5 text-meta outline-none placeholder:text-faint focus:bg-sunken pointer-coarse:min-h-11"
        />
        <Button type="submit" size="sm" disabled={!name.trim()} className="pointer-coarse:min-h-11">
          {words.add}
        </Button>
      </form>
    </>
  )
}
