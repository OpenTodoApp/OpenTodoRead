import {
  Fragment,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type FormEvent,
  type KeyboardEvent as Key,
  type ReactNode,
} from 'react'
import { api, type About } from '../api'
import type { Words } from '../i18n/words'
import { Dot } from '../collections/Dot'
import { Button, Icon } from '../ui'
import { finds, isIn, levels, sameName } from './collections'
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
      className="flex w-full cursor-pointer items-center gap-2 rounded-control px-2.5 py-1.5 text-left text-meta text-default -outline-offset-2 hover:bg-hover focus-visible:bg-hover pointer-coarse:min-h-11"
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

/** The collections where something belongs, asked once as the menu opens. An answer that comes late is left out: the list
 * would move under the hand. */
function useLikely(about?: About): string[] {
  const [likely, setLikely] = useState<string[]>([])
  const [asked] = useState(about)
  useEffect(() => {
    if (!asked?.ids?.length && !asked?.kept?.length) return
    let over = false
    const t = setTimeout(() => (over = true), 500)
    api.suggested(asked).then(
      (r) => over || setLikely(r.labels),
      () => {}, // the whole list is there all the same
    )
    return () => {
      over = true
      clearTimeout(t)
    }
  }, [asked])
  return likely
}

/** Every collection, ticked when the article is in it or below it, and a new one: the one way to file, for what is kept
 * too. It stays open, as an article can be in many; it closes when a change is not saved, since the page under it says
 * why. Writing a name leaves only those that have it, and the arrows go through them. */
export function CollectMenu({
  words,
  collections,
  chosen,
  about,
  onChoose,
  onClose,
}: {
  words: Words
  collections: string[]
  /** What is being filed: the collections that hold things like it come first. */
  about?: About
  /** Those the article is in. */
  chosen: string[]
  /** Puts it in or takes it out, and says whether that was saved. */
  onChoose: (c: string, on: boolean) => Promise<boolean>
  onClose: () => void
}) {
  const [name, setName] = useState('')
  const coarse = globalThis.matchMedia?.('(pointer: coarse)').matches
  // One left empty may be gone from the collections: it stays where it was, to be put back.
  const [first, setFirst] = useState(() => [...new Set([...collections, ...chosen])])
  // The one just written is brought into sight, or a long list would hide that it was saved.
  const [added, setAdded] = useState<{ name: string }>()
  const list = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const row = [...(list.current?.children ?? [])].find((r) => r.getAttribute('data-name') === added?.name)
    row?.scrollIntoView?.({ block: 'nearest' })
  }, [added])
  const likely = useLikely(about)
  const all = [...new Set([...first, ...collections, ...chosen])]
  const found = (list: string[]) => list.filter((c) => finds(c, name))
  const near = found(likely)
  const rows = [...near, ...found(all.filter((c) => !likely.includes(c)))]
  const holds = (c: string) => chosen.some((x) => isIn(x, c))
  async function choose(c: string, on: boolean) {
    setFirst((list) => (list.includes(c) ? list : [...list, c]))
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
  const field = useRef<HTMLInputElement>(null)
  function arrows(e: Key) {
    const by = { ArrowDown: 1, ArrowUp: -1 }[e.key]
    if (!by || e.altKey || e.ctrlKey || e.metaKey) return
    const stops = [field.current!, ...(list.current?.querySelectorAll<HTMLElement>('[data-name]') ?? [])]
    const at = stops.indexOf(document.activeElement as HTMLElement)
    e.preventDefault()
    stops[(at + by + stops.length) % stops.length].focus()
  }
  return (
    <div onKeyDown={arrows}>
      {/* The new one stays in sight under many. It is beside the menu: a menu may hold only its items. */}
      <div
        ref={list}
        role={rows.length ? 'menu' : undefined}
        aria-label={rows.length ? words.toCollection : undefined}
        className="max-h-[45dvh] overflow-y-auto lg:max-h-56"
      >
        {rows.map((c, i) => (
          <Fragment key={c}>
            {i > 0 && i === near.length && <div role="separator" className="my-1 border-t border-soft" />}
            <MenuItem name={c} on={holds(c)} onClick={() => void choose(c, !holds(c))}>
              <span className="flex items-center gap-2">
                <Dot of={c} />
                <span className="truncate">{levels(c)}</span>
                {i < near.length && (
                  <Icon name="sparkles" size="xs" label={words.likelyHere} className="shrink-0 text-muted" />
                )}
              </span>
            </MenuItem>
          </Fragment>
        ))}
      </div>
      <form onSubmit={add} className={`flex items-center gap-1 ${rows.length ? 'mt-1 border-t border-soft pt-1' : ''}`}>
        <input
          ref={field}
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={all.length ? words.findLabel : words.newLabel}
          aria-label={words.newLabel}
          maxLength={200}
          // On a phone the keyboard would cover the collections.
          autoFocus={!coarse}
          data-focus={coarse ? undefined : ''}
          className="min-w-0 flex-1 rounded-control border border-input bg-transparent px-2.5 py-1.5 text-meta outline-none placeholder:text-faint focus:bg-sunken pointer-coarse:min-h-11"
        />
        <Button type="submit" size="sm" disabled={!name.trim()} className="pointer-coarse:min-h-11">
          {words.add}
        </Button>
      </form>
    </div>
  )
}
