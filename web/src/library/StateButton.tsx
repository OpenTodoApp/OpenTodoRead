import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import type { Item, State } from '../api'
import type { Words } from '../i18n/words'
import { Popover } from '../reader/DecideMenus'
import { Dialog } from '../reader/Dialog'
import { isEpisode } from '../reader/episodes'
import { stateOf, type Move } from '../reader/state'
import { Icon, type IconName } from '../ui'
import { whereIs } from './when'

export const stateIcon: Record<State, IconName> = {
  new: 'circle',
  later: 'clock',
  started: 'book-open',
  read: 'check',
  skipped: 'chevrons-right',
}

/** What the button can do with an article. */
export type Moves = {
  onMove: (item: Item, to: Move) => void
  /** Keeps it, or goes where it is kept. */
  onKeep: (item: Item) => void
}

/** Where an article is, as a button that moves it: the same on its row in the library and at the top of its page. */
export function StateButton({
  item,
  words,
  lang,
  now,
  framed = false,
  short = false,
  quiet = false,
  dated = true,
  onMove,
  onKeep,
}: Moves & {
  item: Item
  words: Words
  lang: string
  now?: number
  /** On the page of the article, where nothing around says that it can be pressed. */
  framed?: boolean
  /** On a phone only its icon shows. */
  short?: boolean
  /** In a list on a phone: its icon alone, which leaves the line to the title. */
  quiet?: boolean
  /** It says the day it was read or skipped. */
  dated?: boolean
}) {
  // A menu under it where there is room, else a sheet, which says of which article.
  const [open, setOpen] = useState<'menu' | 'sheet' | false>(false)
  const button = useRef<HTMLButtonElement>(null)
  const menu = useRef<HTMLDivElement>(null)
  const state = stateOf(item)
  const label = whereIs(item, words, lang, now, dated)
  const w = words.library
  const episode = isEpisode(item)
  useEffect(() => {
    if (open) menu.current?.querySelector<HTMLElement>('[role^=menuitem]')?.focus({ preventScroll: true })
  }, [open])

  function close() {
    setOpen(false)
    button.current?.focus({ preventScroll: true })
  }
  function arrows(e: KeyboardEvent) {
    const by = e.key === 'ArrowDown' ? 1 : e.key === 'ArrowUp' ? -1 : 0
    if (!by) return
    e.preventDefault()
    e.stopPropagation()
    const all = [...menu.current!.querySelectorAll<HTMLElement>('[role^=menuitem]')]
    all[(all.indexOf(document.activeElement as HTMLElement) + by + all.length) % all.length].focus()
  }
  const choice = (icon: IconName, name: string, on: boolean, run: () => void, role = 'menuitemradio') => (
    <button
      type="button"
      role={role}
      aria-checked={role === 'menuitemradio' ? on : undefined}
      onClick={() => {
        close()
        run()
      }}
      className={`flex min-h-9 w-full cursor-pointer items-center gap-3 rounded-control px-2.5 text-start text-body hover:bg-hover focus-visible:bg-hover pointer-coarse:min-h-12 ${on ? 'font-medium text-strong' : 'text-default'}`}
    >
      <Icon name={icon} size="sm" className={on ? 'text-accent' : 'text-muted'} />
      <span className="min-w-0 flex-1 truncate">{name}</span>
      {on && role === 'menuitemradio' && <Icon name="check" size="xs" className="text-accent" />}
    </button>
  )
  const choices = () => (
    <div ref={menu} role="menu" aria-label={w.where} onKeyDown={arrows}>
      {choice('clock', episode ? words.putOffEpisodes : w.later, state === 'later', () => onMove(item, 'later'))}
      {choice('check', episode ? words.heard : w.read(''), state === 'read', () => onMove(item, 'read'))}
      {choice('circle', w.new, state === 'new', () => onMove(item, 'new'))}
      <div role="separator" className="mx-2 my-1 border-t border-soft" />
      {choice('bookmark', item.kept ? kept : words.keep, !!item.kept, () => onKeep(item), 'menuitem')}
    </div>
  )
  const kept = item.keptIn ? words.keptIn(item.keptIn.split('/').join(' › ')) : words.kept

  return (
    <span className={`relative block shrink-0 ${open === 'menu' ? 'z-overlay' : ''}`}>
      <button
        ref={button}
        type="button"
        aria-haspopup="menu"
        aria-expanded={!!open}
        aria-label={w.move(label, item.title)}
        onClick={() =>
          setOpen(!open && ((globalThis.matchMedia?.('(min-width: 1024px)').matches ?? true) ? 'menu' : 'sheet'))
        }
        className={`flex min-h-8 cursor-pointer items-center gap-1.5 rounded-control px-2 text-meta whitespace-nowrap hover:bg-hover pointer-coarse:min-h-11 ${
          state === 'started' || state === 'later' ? 'text-accent' : 'text-muted'
        } ${quiet ? 'max-lg:min-w-11 max-lg:justify-center' : ''} ${framed ? 'pointer-fine:border pointer-fine:border-default' : ''}`}
      >
        <Icon name={stateIcon[state]} size={quiet ? 'sm' : 'xs'} />
        <span className={short || quiet ? 'max-lg:sr-only' : ''}>{label}</span>
        <Icon
          name="chevron-right"
          size="xs"
          className={`rotate-90 ${framed ? '' : 'opacity-60'} ${quiet ? 'max-lg:hidden' : ''}`}
        />
      </button>
      {open === 'menu' && (
        <Popover onClose={close} className={`w-60 ${framed ? 'start-0 end-auto!' : ''}`}>
          {choices()}
        </Popover>
      )}
      {open === 'sheet' && (
        <Dialog title={item.title} words={words} onClose={close} sheet>
          <div className="-mx-2">{choices()}</div>
        </Dialog>
      )}
    </span>
  )
}
